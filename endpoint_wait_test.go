package acrun

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcorecontrol"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcorecontrol/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type endpointResponse struct {
	out *bedrockagentcorecontrol.GetAgentRuntimeEndpointOutput
	err error
}

func endpointState(status types.AgentRuntimeEndpointStatus, live, target string) endpointResponse {
	out := &bedrockagentcorecontrol.GetAgentRuntimeEndpointOutput{Status: status}
	if live != "" {
		out.LiveVersion = aws.String(live)
	}
	if target != "" {
		out.TargetVersion = aws.String(target)
	}
	return endpointResponse{out: out}
}

func expectEndpointResponse(m *MockBedrockAgentCoreControlClient, r endpointResponse) *gomock.Call {
	return m.EXPECT().
		GetAgentRuntimeEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(r.out, r.err)
}

func newAppWithControlMock(t *testing.T, ctrl *gomock.Controller, m *MockBedrockAgentCoreControlClient) *App {
	t.Helper()
	app, err := NewWithClient(
		context.Background(),
		&GlobalOption{AgentRuntime: "testdata/agent_runtime.json"},
		aws.Config{},
		m,
		NewMockBedrockAgentCoreClient(ctrl),
		NewMockECRClient(ctrl),
		NewMockSTSClient(ctrl),
	)
	require.NoError(t, err)
	var stdout, stderr bytes.Buffer
	app.SetOutput(&stdout, &stderr)
	return app
}

func expectExistingRuntime(m *MockBedrockAgentCoreControlClient) {
	m.EXPECT().
		ListAgentRuntimes(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.ListAgentRuntimesOutput{
			AgentRuntimes: []types.AgentRuntime{
				{
					AgentRuntimeId:   aws.String("existing-runtime-id"),
					AgentRuntimeName: aws.String("hosted_agent_dummy"),
					AgentRuntimeArn:  aws.String("arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/existing-runtime-id"),
				},
			},
		}, nil).AnyTimes()
}

func TestWaitAgentRuntimeEndpointServing(t *testing.T) {
	t.Parallel()
	failure := endpointState(types.AgentRuntimeEndpointStatusUpdateFailed, "1", "2")
	failure.out.FailureReason = aws.String("image not found")
	cases := []struct {
		Name      string
		Responses []endpointResponse
		ErrSubstr string
	}{
		{
			Name: "waits while updating until the version is live",
			Responses: []endpointResponse{
				endpointState(types.AgentRuntimeEndpointStatusUpdating, "1", "2"),
				endpointState(types.AgentRuntimeEndpointStatusReady, "2", ""),
			},
		},
		{
			Name: "waits while creating",
			Responses: []endpointResponse{
				endpointState(types.AgentRuntimeEndpointStatusCreating, "", "2"),
				endpointState(types.AgentRuntimeEndpointStatusReady, "2", ""),
			},
		},
		{
			Name: "keeps waiting while READY still serves the previous version",
			Responses: []endpointResponse{
				endpointState(types.AgentRuntimeEndpointStatusReady, "1", ""),
				endpointState(types.AgentRuntimeEndpointStatusReady, "2", ""),
			},
		},
		{
			Name: "update failed is an error with the reason",
			Responses: []endpointResponse{
				endpointState(types.AgentRuntimeEndpointStatusUpdating, "1", "2"),
				failure,
			},
			ErrSubstr: "UPDATE_FAILED: image not found",
		},
		{
			Name: "create failed is an error",
			Responses: []endpointResponse{
				endpointState(types.AgentRuntimeEndpointStatusCreateFailed, "", "2"),
			},
			ErrSubstr: "is CREATE_FAILED",
		},
		{
			Name: "access denied skips the wait",
			Responses: []endpointResponse{
				{err: &types.AccessDeniedException{}},
			},
		},
		{
			Name: "other errors stop the wait",
			Responses: []endpointResponse{
				{err: errors.New("throttled")},
			},
			ErrSubstr: "throttled",
		},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			m := NewMockBedrockAgentCoreControlClient(ctrl)
			calls := make([]any, 0, len(c.Responses))
			for _, r := range c.Responses {
				calls = append(calls, expectEndpointResponse(m, r))
			}
			gomock.InOrder(calls...)
			app := newAppWithControlMock(t, ctrl, m)

			err := app.waitAgentRuntimeEndpointServing(context.Background(), "runtime-id", "test-endpoint", "2", time.Minute, 15*time.Nanosecond)
			if c.ErrSubstr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, c.ErrSubstr)
			require.False(t, strings.HasSuffix(err.Error(), ": "), err.Error())
		})
	}
}

func TestWaitAgentRuntimeEndpointServing_TimesOutWithLastState(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	m := NewMockBedrockAgentCoreControlClient(ctrl)
	expectEndpointResponse(m, endpointState(types.AgentRuntimeEndpointStatusReady, "1", "")).MinTimes(1)
	app := newAppWithControlMock(t, ctrl, m)

	err := app.waitAgentRuntimeEndpointServing(context.Background(), "runtime-id", "test-endpoint", "2", 50*time.Millisecond, time.Millisecond)
	require.ErrorContains(t, err, "last status READY, live version 1")
}

func TestWaitAgentRuntimeEndpointSettled(t *testing.T) {
	t.Parallel()
	cases := []struct {
		Name       string
		Responses  []endpointResponse
		WantStatus types.AgentRuntimeEndpointStatus
	}{
		{
			Name: "returns a failed endpoint without an error",
			Responses: []endpointResponse{
				endpointState(types.AgentRuntimeEndpointStatusUpdating, "1", "2"),
				endpointState(types.AgentRuntimeEndpointStatusUpdateFailed, "1", ""),
			},
			WantStatus: types.AgentRuntimeEndpointStatusUpdateFailed,
		},
		{
			Name: "does not wait for the live version",
			Responses: []endpointResponse{
				endpointState(types.AgentRuntimeEndpointStatusReady, "1", ""),
			},
			WantStatus: types.AgentRuntimeEndpointStatusReady,
		},
		{
			Name: "access denied returns nil",
			Responses: []endpointResponse{
				{err: &types.AccessDeniedException{}},
			},
		},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			m := NewMockBedrockAgentCoreControlClient(ctrl)
			calls := make([]any, 0, len(c.Responses))
			for _, r := range c.Responses {
				calls = append(calls, expectEndpointResponse(m, r))
			}
			gomock.InOrder(calls...)
			app := newAppWithControlMock(t, ctrl, m)

			out, err := app.waitAgentRuntimeEndpointSettled(context.Background(), "runtime-id", "test-endpoint", time.Minute, 15*time.Nanosecond)
			require.NoError(t, err)
			if c.WantStatus == "" {
				require.Nil(t, out)
				return
			}
			require.Equal(t, c.WantStatus, out.Status)
		})
	}
}

func TestDeploy_WaitsForEndpointBeforeAndAfterUpdate(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	m := NewMockBedrockAgentCoreControlClient(ctrl)
	expectExistingRuntime(m)
	m.EXPECT().
		GetAgentRuntime(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.GetAgentRuntimeOutput{
			AgentRuntimeId:      aws.String("existing-runtime-id"),
			AgentRuntimeVersion: aws.String("3"),
			Status:              types.AgentRuntimeStatusReady,
		}, nil).AnyTimes()
	m.EXPECT().
		UpdateAgentRuntime(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.UpdateAgentRuntimeOutput{
			AgentRuntimeId:      aws.String("existing-runtime-id"),
			AgentRuntimeVersion: aws.String("3"),
		}, nil)
	gomock.InOrder(
		expectEndpointResponse(m, endpointState(types.AgentRuntimeEndpointStatusUpdating, "1", "2")),
		expectEndpointResponse(m, endpointState(types.AgentRuntimeEndpointStatusUpdating, "1", "2")),
		expectEndpointResponse(m, endpointState(types.AgentRuntimeEndpointStatusUpdating, "1", "2")),
		expectEndpointResponse(m, endpointState(types.AgentRuntimeEndpointStatusUpdateFailed, "1", "")),
		m.EXPECT().
			UpdateAgentRuntimeEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, input *bedrockagentcorecontrol.UpdateAgentRuntimeEndpointInput, _ ...func(*bedrockagentcorecontrol.Options)) (*bedrockagentcorecontrol.UpdateAgentRuntimeEndpointOutput, error) {
				require.Equal(t, "3", aws.ToString(input.AgentRuntimeVersion))
				return &bedrockagentcorecontrol.UpdateAgentRuntimeEndpointOutput{}, nil
			}),
		expectEndpointResponse(m, endpointState(types.AgentRuntimeEndpointStatusReady, "1", "")),
		expectEndpointResponse(m, endpointState(types.AgentRuntimeEndpointStatusUpdating, "1", "3")),
		expectEndpointResponse(m, endpointState(types.AgentRuntimeEndpointStatusReady, "3", "")),
	)
	app := newAppWithControlMock(t, ctrl, m)

	endpointName := "test-endpoint"
	err := app.Deploy(context.Background(), &DeployOption{
		EndpointName:    &endpointName,
		WaitDuration:    time.Minute,
		PollingInterval: 15 * time.Nanosecond,
	})
	require.NoError(t, err)
}

func TestRollback_WaitsForEndpointBeforeAndAfterUpdate(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	m := NewMockBedrockAgentCoreControlClient(ctrl)
	expectExistingRuntime(m)
	m.EXPECT().
		ListAgentRuntimeVersions(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.ListAgentRuntimeVersionsOutput{
			AgentRuntimes: []types.AgentRuntime{
				{AgentRuntimeVersion: aws.String("2")},
				{AgentRuntimeVersion: aws.String("3")},
			},
		}, nil)
	gomock.InOrder(
		expectEndpointResponse(m, endpointState(types.AgentRuntimeEndpointStatusUpdating, "2", "3")),
		expectEndpointResponse(m, endpointState(types.AgentRuntimeEndpointStatusUpdating, "2", "3")),
		expectEndpointResponse(m, endpointState(types.AgentRuntimeEndpointStatusUpdateFailed, "2", "")),
		m.EXPECT().
			UpdateAgentRuntimeEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, input *bedrockagentcorecontrol.UpdateAgentRuntimeEndpointInput, _ ...func(*bedrockagentcorecontrol.Options)) (*bedrockagentcorecontrol.UpdateAgentRuntimeEndpointOutput, error) {
				require.Equal(t, "3", aws.ToString(input.AgentRuntimeVersion))
				return &bedrockagentcorecontrol.UpdateAgentRuntimeEndpointOutput{}, nil
			}),
		expectEndpointResponse(m, endpointState(types.AgentRuntimeEndpointStatusReady, "2", "")),
		expectEndpointResponse(m, endpointState(types.AgentRuntimeEndpointStatusReady, "3", "")),
	)
	app := newAppWithControlMock(t, ctrl, m)

	endpointName := "test-endpoint"
	version := "3"
	err := app.Rollback(context.Background(), &RollbackOption{
		EndpointName:    &endpointName,
		Version:         &version,
		WaitDuration:    time.Minute,
		PollingInterval: 15 * time.Nanosecond,
	})
	require.NoError(t, err)
}

func TestDelete_WaitsForEndpointInProgress(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	m := NewMockBedrockAgentCoreControlClient(ctrl)
	m.EXPECT().
		ListAgentRuntimes(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.ListAgentRuntimesOutput{
			AgentRuntimes: []types.AgentRuntime{
				{
					AgentRuntimeId:   aws.String("test-runtime-id"),
					AgentRuntimeName: aws.String("hosted_agent_dummy"),
					AgentRuntimeArn:  aws.String("arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/test-runtime-id"),
				},
			},
		}, nil)
	m.EXPECT().
		ListAgentRuntimeEndpoints(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.ListAgentRuntimeEndpointsOutput{
			RuntimeEndpoints: []types.AgentRuntimeEndpoint{
				{
					Id:     aws.String("current"),
					Name:   aws.String("current"),
					Status: types.AgentRuntimeEndpointStatusUpdating,
				},
			},
		}, nil)
	gomock.InOrder(
		m.EXPECT().
			GetAgentRuntimeEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(endpointState(types.AgentRuntimeEndpointStatusUpdating, "1", "2").out, nil),
		m.EXPECT().
			GetAgentRuntimeEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(endpointState(types.AgentRuntimeEndpointStatusUpdateFailed, "1", "2").out, nil),
		m.EXPECT().
			DeleteAgentRuntimeEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&bedrockagentcorecontrol.DeleteAgentRuntimeEndpointOutput{}, nil),
		m.EXPECT().
			GetAgentRuntimeEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, &types.ResourceNotFoundException{}),
		m.EXPECT().
			DeleteAgentRuntime(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&bedrockagentcorecontrol.DeleteAgentRuntimeOutput{}, nil),
	)
	app := newAppWithControlMock(t, ctrl, m)

	err := app.Delete(context.Background(), &DeleteOption{
		Force:           true,
		WaitDuration:    time.Minute,
		PollingInterval: 15 * time.Nanosecond,
	})
	require.NoError(t, err)
}

func TestDelete_SkipsEndpointWhenWaitFails(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	m := NewMockBedrockAgentCoreControlClient(ctrl)
	expectExistingRuntime(m)
	m.EXPECT().
		ListAgentRuntimeEndpoints(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.ListAgentRuntimeEndpointsOutput{
			RuntimeEndpoints: []types.AgentRuntimeEndpoint{
				{
					Id:     aws.String("current"),
					Name:   aws.String("current"),
					Status: types.AgentRuntimeEndpointStatusUpdating,
				},
			},
		}, nil)
	gomock.InOrder(
		expectEndpointResponse(m, endpointResponse{err: errors.New("throttled")}),
		m.EXPECT().
			DeleteAgentRuntime(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&bedrockagentcorecontrol.DeleteAgentRuntimeOutput{}, nil),
	)
	app := newAppWithControlMock(t, ctrl, m)

	err := app.Delete(context.Background(), &DeleteOption{
		Force:           true,
		WaitDuration:    time.Minute,
		PollingInterval: 15 * time.Nanosecond,
	})
	require.NoError(t, err)
}

func TestWaiter_RejectsNegativeDurations(t *testing.T) {
	t.Parallel()
	w := &Waiter{
		LogMessage:    "waiting",
		CheckInterval: -time.Second,
		Checker: func(context.Context) ([]any, bool, error) {
			return nil, true, nil
		},
	}
	require.ErrorContains(t, w.Wait(context.Background()), "must not be negative")
}
