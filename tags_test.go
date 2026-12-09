package acrun

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcorecontrol"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcorecontrol/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

const testTagsRuntimeARN = "arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/existing-runtime-id"

func TestDiffTags(t *testing.T) {
	cases := []struct {
		Name         string
		Current      map[string]string
		Desired      map[string]string
		ExpectSet    map[string]string
		ExpectRemove []string
	}{
		{
			Name:         "no change",
			Current:      map[string]string{"env": "dev"},
			Desired:      map[string]string{"env": "dev"},
			ExpectSet:    map[string]string{},
			ExpectRemove: nil,
		},
		{
			Name:         "add, change and remove",
			Current:      map[string]string{"env": "dev", "team": "a", "old": "x", "Old": "y"},
			Desired:      map[string]string{"env": "dev", "team": "b", "new": "z"},
			ExpectSet:    map[string]string{"team": "b", "new": "z"},
			ExpectRemove: []string{"Old", "old"},
		},
		{
			Name:         "empty desired removes all",
			Current:      map[string]string{"env": "dev", "team": "a"},
			Desired:      map[string]string{},
			ExpectSet:    map[string]string{},
			ExpectRemove: []string{"env", "team"},
		},
		{
			Name:         "aws prefixed keys in desired are sent as they are",
			Current:      map[string]string{"env": "dev"},
			Desired:      map[string]string{"env": "dev", "aws:test": "x"},
			ExpectSet:    map[string]string{"aws:test": "x"},
			ExpectRemove: nil,
		},
		{
			Name:         "aws reserved tags are never removed",
			Current:      map[string]string{"aws:cloudformation:stack-name": "s", "env": "dev"},
			Desired:      map[string]string{},
			ExpectSet:    map[string]string{},
			ExpectRemove: []string{"env"},
		},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			toSet, toRemove := diffTags(c.Current, c.Desired)
			require.Equal(t, c.ExpectSet, toSet)
			require.Equal(t, c.ExpectRemove, toRemove)
		})
	}
}

// expectUpdateUntilTags sets up the mock calls of deploy for an existing
// runtime, up to the point where tags are synchronized.
func expectUpdateUntilTags(m *MockBedrockAgentCoreControlClient) {
	m.EXPECT().
		ListAgentRuntimes(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.ListAgentRuntimesOutput{
			AgentRuntimes: []types.AgentRuntime{
				{
					AgentRuntimeId:   aws.String("existing-runtime-id"),
					AgentRuntimeName: aws.String("hosted_agent_dummy"),
					AgentRuntimeArn:  aws.String(testTagsRuntimeARN),
				},
			},
		}, nil)
	m.EXPECT().
		GetAgentRuntimeEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.GetAgentRuntimeEndpointOutput{
			TargetVersion: aws.String("1"),
		}, nil)
	m.EXPECT().
		GetAgentRuntime(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.GetAgentRuntimeOutput{
			AgentRuntimeId:      aws.String("existing-runtime-id"),
			AgentRuntimeArn:     aws.String(testTagsRuntimeARN),
			AgentRuntimeVersion: aws.String("1"),
		}, nil)
}

// expectUpdateAfterTags sets up the mock calls of deploy after tags are synchronized.
func expectUpdateAfterTags(m *MockBedrockAgentCoreControlClient) {
	m.EXPECT().
		GetAgentRuntime(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.GetAgentRuntimeOutput{
			AgentRuntimeId:      aws.String("existing-runtime-id"),
			AgentRuntimeArn:     aws.String(testTagsRuntimeARN),
			AgentRuntimeVersion: aws.String("2"),
			Status:              types.AgentRuntimeStatusReady,
		}, nil)
	m.EXPECT().
		GetAgentRuntimeEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.GetAgentRuntimeEndpointOutput{
			TargetVersion: aws.String("1"),
		}, nil)
	m.EXPECT().
		UpdateAgentRuntimeEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.UpdateAgentRuntimeEndpointOutput{}, nil)
	expectAgentRuntimeEndpointReady(m, "2")
}

func TestDeploy_UpdateTags(t *testing.T) {
	cases := []struct {
		Name         string
		File         string
		DryRun       bool
		RemoteTags   map[string]string // nil means ListTagsForResource is not expected
		ExpectSet    map[string]string
		ExpectRemove []string
	}{
		{
			Name: "tags not defined: tags untouched",
			File: "testdata/agent_runtime.json",
		},
		{
			Name:       "tags up to date",
			File:       "testdata/agent_runtime_with_tags.json",
			RemoteTags: map[string]string{"env": "dev", "team": "platform"},
		},
		{
			Name:         "tags changed",
			File:         "testdata/agent_runtime_with_tags.json",
			RemoteTags:   map[string]string{"env": "prod", "old": "x", "aws:cloudformation:stack-name": "s"},
			ExpectSet:    map[string]string{"env": "dev", "team": "platform"},
			ExpectRemove: []string{"old"},
		},
		{
			Name:         "empty tags removes all",
			File:         "testdata/agent_runtime_with_empty_tags.json",
			RemoteTags:   map[string]string{"env": "dev"},
			ExpectRemove: []string{"env"},
		},
		{
			Name:       "dry run does not change tags",
			File:       "testdata/agent_runtime_with_tags.json",
			DryRun:     true,
			RemoteTags: map[string]string{"env": "prod", "old": "x"},
		},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			m := NewMockBedrockAgentCoreControlClient(ctrl)
			expectUpdateUntilTags(m)
			if !c.DryRun {
				m.EXPECT().
					UpdateAgentRuntime(gomock.Any(), gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, input *bedrockagentcorecontrol.UpdateAgentRuntimeInput, _ ...func(*bedrockagentcorecontrol.Options)) (*bedrockagentcorecontrol.UpdateAgentRuntimeOutput, error) {
						return &bedrockagentcorecontrol.UpdateAgentRuntimeOutput{
							AgentRuntimeId:      aws.String("existing-runtime-id"),
							AgentRuntimeArn:     aws.String(testTagsRuntimeARN),
							AgentRuntimeVersion: aws.String("2"),
						}, nil
					})
				expectUpdateAfterTags(m)
			} else {
				// dry run checks the endpoint but changes nothing
				m.EXPECT().
					GetAgentRuntimeEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(&bedrockagentcorecontrol.GetAgentRuntimeEndpointOutput{
						TargetVersion: aws.String("1"),
					}, nil)
			}
			if c.RemoteTags != nil {
				m.EXPECT().
					ListTagsForResource(gomock.Any(), gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, input *bedrockagentcorecontrol.ListTagsForResourceInput, _ ...func(*bedrockagentcorecontrol.Options)) (*bedrockagentcorecontrol.ListTagsForResourceOutput, error) {
						require.Equal(t, testTagsRuntimeARN, aws.ToString(input.ResourceArn))
						return &bedrockagentcorecontrol.ListTagsForResourceOutput{Tags: c.RemoteTags}, nil
					})
			}
			if len(c.ExpectSet) > 0 {
				m.EXPECT().
					TagResource(gomock.Any(), gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, input *bedrockagentcorecontrol.TagResourceInput, _ ...func(*bedrockagentcorecontrol.Options)) (*bedrockagentcorecontrol.TagResourceOutput, error) {
						require.Equal(t, testTagsRuntimeARN, aws.ToString(input.ResourceArn))
						require.Equal(t, c.ExpectSet, input.Tags)
						return &bedrockagentcorecontrol.TagResourceOutput{}, nil
					})
			}
			if len(c.ExpectRemove) > 0 {
				m.EXPECT().
					UntagResource(gomock.Any(), gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, input *bedrockagentcorecontrol.UntagResourceInput, _ ...func(*bedrockagentcorecontrol.Options)) (*bedrockagentcorecontrol.UntagResourceOutput, error) {
						require.Equal(t, testTagsRuntimeARN, aws.ToString(input.ResourceArn))
						require.Equal(t, c.ExpectRemove, input.TagKeys)
						return &bedrockagentcorecontrol.UntagResourceOutput{}, nil
					})
			}

			app, err := NewWithClient(
				context.Background(),
				&GlobalOption{AgentRuntime: c.File},
				aws.Config{},
				m,
				NewMockBedrockAgentCoreClient(ctrl),
				NewMockECRClient(ctrl),
				NewMockSTSClient(ctrl),
			)
			require.NoError(t, err)
			var stdout, stderr bytes.Buffer
			app.SetOutput(&stdout, &stderr)

			endpointName := "test-endpoint"
			err = app.Deploy(context.Background(), &DeployOption{
				DryRun:          c.DryRun,
				EndpointName:    &endpointName,
				WaitDuration:    1 * time.Minute,
				PollingInterval: 15 * time.Nanosecond,
			})
			require.NoError(t, err)
		})
	}
}

func TestDeploy_CreateWithTags(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	m := NewMockBedrockAgentCoreControlClient(ctrl)
	m.EXPECT().
		ListAgentRuntimes(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.ListAgentRuntimesOutput{}, nil)
	// tags are passed to CreateAgentRuntime; no tagging API is called
	m.EXPECT().
		CreateAgentRuntime(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, input *bedrockagentcorecontrol.CreateAgentRuntimeInput, _ ...func(*bedrockagentcorecontrol.Options)) (*bedrockagentcorecontrol.CreateAgentRuntimeOutput, error) {
			require.Equal(t, map[string]string{"env": "dev", "team": "platform"}, input.Tags)
			return &bedrockagentcorecontrol.CreateAgentRuntimeOutput{
				AgentRuntimeId:      aws.String("new-runtime-id"),
				AgentRuntimeVersion: aws.String("1"),
			}, nil
		})
	m.EXPECT().
		GetAgentRuntime(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.GetAgentRuntimeOutput{Status: types.AgentRuntimeStatusReady}, nil)
	m.EXPECT().
		GetAgentRuntimeEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil, &types.ResourceNotFoundException{})
	m.EXPECT().
		CreateAgentRuntimeEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&bedrockagentcorecontrol.CreateAgentRuntimeEndpointOutput{}, nil)

	expectAgentRuntimeEndpointReady(m, "1")

	app, err := NewWithClient(
		context.Background(),
		&GlobalOption{AgentRuntime: "testdata/agent_runtime_with_tags.json"},
		aws.Config{},
		m,
		NewMockBedrockAgentCoreClient(ctrl),
		NewMockECRClient(ctrl),
		NewMockSTSClient(ctrl),
	)
	require.NoError(t, err)
	var stdout, stderr bytes.Buffer
	app.SetOutput(&stdout, &stderr)

	endpointName := "test-endpoint"
	err = app.Deploy(context.Background(), &DeployOption{
		EndpointName:    &endpointName,
		WaitDuration:    1 * time.Minute,
		PollingInterval: 15 * time.Nanosecond,
	})
	require.NoError(t, err)
}

func TestDiff_Tags(t *testing.T) {
	cases := []struct {
		Name       string
		File       string
		RemoteTags map[string]string // nil means ListTagsForResource is not expected
		ExpectDiff bool
	}{
		{
			Name:       "tags not defined: remote tags are not compared",
			File:       "testdata/agent_runtime.json",
			ExpectDiff: false,
		},
		{
			Name:       "same tags, aws reserved tags ignored",
			File:       "testdata/agent_runtime_with_tags.json",
			RemoteTags: map[string]string{"env": "dev", "team": "platform", "aws:cloudformation:stack-name": "s"},
			ExpectDiff: false,
		},
		{
			Name:       "different tags",
			File:       "testdata/agent_runtime_with_tags.json",
			RemoteTags: map[string]string{"env": "prod"},
			ExpectDiff: true,
		},
		{
			Name:       "empty tags and no remote tags",
			File:       "testdata/agent_runtime_with_empty_tags.json",
			RemoteTags: map[string]string{},
			ExpectDiff: false,
		},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			m := NewMockBedrockAgentCoreControlClient(ctrl)
			m.EXPECT().
				ListAgentRuntimes(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&bedrockagentcorecontrol.ListAgentRuntimesOutput{
					AgentRuntimes: []types.AgentRuntime{
						{
							AgentRuntimeId:   aws.String("existing-runtime-id"),
							AgentRuntimeName: aws.String("hosted_agent_dummy"),
							AgentRuntimeArn:  aws.String(testTagsRuntimeARN),
						},
					},
				}, nil)
			m.EXPECT().
				GetAgentRuntimeEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&bedrockagentcorecontrol.GetAgentRuntimeEndpointOutput{
					TargetVersion: aws.String("1"),
				}, nil)
			// same config as testdata/agent_runtime.json
			m.EXPECT().
				GetAgentRuntime(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&bedrockagentcorecontrol.GetAgentRuntimeOutput{
					AgentRuntimeId:      aws.String("existing-runtime-id"),
					AgentRuntimeName:    aws.String("hosted_agent_dummy"),
					AgentRuntimeArn:     aws.String(testTagsRuntimeARN),
					AgentRuntimeVersion: aws.String("1"),
					RoleArn:             aws.String("arn:aws:iam::123456789012:role/service-role/DummyServiceRole"),
					AgentRuntimeArtifact: &types.AgentRuntimeArtifactMemberContainerConfiguration{
						Value: types.ContainerConfiguration{
							ContainerUri: aws.String("123456789012.dkr.ecr.us-west-2.amazonaws.com/acrun/sample-mcp:dev"),
						},
					},
					NetworkConfiguration:  &types.NetworkConfiguration{NetworkMode: types.NetworkModePublic},
					ProtocolConfiguration: &types.ProtocolConfiguration{ServerProtocol: types.ServerProtocolMcp},
					EnvironmentVariables:  map[string]string{"env": "dev"},
					AuthorizerConfiguration: &types.AuthorizerConfigurationMemberCustomJWTAuthorizer{
						Value: types.CustomJWTAuthorizerConfiguration{
							DiscoveryUrl:    aws.String("https://example.com/.well-known/openid-configuration"),
							AllowedAudience: []string{"example_audience"},
							AllowedClients:  []string{"example_client"},
						},
					},
				}, nil)
			if c.RemoteTags != nil {
				m.EXPECT().
					ListTagsForResource(gomock.Any(), gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, input *bedrockagentcorecontrol.ListTagsForResourceInput, _ ...func(*bedrockagentcorecontrol.Options)) (*bedrockagentcorecontrol.ListTagsForResourceOutput, error) {
						require.Equal(t, testTagsRuntimeARN, aws.ToString(input.ResourceArn))
						return &bedrockagentcorecontrol.ListTagsForResourceOutput{Tags: c.RemoteTags}, nil
					})
			}

			app, err := NewWithClient(
				context.Background(),
				&GlobalOption{AgentRuntime: c.File},
				aws.Config{},
				m,
				NewMockBedrockAgentCoreClient(ctrl),
				NewMockECRClient(ctrl),
				NewMockSTSClient(ctrl),
			)
			require.NoError(t, err)
			var stdout, stderr bytes.Buffer
			app.SetOutput(&stdout, &stderr)

			err = app.Diff(context.Background(), &DiffOption{ExitCode: true})
			if c.ExpectDiff {
				require.True(t, errors.Is(err, ErrDiff), "expected ErrDiff, got %v", err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDeploy_StopsBeforeUpdateWhenTagsUpdateFails(t *testing.T) {
	t.Parallel()
	cause := errors.New("tagging failed")
	cases := []struct {
		Name   string
		Expect func(m *MockBedrockAgentCoreControlClient)
	}{
		{
			Name: "ListTagsForResource fails",
			Expect: func(m *MockBedrockAgentCoreControlClient) {
				m.EXPECT().
					ListTagsForResource(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(nil, cause)
			},
		},
		{
			Name: "TagResource fails",
			Expect: func(m *MockBedrockAgentCoreControlClient) {
				m.EXPECT().
					ListTagsForResource(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(&bedrockagentcorecontrol.ListTagsForResourceOutput{Tags: map[string]string{"env": "prod"}}, nil)
				m.EXPECT().
					TagResource(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(nil, cause)
			},
		},
		{
			Name: "UntagResource fails after TagResource succeeds",
			Expect: func(m *MockBedrockAgentCoreControlClient) {
				m.EXPECT().
					ListTagsForResource(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(&bedrockagentcorecontrol.ListTagsForResourceOutput{Tags: map[string]string{"env": "prod", "old": "x"}}, nil)
				m.EXPECT().
					TagResource(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(&bedrockagentcorecontrol.TagResourceOutput{}, nil)
				m.EXPECT().
					UntagResource(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(nil, cause)
			},
		},
		{
			Name: "UntagResource fails",
			Expect: func(m *MockBedrockAgentCoreControlClient) {
				m.EXPECT().
					ListTagsForResource(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(&bedrockagentcorecontrol.ListTagsForResourceOutput{Tags: map[string]string{"env": "dev", "team": "platform", "old": "x"}}, nil)
				m.EXPECT().
					UntagResource(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(nil, cause)
			},
		},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			m := NewMockBedrockAgentCoreControlClient(ctrl)
			m.EXPECT().
				ListAgentRuntimes(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&bedrockagentcorecontrol.ListAgentRuntimesOutput{
					AgentRuntimes: []types.AgentRuntime{
						{
							AgentRuntimeId:   aws.String("existing-runtime-id"),
							AgentRuntimeName: aws.String("hosted_agent_dummy"),
							AgentRuntimeArn:  aws.String(testTagsRuntimeARN),
						},
					},
				}, nil)
			c.Expect(m)

			app, err := NewWithClient(
				context.Background(),
				&GlobalOption{AgentRuntime: "testdata/agent_runtime_with_tags.json"},
				aws.Config{},
				m,
				NewMockBedrockAgentCoreClient(ctrl),
				NewMockECRClient(ctrl),
				NewMockSTSClient(ctrl),
			)
			require.NoError(t, err)
			var stdout, stderr bytes.Buffer
			app.SetOutput(&stdout, &stderr)

			endpointName := "test-endpoint"
			err = app.Deploy(context.Background(), &DeployOption{
				EndpointName:    &endpointName,
				WaitDuration:    1 * time.Minute,
				PollingInterval: 15 * time.Nanosecond,
			})
			require.ErrorIs(t, err, cause)
		})
	}
}
