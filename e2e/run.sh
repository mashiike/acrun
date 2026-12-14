#!/usr/bin/env bash
# End-to-end test of the acrun CLI against a running AWS Emulator.
#
# Expects the AWS SDK/CLI environment to point at the emulator
# (AWS_ENDPOINT_URL, AWS_CA_BUNDLE, AWS_CONFIG_FILE, AWS_SHARED_CREDENTIALS_FILE,
# AWS_REGION) and ACRUN to name the acrun binary.
set -euo pipefail

ACRUN=${ACRUN:-acrun}
ENDPOINT=live
FLAGS=(--polling-interval 1s --wait-duration 2m)
cd "$(dirname "$0")"

step() { echo "::group::$*"; }
end() { echo "::endgroup::"; }
fail() { echo "::error::$*"; exit 1; }

runtime_id() {
  aws bedrock-agentcore-control list-agent-runtimes \
    --query "agentRuntimes[?agentRuntimeName=='acrun_e2e'].agentRuntimeId | [0]" --output text
}

live_version() {
  aws bedrock-agentcore-control get-agent-runtime-endpoint \
    --agent-runtime-id "$(runtime_id)" --endpoint-name "$ENDPOINT" \
    --query liveVersion --output text
}

expect_eq() {
  [[ "$2" == "$3" ]] || fail "$1: expected '$3', got '$2'"
  echo "ok: $1 = $3"
}

step "prepare IAM role"
aws iam create-role --role-name acrun-e2e-runtime \
  --assume-role-policy-document '{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"Service":"bedrock-agentcore.amazonaws.com"},"Action":"sts:AssumeRole"}]}' \
  >/dev/null
end

step "render"
"$ACRUN" render
end

step "deploy (create)"
"$ACRUN" deploy --endpoint-name "$ENDPOINT" "${FLAGS[@]}"
expect_eq "live version after create" "$(live_version)" "1"
end

step "diff without changes"
aws bedrock-agentcore-control list-agent-runtimes
aws bedrock-agentcore-control get-agent-runtime-endpoint --agent-runtime-id "$(runtime_id)" --endpoint-name DEFAULT
"$ACRUN" diff --log-level debug --exit-code || fail "diff reported changes right after deploy"
end

step "diff with changes"
set +e
E2E_MESSAGE=world "$ACRUN" diff --exit-code
code=$?
set -e
expect_eq "diff exit code" "$code" "2"
end

step "deploy (update)"
E2E_MESSAGE=world "$ACRUN" deploy --endpoint-name "$ENDPOINT" "${FLAGS[@]}"
expect_eq "live version after update" "$(live_version)" "2"
arn=$(aws bedrock-agentcore-control get-agent-runtime --agent-runtime-id "$(runtime_id)" --query agentRuntimeArn --output text)
expect_eq "tag after update" \
  "$(aws bedrock-agentcore-control list-tags-for-resource --resource-arn "$arn" --query tags.message --output text)" "world"
E2E_MESSAGE=world "$ACRUN" diff --exit-code || fail "diff reported changes right after update"
end

step "rollback"
"$ACRUN" rollback --endpoint-name "$ENDPOINT" "${FLAGS[@]}"
expect_eq "live version after rollback" "$(live_version)" "1"
end

step "delete"
"$ACRUN" delete --force "${FLAGS[@]}"
for _ in $(seq 1 30); do
  [[ "$(runtime_id)" == "None" ]] && break
  sleep 1
done
expect_eq "runtime after delete" "$(runtime_id)" "None"
end

echo "e2e test passed"
