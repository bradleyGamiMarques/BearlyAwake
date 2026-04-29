#!/bin/bash
set -Eeuo pipefail

# Configuration
AWS_REGION="us-east-1"
AWS_PROFILE="${1:-${AWS_PROFILE:-default}}"
IMAGE_NAME="bearlyawake-web"
SERVICE_PATH="./apps/web"
DOCKERFILE_PATH="${SERVICE_PATH}/Dockerfile"

echo "👤 Using AWS Profile: ${AWS_PROFILE}"
echo "🔑 Checking SSO session..."

if ! AWS_ACCOUNT_ID=$(aws sts get-caller-identity --profile "${AWS_PROFILE}" --query 'Account' --output text); then
    echo "❌ AWS session expired or profile invalid. Try: aws sso login --profile ${AWS_PROFILE}"
    exit 1
fi

REGISTRY="${AWS_ACCOUNT_ID}.dkr.ecr.${AWS_REGION}.amazonaws.com"
GIT_SHA=$(git rev-parse --short HEAD)
TIMESTAMP=$(date +%Y%m%d%H%M%S)
FULL_IMAGE_PATH="${REGISTRY}/${IMAGE_NAME}:${GIT_SHA}-${TIMESTAMP}"
LATEST_IMAGE_PATH="${REGISTRY}/${IMAGE_NAME}:latest"

echo "🚀 Starting production build for: ${FULL_IMAGE_PATH}"

# Authenticate Docker with ECR
aws ecr get-login-password --region "${AWS_REGION}" --profile "${AWS_PROFILE}" | \
  docker login --username AWS --password-stdin "${REGISTRY}"

docker build \
  --platform linux/amd64 \
  -f "${DOCKERFILE_PATH}" \
  -t "${FULL_IMAGE_PATH}" \
  -t "${LATEST_IMAGE_PATH}" \
  .

# Push both tags
echo "📦 Pushing images to ECR..."
docker push "${FULL_IMAGE_PATH}"
docker push "${LATEST_IMAGE_PATH}"

echo "✅ Successfully pushed to ECR!"

