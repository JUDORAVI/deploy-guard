# Deploying Deploy Guard

The image is built once, pushed to **GHCR**, then rolled out to **ECS Fargate** or
**EKS** with the `deploy` GitHub Actions workflow. Deployments are manual
(`workflow_dispatch`) so a normal `main` push never touches production.

## Required GitHub configuration

Go to **Settings → Secrets and variables → Actions** for `JUDORAVI/sre-deploy-guard`.

### Secrets

| Name | Required | Used by | Notes |
|---|---|---|---|
| `AWS_ROLE_ARN` | **yes** | ECS + EKS | IAM role assumed via GitHub OIDC. No long-lived keys. |
| `AWS_ACCESS_KEY_ID` | alt | ECS + EKS | Only if you replace OIDC with static keys. |
| `AWS_SECRET_ACCESS_KEY` | alt | ECS + EKS | Only with static keys. |
| `SLACK_WEBHOOK_URL` | no | notifications | Not wired by default; add a step if needed. |

### Repository variables (not secrets)

| Name | Target | Example / default |
|---|---|---|
| `AWS_REGION` | both | `us-east-1` |
| `ECS_CLUSTER` | ECS | `deploy-guard-dev` |
| `ECS_SERVICE` | ECS | `deploy-guard-dev` |
| `ECS_TASK_DEFINITION` | ECS | `deploy-guard-dev` (family or ARN) |
| `ECS_CONTAINER_NAME` | ECS | `deploy-guard` |
| `EKS_CLUSTER_NAME` | EKS | `deploy-guard-dev` |
| `K8S_NAMESPACE` | EKS | `deploy-guard` |
| `K8S_DEPLOYMENT` | EKS | `deploy-guard` |

`GITHUB_TOKEN` is provided automatically for GHCR. You do **not** need to create a
registry secret.

## Configure with the GitHub CLI

```bash
gh secret set AWS_ROLE_ARN --repo JUDORAVI/sre-deploy-guard \
  --body "arn:aws:iam::<ACCOUNT_ID>:role/github-actions-deploy-guard"

gh variable set AWS_REGION --repo JUDORAVI/sre-deploy-guard --body "us-east-1"
gh variable set ECS_CLUSTER --repo JUDORAVI/sre-deploy-guard --body "deploy-guard-dev"
gh variable set ECS_SERVICE --repo JUDORAVI/sre-deploy-guard --body "deploy-guard-dev"
gh variable set ECS_TASK_DEFINITION --repo JUDORAVI/sre-deploy-guard --body "deploy-guard-dev"
gh variable set ECS_CONTAINER_NAME --repo JUDORAVI/sre-deploy-guard --body "deploy-guard"
gh variable set EKS_CLUSTER_NAME --repo JUDORAVI/sre-deploy-guard --body "deploy-guard-dev"
gh variable set K8S_NAMESPACE --repo JUDORAVI/sre-deploy-guard --body "deploy-guard"
gh variable set K8S_DEPLOYMENT --repo JUDORAVI/sre-deploy-guard --body "deploy-guard"
```

## AWS OIDC role

1. Create (or reuse) the GitHub OIDC provider in IAM:
   - Provider URL: `https://token.actions.githubusercontent.com`
   - Audience: `sts.amazonaws.com`
2. Create a role with the trust policy in
   [`deploy/github-oidc-trust-policy.json`](../deploy/github-oidc-trust-policy.json).
   Replace `<ACCOUNT_ID>` before saving.
3. Attach permissions:
   - ECS: `AmazonECS_FullAccess` for a demo, or a least-privilege policy with
     `ecs:DescribeTaskDefinition`, `ecs:RegisterTaskDefinition`,
     `ecs:UpdateService`, `ecs:DescribeServices`, `iam:PassRole`,
     `ecr:GetAuthorizationToken`, `ecr:BatchCheckLayerAvailability`,
     `ecr:BatchGetImage`, `ecr:GetDownloadUrlForLayer`, `logs:*`.
   - EKS: `eks:DescribeCluster`, `sts:GetCallerIdentity`, plus whatever your
     cluster RBAC expects for the mapped IAM principal.
4. Set `AWS_ROLE_ARN` to the role ARN.

The reusable Terraform for this lives in the `sre-toolbox` repo under
`terraform/github-oidc/`.

## Run a deployment

```bash
gh workflow run deploy.yml --repo JUDORAVI/sre-deploy-guard -f target=ecs
gh workflow run deploy.yml --repo JUDORAVI/sre-deploy-guard -f target=eks
```

Or locally:

```bash
# ECS
AWS_REGION=us-east-1 \
ECS_CLUSTER=deploy-guard-dev \
ECS_SERVICE=deploy-guard-dev \
ECS_TASK_DEFINITION=deploy-guard-dev \
ECS_CONTAINER_NAME=deploy-guard \
IMAGE=ghcr.io/JUDORAVI/sre-deploy-guard:latest \
./scripts/deploy-ecs.sh

# EKS
AWS_REGION=us-east-1 \
EKS_CLUSTER_NAME=deploy-guard-dev \
K8S_NAMESPACE=deploy-guard \
K8S_DEPLOYMENT=deploy-guard \
IMAGE=ghcr.io/JUDORAVI/sre-deploy-guard:latest \
./scripts/deploy-eks.sh
```

## Image visibility

GHCR packages are private by default. Either:

- make the package public (recommended for these demos), or
- add an image pull secret / ECS `repositoryCredentials` for the cluster.

For ECS you can also push the image to the ECR repository created by Terraform and
set `ECS_TASK_DEFINITION`/image accordingly.

## Environment secrets later

If you prefer environment-scoped configuration, create a GitHub **Environment**
named `production` and put `AWS_ROLE_ARN` there instead of at repo level. The
workflow already references `environment: production`, so both work.
