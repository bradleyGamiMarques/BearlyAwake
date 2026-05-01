#!/bin/bash
set -Eeuo pipefail

AWS_REGION="us-east-1"
AWS_PROFILE="${AWS_PROFILE:-default}"
IMAGE_NAME="bearlyawake-web"
IMAGE_TAG="latest"

usage() {
  cat <<EOF
Usage:
  ./scripts/pull-web-image.sh [options]

Options:
  --profile <profile>   AWS profile to use. Defaults to AWS_PROFILE or "default".
  --region <region>     AWS region. Defaults to us-east-1.
  --image <name>        ECR repository/image name. Defaults to bearlyawake-web.
  --tag <tag>           Image tag to pull. Defaults to latest.
  -h, --help            Show this help message.

Examples:
  ./scripts/pull-web-image.sh
  ./scripts/pull-web-image.sh --profile my-profile
  ./scripts/pull-web-image.sh --profile my-profile --tag 6bd15f8-20260429143856
  ./scripts/pull-web-image.sh --tag latest
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --profile)
      AWS_PROFILE="${2:?Missing value for --profile}"
      shift 2
      ;;
    --region)
      AWS_REGION="${2:?Missing value for --region}"
      shift 2
      ;;
    --image)
      IMAGE_NAME="${2:?Missing value for --image}"
      shift 2
      ;;
    --tag)
      IMAGE_TAG="${2:?Missing value for --tag}"
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "❌ Unknown option: $1"
      echo ""
      usage
      exit 1
      ;;
  esac
done

echo "👤 Using AWS Profile: ${AWS_PROFILE}"
echo "🌎 Using AWS Region: ${AWS_REGION}"
echo "📦 Using Image Name: ${IMAGE_NAME}"
echo "🏷️ Using Image Tag: ${IMAGE_TAG}"

echo "🔑 Checking SSO session..."

if ! AWS_ACCOUNT_ID="$(aws sts get-caller-identity \
  --profile "${AWS_PROFILE}" \
  --query 'Account' \
  --output text)"; then
  echo "❌ AWS session expired or profile invalid."
  echo "Try: aws sso login --profile ${AWS_PROFILE}"
  exit 1
fi

REGISTRY="${AWS_ACCOUNT_ID}.dkr.ecr.${AWS_REGION}.amazonaws.com"
IMAGE_URI="${REGISTRY}/${IMAGE_NAME}:${IMAGE_TAG}"

echo "🔐 Logging in to ECR..."

aws ecr get-login-password \
  --region "${AWS_REGION}" \
  --profile "${AWS_PROFILE}" | docker login \
    --username AWS \
    --password-stdin "${REGISTRY}"

echo "📦 Pulling image: ${IMAGE_URI}"
docker pull "${IMAGE_URI}"

echo "✅ Successfully pulled ${IMAGE_URI}"
