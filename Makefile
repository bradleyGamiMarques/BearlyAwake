.PHONY: build-all build-custom-message build-auth-api build-signup build-confirm-sign-up build-auto-sign-in build-resend-confirmation build-sign-in build-forgot-password build-reset-password build-refresh build-sign-out clean tidy \
        sandbox-apply sandbox-deploy sandbox-smoke

GOOS    := linux
GOARCH  := arm64
LDFLAGS := -s -w
BUILD   := CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -buildvcs=true -ldflags "$(LDFLAGS)"

AWS_REGION ?= us-east-1

build-all:  build-auth-api build-custom-message build-signup build-confirm-sign-up build-auto-sign-in build-resend-confirmation build-sign-in build-forgot-password build-reset-password build-refresh build-sign-out

build-auth-api:
	$(BUILD) -o dist/auth-api/bootstrap ./cmd/auth-api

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

# Apply sandbox Terraform and then force a fresh API Gateway deployment.
# The unconditional create-deployment guards against the deployment-trigger
# logic missing a change — every apply produces a guaranteed-fresh stage.
sandbox-apply:
	cd environments/sandbox && terraform apply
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
