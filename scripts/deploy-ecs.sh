#!/usr/bin/env bash
set -euo pipefail

: "${AWS_REGION:?set AWS_REGION}"
: "${ECS_CLUSTER:?set ECS_CLUSTER}"
: "${ECS_SERVICE:?set ECS_SERVICE}"
: "${ECS_TASK_DEFINITION:?set ECS_TASK_DEFINITION}"
: "${ECS_CONTAINER_NAME:?set ECS_CONTAINER_NAME}"
: "${IMAGE:?set IMAGE}"

tmp="$(mktemp)"
trap 'rm -f "$tmp" "$tmp.new"' EXIT

aws ecs describe-task-definition \
  --task-definition "$ECS_TASK_DEFINITION" \
  --query taskDefinition > "$tmp"

jq --arg image "$IMAGE" --arg name "$ECS_CONTAINER_NAME" \
  '(.containerDefinitions[] | select(.name == $name) | .image) = $image' \
  "$tmp" > "$tmp.new"

arn="$(aws ecs register-task-definition \
  --cli-input-json "file://$tmp.new" \
  --query 'taskDefinition.taskDefinitionArn' --output text)"

aws ecs update-service \
  --cluster "$ECS_CLUSTER" \
  --service "$ECS_SERVICE" \
  --task-definition "$arn" \
  --force-new-deployment >/dev/null

aws ecs wait services-stable --cluster "$ECS_CLUSTER" --services "$ECS_SERVICE"
echo "deployed $IMAGE to $ECS_CLUSTER/$ECS_SERVICE"
