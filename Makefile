.PHONY: build-all build-custom-message build-signup build-confirm-sign-up build-auto-sign-in build-resend-confirmation build-sign-in build-forgot-password build-reset-password build-refresh build-sign-out clean tidy \
        sandbox-apply sandbox-deploy sandbox-smoke \
        ecr-login build-web push-web build-about push-about \
        deploy-web-sandbox

GOOS    := linux
GOARCH  := arm64
LDFLAGS := -s -w
BUILD   := CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -buildvcs=true -ldflags "$(LDFLAGS)"

AWS_REGION ?= us-east-1

# Container image variables. AWS_ACCOUNT_ID + IMAGE_SHA use `=`
# (recursive) instead of `:=` (immediate) so the `aws` and `git` calls
# only fire when the container targets actually run, not on every Make
# parse. IMAGE_SHA is shared across both apps — same commit, same tag.
AWS_ACCOUNT_ID    = $(shell aws sts get-caller-identity --query Account --output text)
ECR_REGISTRY      = $(AWS_ACCOUNT_ID).dkr.ecr.$(AWS_REGION).amazonaws.com
IMAGE_SHA         = $(shell git rev-parse --short HEAD)

WEB_ECR_REPO     := bearlyawake-web
WEB_ECR_URI       = $(ECR_REGISTRY)/$(WEB_ECR_REPO)

ABOUT_ECR_REPO   := bearlyawake-about
ABOUT_ECR_URI     = $(ECR_REGISTRY)/$(ABOUT_ECR_REPO)

# About's static export bakes NEXT_PUBLIC_APP_URL into the build (links
# back to the main web app), so the image is env-specific. Default
# points at the sandbox web URL; override per env, e.g.:
#   make push-about NEXT_PUBLIC_APP_URL=https://bearlyawake.io
NEXT_PUBLIC_APP_URL ?= https://sandbox.bearlyawake.io

build-all:  build-custom-message build-signup build-confirm-sign-up build-auto-sign-in build-resend-confirmation build-sign-in build-forgot-password build-reset-password build-refresh build-sign-out

build-custom-message:
	$(BUILD) -o dist/custommessage/bootstrap ./cmd/custommessage

build-signup:
	$(BUILD) -o dist/signup/bootstrap ./cmd/signup

build-confirm-sign-up:
	$(BUILD) -o dist/confirmsignup/bootstrap ./cmd/confirmsignup

build-auto-sign-in:
	$(BUILD) -o dist/autosignin/bootstrap ./cmd/autosignin

build-resend-confirmation:
	$(BUILD) -o dist/resendconfirmation/bootstrap ./cmd/resendconfirmation

build-sign-in:
	$(BUILD) -o dist/signin/bootstrap ./cmd/signin

build-forgot-password:
	$(BUILD) -o dist/forgotpassword/bootstrap ./cmd/forgotpassword

build-reset-password:
	$(BUILD) -o dist/resetpassword/bootstrap ./cmd/resetpassword

build-refresh:
	$(BUILD) -o dist/refresh/bootstrap ./cmd/refresh

build-sign-out:
	$(BUILD) -o dist/signout/bootstrap ./cmd/signout

tidy:
	go mod tidy

clean:
	rm -rf dist

# Apply sandbox Terraform with the current git SHA as the web image
# tag. -var web_image_tag is required by the sandbox state (the
# variable has a validation rule rejecting empty values) — passing it
# here means manual `terraform apply` in environments/sandbox/ would
# need -var or this Makefile target.
#
# Then force a fresh API Gateway deployment unconditionally; guards
# against the deployment-trigger logic missing a change.
sandbox-apply:
	cd environments/sandbox && terraform apply -var web_image_tag=$(IMAGE_SHA)
	@$(MAKE) sandbox-deploy

# Force a fresh API Gateway deployment without re-running terraform apply.
# Use when the stage is suspected stale (500s with API Gateway error envelope)
# but Terraform sees no drift.
sandbox-deploy:
	@REST_API_ID=$$(cd environments/sandbox && terraform output -raw auth_api_id) && \
	  aws apigateway create-deployment \
	    --rest-api-id $$REST_API_ID \
	    --stage-name sandbox \
	    --description "make sandbox-deploy" \
	    --region $(AWS_REGION) > /dev/null && \
	  echo "✅ API Gateway deployment refreshed (rest-api-id=$$REST_API_ID stage=sandbox)"

# Smoke-test every auth route against the public custom domain. Fails loud
# if any route returns API Gateway's raw error envelope instead of ours.
sandbox-smoke:
	@./shell/smoke-auth-routes.sh

# Authenticate the local Docker daemon to push to ECR. Token is valid
# for 12h; re-run if pushes start failing with 401.
ecr-login:
	@aws ecr get-login-password --region $(AWS_REGION) | \
	  docker login --username AWS --password-stdin $(ECR_REGISTRY) > /dev/null
	@echo "✅ Logged into ECR ($(AWS_REGION))"

# Build the web container for ARM64 Fargate. buildx --load puts the
# image in the local Docker engine so `push-web` can find it. Tagged
# with the current git short SHA only — the ECR repo is IMMUTABLE so
# pushing the same SHA twice fails; commit before re-pushing.
build-web:
	@docker buildx build \
	  --platform linux/arm64 \
	  --tag $(WEB_ECR_URI):$(IMAGE_SHA) \
	  --file apps/web/Dockerfile \
	  --load \
	  .
	@echo "✅ Built $(WEB_ECR_URI):$(IMAGE_SHA)"

# Build, authenticate, and push web. The pushed SHA is what
# sandbox-apply pins the ECS task def to via var.web_image_tag.
push-web: build-web ecr-login
	@docker push $(WEB_ECR_URI):$(IMAGE_SHA)
	@echo "✅ Pushed $(WEB_ECR_URI):$(IMAGE_SHA)"

# Build the about static export wrapped in nginx for ARM64 Fargate.
# NEXT_PUBLIC_APP_URL is baked into the build — see the variable
# definition above for override syntax.
build-about:
	@docker buildx build \
	  --platform linux/arm64 \
	  --build-arg NEXT_PUBLIC_APP_URL=$(NEXT_PUBLIC_APP_URL) \
	  --tag $(ABOUT_ECR_URI):$(IMAGE_SHA) \
	  --file apps/about/Dockerfile \
	  --load \
	  .
	@echo "✅ Built $(ABOUT_ECR_URI):$(IMAGE_SHA) (NEXT_PUBLIC_APP_URL=$(NEXT_PUBLIC_APP_URL))"

# Build, authenticate, and push about. Same IMMUTABLE rules as web —
# IMAGE_SHA must be unique per push.
push-about: build-about ecr-login
	@docker push $(ABOUT_ECR_URI):$(IMAGE_SHA)
	@echo "✅ Pushed $(ABOUT_ECR_URI):$(IMAGE_SHA)"

# Convenience: push the current commit's web image to ECR, then apply
# sandbox Terraform with the same SHA so the ECS task def picks up the
# new image. Both halves derive IMAGE_SHA from `git rev-parse --short
# HEAD`, so the pushed tag and the applied tag are guaranteed to match.
deploy-web-sandbox: push-web sandbox-apply
