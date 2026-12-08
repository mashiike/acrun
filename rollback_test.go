package acrun

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcorecontrol"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcorecontrol/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestRollback(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCtrlClient := NewMockBedrockAgentCoreControlClient(ctrl)
	mockClient := NewMockBedrockAgentCoreClient(ctrl)
	mockECRClient := NewMockECRClient(ctrl)
	mockSTSClient := NewMockSTSClient(ctrl)

	endpointName := "test-endpoint"
	targetVersion := "2"

	// Setup expectations
	mockCtrlClient.EXPECT().
		ListAgentRuntimes(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.ListAgentRuntimesOutput{
			AgentRuntimes: []types.AgentRuntime{
				{
					AgentRuntimeId:   aws.String("test-runtime-id"),
					AgentRuntimeName: aws.String("hosted_agent_dummy"),
					AgentRuntimeArn:  aws.String("arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/test-runtime-id"),
				},
			},
			NextToken: nil,
		}, nil)

	mockCtrlClient.EXPECT().
		ListAgentRuntimeVersions(gomock.Any(), &bedrockagentcorecontrol.ListAgentRuntimeVersionsInput{
			AgentRuntimeId: aws.String("test-runtime-id"),
		}).
		Return(&bedrockagentcorecontrol.ListAgentRuntimeVersionsOutput{
			AgentRuntimes: []types.AgentRuntime{
				{
					AgentRuntimeVersion: aws.String("1"),
				},
				{
					AgentRuntimeVersion: aws.String("2"),
				},
				{
					AgentRuntimeVersion: aws.String("3"),
				},
			},
		}, nil)

	mockCtrlClient.EXPECT().
		GetAgentRuntimeEndpoint(gomock.Any(), &bedrockagentcorecontrol.GetAgentRuntimeEndpointInput{
			AgentRuntimeId: aws.String("test-runtime-id"),
			EndpointName:   &endpointName,
		}).
		Return(&bedrockagentcorecontrol.GetAgentRuntimeEndpointOutput{
			TargetVersion: aws.String("3"), // Current version
			Description:   aws.String("Test endpoint"),
		}, nil)

	mockCtrlClient.EXPECT().
		UpdateAgentRuntimeEndpoint(gomock.Any(), &bedrockagentcorecontrol.UpdateAgentRuntimeEndpointInput{
			AgentRuntimeId:      aws.String("test-runtime-id"),
			EndpointName:        &endpointName,
			AgentRuntimeVersion: aws.String(targetVersion),
			Description:         aws.String("Test endpoint"),
		}).
		Return(&bedrockagentcorecontrol.UpdateAgentRuntimeEndpointOutput{}, nil)

	expectAgentRuntimeEndpointReady(mockCtrlClient, targetVersion)

	app, err := NewWithClient(
		context.Background(),
		&GlobalOption{AgentRuntime: "testdata/agent_runtime.json"},
		aws.Config{},
		mockCtrlClient,
		mockClient,
		mockECRClient,
		mockSTSClient,
	)
	require.NoError(t, err)
	var stdout, stderr bytes.Buffer
	app.SetOutput(&stdout, &stderr)

	opt := &RollbackOption{
		PollingInterval: 15 * time.Nanosecond,
		DryRun:          false,
		EndpointName:    &endpointName,
		Version:         &targetVersion,
	}

	err = app.Rollback(context.Background(), opt)
	require.NoError(t, err)
}

func TestRollback_VersionNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCtrlClient := NewMockBedrockAgentCoreControlClient(ctrl)
	mockClient := NewMockBedrockAgentCoreClient(ctrl)
	mockECRClient := NewMockECRClient(ctrl)
	mockSTSClient := NewMockSTSClient(ctrl)

	endpointName := "test-endpoint"
	targetVersion := "99" // Non-existent version

	// Setup expectations
	mockCtrlClient.EXPECT().
		ListAgentRuntimes(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.ListAgentRuntimesOutput{
			AgentRuntimes: []types.AgentRuntime{
				{
					AgentRuntimeId:   aws.String("test-runtime-id"),
					AgentRuntimeName: aws.String("hosted_agent_dummy"),
					AgentRuntimeArn:  aws.String("arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/test-runtime-id"),
				},
			},
			NextToken: nil,
		}, nil)

	mockCtrlClient.EXPECT().
		GetAgentRuntimeEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.GetAgentRuntimeEndpointOutput{
			TargetVersion: aws.String("3"),
			Description:   aws.String("Test endpoint"),
		}, nil)

	mockCtrlClient.EXPECT().
		ListAgentRuntimeVersions(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.ListAgentRuntimeVersionsOutput{
			AgentRuntimes: []types.AgentRuntime{
				{
					AgentRuntimeVersion: aws.String("1"),
				},
				{
					AgentRuntimeVersion: aws.String("2"),
				},
			},
		}, nil)

	app, err := NewWithClient(
		context.Background(),
		&GlobalOption{AgentRuntime: "testdata/agent_runtime.json"},
		aws.Config{},
		mockCtrlClient,
		mockClient,
		mockECRClient,
		mockSTSClient,
	)
	require.NoError(t, err)
	var stdout, stderr bytes.Buffer
	app.SetOutput(&stdout, &stderr)

	opt := &RollbackOption{
		DryRun:       false,
		EndpointName: &endpointName,
		Version:      &targetVersion,
	}

	err = app.Rollback(context.Background(), opt)
	require.Error(t, err)
	require.Contains(t, err.Error(), "version 99 not found")
}

func TestRollback_AlreadyAtVersion(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCtrlClient := NewMockBedrockAgentCoreControlClient(ctrl)
	mockClient := NewMockBedrockAgentCoreClient(ctrl)
	mockECRClient := NewMockECRClient(ctrl)
	mockSTSClient := NewMockSTSClient(ctrl)

	endpointName := "test-endpoint"
	targetVersion := "2"

	// Setup expectations
	mockCtrlClient.EXPECT().
		ListAgentRuntimes(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.ListAgentRuntimesOutput{
			AgentRuntimes: []types.AgentRuntime{
				{
					AgentRuntimeId:   aws.String("test-runtime-id"),
					AgentRuntimeName: aws.String("hosted_agent_dummy"),
					AgentRuntimeArn:  aws.String("arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/test-runtime-id"),
				},
			},
			NextToken: nil,
		}, nil)

	mockCtrlClient.EXPECT().
		ListAgentRuntimeVersions(gomock.Any(), &bedrockagentcorecontrol.ListAgentRuntimeVersionsInput{
			AgentRuntimeId: aws.String("test-runtime-id"),
		}).
		Return(&bedrockagentcorecontrol.ListAgentRuntimeVersionsOutput{
			AgentRuntimes: []types.AgentRuntime{
				{
					AgentRuntimeVersion: aws.String("1"),
				},
				{
					AgentRuntimeVersion: aws.String("2"),
				},
			},
		}, nil)

	mockCtrlClient.EXPECT().
		GetAgentRuntimeEndpoint(gomock.Any(), &bedrockagentcorecontrol.GetAgentRuntimeEndpointInput{
			AgentRuntimeId: aws.String("test-runtime-id"),
			EndpointName:   &endpointName,
		}).
		Return(&bedrockagentcorecontrol.GetAgentRuntimeEndpointOutput{
			TargetVersion: aws.String(targetVersion), // Already at target version
			Description:   aws.String("Test endpoint"),
		}, nil)

	// UpdateAgentRuntimeEndpoint should NOT be called

	app, err := NewWithClient(
		context.Background(),
		&GlobalOption{AgentRuntime: "testdata/agent_runtime.json"},
		aws.Config{},
		mockCtrlClient,
		mockClient,
		mockECRClient,
		mockSTSClient,
	)
	require.NoError(t, err)
	var stdout, stderr bytes.Buffer
	app.SetOutput(&stdout, &stderr)

	opt := &RollbackOption{
		DryRun:       false,
		EndpointName: &endpointName,
		Version:      &targetVersion,
	}

	err = app.Rollback(context.Background(), opt)
	require.NoError(t, err)
}

func TestRollback_DryRun(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCtrlClient := NewMockBedrockAgentCoreControlClient(ctrl)
	mockClient := NewMockBedrockAgentCoreClient(ctrl)
	mockECRClient := NewMockECRClient(ctrl)
	mockSTSClient := NewMockSTSClient(ctrl)

	endpointName := "test-endpoint"
	targetVersion := "2"

	// Setup expectations
	mockCtrlClient.EXPECT().
		ListAgentRuntimes(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.ListAgentRuntimesOutput{
			AgentRuntimes: []types.AgentRuntime{
				{
					AgentRuntimeId:   aws.String("test-runtime-id"),
					AgentRuntimeName: aws.String("hosted_agent_dummy"),
					AgentRuntimeArn:  aws.String("arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/test-runtime-id"),
				},
			},
			NextToken: nil,
		}, nil)

	mockCtrlClient.EXPECT().
		ListAgentRuntimeVersions(gomock.Any(), &bedrockagentcorecontrol.ListAgentRuntimeVersionsInput{
			AgentRuntimeId: aws.String("test-runtime-id"),
		}).
		Return(&bedrockagentcorecontrol.ListAgentRuntimeVersionsOutput{
			AgentRuntimes: []types.AgentRuntime{
				{
					AgentRuntimeVersion: aws.String("1"),
				},
				{
					AgentRuntimeVersion: aws.String("2"),
				},
				{
					AgentRuntimeVersion: aws.String("3"),
				},
			},
		}, nil)

	mockCtrlClient.EXPECT().
		GetAgentRuntimeEndpoint(gomock.Any(), &bedrockagentcorecontrol.GetAgentRuntimeEndpointInput{
			AgentRuntimeId: aws.String("test-runtime-id"),
			EndpointName:   &endpointName,
		}).
		Return(&bedrockagentcorecontrol.GetAgentRuntimeEndpointOutput{
			TargetVersion: aws.String("3"),
			Description:   aws.String("Test endpoint"),
		}, nil)

	// UpdateAgentRuntimeEndpoint should NOT be called in dry-run mode

	app, err := NewWithClient(
		context.Background(),
		&GlobalOption{AgentRuntime: "testdata/agent_runtime.json"},
		aws.Config{},
		mockCtrlClient,
		mockClient,
		mockECRClient,
		mockSTSClient,
	)
	require.NoError(t, err)
	var stdout, stderr bytes.Buffer
	app.SetOutput(&stdout, &stderr)

	opt := &RollbackOption{
		DryRun:       true,
		EndpointName: &endpointName,
		Version:      &targetVersion,
	}

	err = app.Rollback(context.Background(), opt)
	require.NoError(t, err)
}

func TestRollback_CurrentVersionOfEndpoint(t *testing.T) {
	t.Parallel()
	cases := []struct {
		Name          string
		TargetVersion *string
		LiveVersion   *string
		Version       *string
		ExpectUpdate  *string
	}{
		{
			Name:          "endpoint not updating: roll back from the live version",
			TargetVersion: nil,
			LiveVersion:   aws.String("3"),
			ExpectUpdate:  aws.String("2"),
		},
		{
			Name:          "endpoint updating: roll back from the target version",
			TargetVersion: aws.String("3"),
			LiveVersion:   aws.String("2"),
			ExpectUpdate:  aws.String("2"),
		},
		{
			Name:          "endpoint not updating and already at the specified version",
			TargetVersion: nil,
			LiveVersion:   aws.String("2"),
			Version:       aws.String("2"),
			ExpectUpdate:  nil,
		},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			m := NewMockBedrockAgentCoreControlClient(ctrl)
			endpointName := "test-endpoint"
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
				GetAgentRuntimeEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&bedrockagentcorecontrol.GetAgentRuntimeEndpointOutput{
					TargetVersion: c.TargetVersion,
					LiveVersion:   c.LiveVersion,
				}, nil)
			m.EXPECT().
				ListAgentRuntimeVersions(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&bedrockagentcorecontrol.ListAgentRuntimeVersionsOutput{
					AgentRuntimes: []types.AgentRuntime{
						{AgentRuntimeVersion: aws.String("1")},
						{AgentRuntimeVersion: aws.String("2")},
						{AgentRuntimeVersion: aws.String("3")},
					},
				}, nil)
			if c.ExpectUpdate != nil {
				m.EXPECT().
					UpdateAgentRuntimeEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, input *bedrockagentcorecontrol.UpdateAgentRuntimeEndpointInput, _ ...func(*bedrockagentcorecontrol.Options)) (*bedrockagentcorecontrol.UpdateAgentRuntimeEndpointOutput, error) {
						require.Equal(t, aws.ToString(c.ExpectUpdate), aws.ToString(input.AgentRuntimeVersion))
						return &bedrockagentcorecontrol.UpdateAgentRuntimeEndpointOutput{}, nil
					})
				expectAgentRuntimeEndpointReady(m, aws.ToString(c.ExpectUpdate))
			}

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

			err = app.Rollback(context.Background(), &RollbackOption{
				PollingInterval: 15 * time.Nanosecond,
				EndpointName:    &endpointName,
				Version:         c.Version,
			})
			require.NoError(t, err)
		})
	}
}
