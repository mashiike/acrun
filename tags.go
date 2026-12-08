package acrun

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcorecontrol"
)

// awsReservedTagPrefix is the prefix of tag keys reserved by AWS.
// Such tags cannot be changed or removed by users, so acrun never removes them
// from an agent runtime.
const awsReservedTagPrefix = "aws:"

// listAgentRuntimeTags returns the tags of the agent runtime identified by arn,
// excluding tags whose keys are reserved by AWS. It does not return a nil map
// unless it returns an error.
func (app *App) listAgentRuntimeTags(ctx context.Context, arn string) (map[string]string, error) {
	out, err := app.ctrlClient.ListTagsForResource(ctx, &bedrockagentcorecontrol.ListTagsForResourceInput{
		ResourceArn: aws.String(arn),
	})
	if err != nil {
		return nil, fmt.Errorf("ListTagsForResource: %w", err)
	}
	tags := make(map[string]string, len(out.Tags))
	for k, v := range out.Tags {
		if strings.HasPrefix(k, awsReservedTagPrefix) {
			continue
		}
		tags[k] = v
	}
	return tags, nil
}

// diffTags returns the tags to set and the tag keys to remove to turn current into desired.
// Tag keys reserved by AWS are never removed.
func diffTags(current, desired map[string]string) (map[string]string, []string) {
	toSet := make(map[string]string)
	for k, v := range desired {
		if cur, ok := current[k]; !ok || cur != v {
			toSet[k] = v
		}
	}
	var toRemove []string
	for k := range current {
		if strings.HasPrefix(k, awsReservedTagPrefix) {
			continue
		}
		if _, ok := desired[k]; !ok {
			toRemove = append(toRemove, k)
		}
	}
	slices.Sort(toRemove)
	return toSet, toRemove
}

// updateAgentRuntimeTags makes the tags of the existing agent runtime match the
// tags in the definition.
//
// When the definition has no tags field, the tags of the agent runtime are left
// untouched. When it has one, tags not in the definition are removed, so an
// empty object removes all tags. Tags of the agent runtime whose keys are
// reserved by AWS (aws:*) are never removed. Tags in the definition are sent
// as they are, including keys starting with aws:.
func (app *App) updateAgentRuntimeTags(ctx context.Context, agentRuntime *AgentRuntime, opt *DeployOption) error {
	if agentRuntime.Tags == nil {
		slog.DebugContext(ctx, "tags are not defined in the agent runtime file, skip updating tags")
		return nil
	}
	name := *agentRuntime.AgentRuntimeName
	arn, err := app.GetAgentRuntimeARNByName(ctx, name)
	if err != nil {
		return fmt.Errorf("get agent runtime ARN by name: %w", err)
	}
	current, err := app.listAgentRuntimeTags(ctx, arn)
	if err != nil {
		return err
	}
	toSet, toRemove := diffTags(current, agentRuntime.Tags)
	if len(toSet) == 0 && len(toRemove) == 0 {
		slog.DebugContext(ctx, "tags are up to date", "arn", arn)
		return nil
	}
	if len(toSet) > 0 {
		input := &bedrockagentcorecontrol.TagResourceInput{
			ResourceArn: aws.String(arn),
			Tags:        toSet,
		}
		app.DumpIfVerbose(ctx, "TagResourceInput", input)
		keys := slices.Sorted(maps.Keys(toSet))
		if opt.DryRun {
			slog.InfoContext(ctx, "dry run: set agent runtime tags skipped", "arn", arn, "keys", keys)
		} else {
			slog.InfoContext(ctx, "setting agent runtime tags", "arn", arn, "keys", keys)
			if _, err := app.ctrlClient.TagResource(ctx, input); err != nil {
				return fmt.Errorf("TagResource: %w", err)
			}
		}
	}
	if len(toRemove) > 0 {
		input := &bedrockagentcorecontrol.UntagResourceInput{
			ResourceArn: aws.String(arn),
			TagKeys:     toRemove,
		}
		app.DumpIfVerbose(ctx, "UntagResourceInput", input)
		if opt.DryRun {
			slog.InfoContext(ctx, "dry run: remove agent runtime tags skipped", "arn", arn, "keys", toRemove)
		} else {
			slog.InfoContext(ctx, "removing agent runtime tags", "arn", arn, "keys", toRemove)
			if _, err := app.ctrlClient.UntagResource(ctx, input); err != nil {
				return fmt.Errorf("UntagResource: %w", err)
			}
		}
	}
	return nil
}
