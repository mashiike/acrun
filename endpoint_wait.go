package acrun

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcorecontrol"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcorecontrol/types"
)

// isAgentRuntimeEndpointCreatingOrUpdating reports whether an agent runtime
// endpoint with the status is being created or updated.
func isAgentRuntimeEndpointCreatingOrUpdating(status types.AgentRuntimeEndpointStatus) bool {
	return status == types.AgentRuntimeEndpointStatusCreating || status == types.AgentRuntimeEndpointStatusUpdating
}

// pollAgentRuntimeEndpoint reads the agent runtime endpoint every checkInterval
// until done reports true for it, and returns the endpoint it read last.
// When GetAgentRuntimeEndpoint is denied, it logs a warning and returns nil
// without waiting.
func (app *App) pollAgentRuntimeEndpoint(ctx context.Context, id, endpointName string, maxDuration, checkInterval time.Duration, done func(*bedrockagentcorecontrol.GetAgentRuntimeEndpointOutput) bool) (*bedrockagentcorecontrol.GetAgentRuntimeEndpointOutput, error) {
	var last *bedrockagentcorecontrol.GetAgentRuntimeEndpointOutput
	accessDenied := false
	waiter := &Waiter{
		MaxDuration:   maxDuration,
		CheckInterval: checkInterval,
		LogMessage:    "waiting for agent runtime endpoint",
		LogAttributes: []any{"id", id, "name", endpointName},
		Checker: func(ctx context.Context) ([]any, bool, error) {
			out, err := app.ctrlClient.GetAgentRuntimeEndpoint(ctx, &bedrockagentcorecontrol.GetAgentRuntimeEndpointInput{
				AgentRuntimeId: aws.String(id),
				EndpointName:   aws.String(endpointName),
			})
			if err != nil {
				var ade *types.AccessDeniedException
				if errors.As(err, &ade) {
					accessDenied = true
					return nil, true, nil
				}
				return nil, false, fmt.Errorf("GetAgentRuntimeEndpoint: %w", err)
			}
			last = out
			attrs := []any{"status", out.Status, "liveVersion", aws.ToString(out.LiveVersion), "targetVersion", aws.ToString(out.TargetVersion)}
			return attrs, done(out), nil
		},
	}
	if err := waiter.Wait(ctx); err != nil {
		if last == nil {
			return nil, fmt.Errorf("wait for agent runtime endpoint %s: %w", endpointName, err)
		}
		return nil, fmt.Errorf("wait for agent runtime endpoint %s (last status %s, live version %s): %w", endpointName, last.Status, aws.ToString(last.LiveVersion), err)
	}
	if accessDenied {
		slog.WarnContext(ctx, "skipped waiting for agent runtime endpoint, GetAgentRuntimeEndpoint is denied", "name", endpointName)
		return nil, nil
	}
	return last, nil
}

// waitAgentRuntimeEndpointSettled waits until the agent runtime endpoint is
// neither being created nor updated, and returns the endpoint in that state.
// It does not require READY: an endpoint that ended in CREATE_FAILED or
// UPDATE_FAILED is returned as it is. It returns nil without waiting when
// GetAgentRuntimeEndpoint is denied.
func (app *App) waitAgentRuntimeEndpointSettled(ctx context.Context, id, endpointName string, maxDuration, checkInterval time.Duration) (*bedrockagentcorecontrol.GetAgentRuntimeEndpointOutput, error) {
	slog.InfoContext(ctx, "waiting for agent runtime endpoint to finish creating or updating", "name", endpointName)
	return app.pollAgentRuntimeEndpoint(ctx, id, endpointName, maxDuration, checkInterval, func(out *bedrockagentcorecontrol.GetAgentRuntimeEndpointOutput) bool {
		return !isAgentRuntimeEndpointCreatingOrUpdating(out.Status)
	})
}

// waitAgentRuntimeEndpointServing waits until the agent runtime endpoint is
// READY and serves version as its live version. It returns an error when the
// endpoint ends in another state, such as CREATE_FAILED or UPDATE_FAILED.
// It returns nil without waiting when GetAgentRuntimeEndpoint is denied.
func (app *App) waitAgentRuntimeEndpointServing(ctx context.Context, id, endpointName, version string, maxDuration, checkInterval time.Duration) error {
	slog.InfoContext(ctx, "waiting for agent runtime endpoint to serve the version", "name", endpointName, "version", version)
	out, err := app.pollAgentRuntimeEndpoint(ctx, id, endpointName, maxDuration, checkInterval, func(out *bedrockagentcorecontrol.GetAgentRuntimeEndpointOutput) bool {
		if isAgentRuntimeEndpointCreatingOrUpdating(out.Status) {
			return false
		}
		return out.Status != types.AgentRuntimeEndpointStatusReady || aws.ToString(out.LiveVersion) == version
	})
	if err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	if out.Status != types.AgentRuntimeEndpointStatusReady {
		if reason := aws.ToString(out.FailureReason); reason != "" {
			return fmt.Errorf("agent runtime endpoint %s is %s: %s", endpointName, out.Status, reason)
		}
		return fmt.Errorf("agent runtime endpoint %s is %s", endpointName, out.Status)
	}
	slog.InfoContext(ctx, "agent runtime endpoint serves the version", "name", endpointName, "version", version)
	return nil
}
