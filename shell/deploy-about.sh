#!/bin/bash
set -Eeuo pipefail

# Configuration
AWS_REGION="us-east-1"
AWS_PROFILE="${1:-${AWS_PROFILE:-default}}"
IMAGE_NAME="bearlyawake-about"
SERVICE_PATH="./apps/about"
DOCKERFILE_PATH="${SERVICE_PATH}/Dockerfile"
PLATFORMS="linux/amd64,linux/arm64"

# Build-time public config for the static about site
NEXT_PUBLIC_APP_URL="${NEXT_PUBLIC_APP_URL:-https://bearlyawake.io}"

echo "👤 Using AWS Profile: ${AWS_PROFILE}"
echo "🌎 Using AWS Region: ${AWS_REGION}"
echo "🔗 Using NEXT_PUBLIC_APP_URL: ${NEXT_PUBLIC_APP_URL}"

if [[ ! -f "${DOCKERFILE_PATH}" ]]; then
  echo "❌ Dockerfile not found at: ${DOCKERFILE_PATH}"
  exit 1
fi

echo "🔑 Checking SSO session..."

if ! AWS_ACCOUNT_ID=$(aws sts get-caller-identity --profile "${AWS_PROFILE}" --query 'Account' --output text); then
  echo "❌ AWS session expired or profile invalid. Try: aws sso login --profile ${AWS_PROFILE}"
  exit 1
fi

REGISTRY="${AWS_ACCOUNT_ID}.dkr.ecr.${AWS_REGION}.amazonaws.com"
REPOSITORY_URI="${REGISTRY}/${IMAGE_NAME}"

GIT_SHA=$(git rev-parse --short HEAD)
TIMESTAMP=$(date +%Y%m%d%H%M%S)
VERSION_TAG="${GIT_SHA}-${TIMESTAMP}"

VERSION_IMAGE="${REPOSITORY_URI}:${VERSION_TAG}"
LATEST_IMAGE="${REPOSITORY_URI}:latest"

echo "🏷️ Version tag: ${VERSION_TAG}"
echo "📦 Repository: ${REPOSITORY_URI}"

echo "🚀 Starting production build for: ${VERSION_IMAGE}"

if ! git diff --quiet || ! git diff --cached --quiet; then
  echo "⚠️ Warning: working tree has uncommitted changes."
  echo "The image tag will use committed HEAD only: ${GIT_SHA}"
fi

echo "🔐 Logging in to ECR..."

aws ecr get-login-password --region "${AWS_REGION}" --profile "${AWS_PROFILE}" | \
  docker login --username AWS --password-stdin "${REGISTRY}"

if ! docker buildx inspect bearlyawake-builder >/dev/null 2>&1; then
  docker buildx create \
    --name bearlyawake-builder \
    --driver docker-container \
    --use >/dev/null
else
  docker buildx use bearlyawake-builder
fi

docker buildx build \
  --platform "${PLATFORMS}" \
  --file "${DOCKERFILE_PATH}" \
  --build-arg NEXT_PUBLIC_APP_URL="${NEXT_PUBLIC_APP_URL}" \
  --tag "${VERSION_IMAGE}" \
  --tag "${LATEST_IMAGE}" \
  --provenance=false \
  --sbom=false \
  --push \
  .

echo "✅ Successfully pushed to ECR!"
echo "📦 ${VERSION_IMAGE}"
echo "📦 ${LATEST_IMAGE}"
