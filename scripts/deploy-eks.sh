#!/usr/bin/env bash
set -euo pipefail

: "${AWS_REGION:?set AWS_REGION}"
: "${EKS_CLUSTER_NAME:?set EKS_CLUSTER_NAME}"
: "${K8S_NAMESPACE:?set K8S_NAMESPACE}"
: "${K8S_DEPLOYMENT:?set K8S_DEPLOYMENT}"
: "${IMAGE:?set IMAGE}"

aws eks update-kubeconfig --name "$EKS_CLUSTER_NAME" --region "$AWS_REGION"
kubectl -n "$K8S_NAMESPACE" set image deployment/"$K8S_DEPLOYMENT" app="$IMAGE"
kubectl -n "$K8S_NAMESPACE" rollout status deployment/"$K8S_DEPLOYMENT" --timeout=180s
echo "deployed $IMAGE to $EKS_CLUSTER_NAME/$K8S_NAMESPACE/$K8S_DEPLOYMENT"
