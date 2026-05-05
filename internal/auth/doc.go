// Package auth implements the auth-api Lambda's HTTP handlers. It maps
// API Gateway requests under /v1/auth/* to AWS Cognito calls for sign-up,
// confirmation, sign-in, password recovery, refresh, and sign-out.
//
// # Architecture: single Lambda with internal routing
//
// The whole API runs inside one AWS Lambda function. API Gateway is the
// actual routing layer — every /v1/auth/* request lands at the same
// Lambda, and NewHandler dispatches to a handler function via the routes
// map in handler.go by matching event.Resource. Cold-start runs
// main → LoadDeps once per container; warm invocations reuse the SDK
// client and env vars captured in the handler closure.
//
// We deliberately did not split into Lambda-per-route. The endpoints
// all do nearly identical work (parse JSON → call one Cognito API →
// return JSON), so the costs of multiplying them outweigh the benefits.
//
// Tradeoffs we accepted by going monolithic:
//
//   - One IAM role grants every Cognito action this binary needs
//     instead of one role per route with the minimum action. A single
//     compromised handler has access to whatever else the role grants;
//     we keep that surface bounded by only granting actions the code
//     actually calls (see environments/sandbox/lambda_auth_api.tf).
//   - One deployment artifact, so every code change ships every
//     handler. No independent versioning per route.
//   - One cold-start budget. The first request per warm container pays
//     the full SDK init cost; subsequent requests share it.
//
// What we got in return:
//
//   - One binary to build, version, deploy, and observe in CloudWatch.
//   - Init-time deps construction reused across all routes.
//   - One place to add cross-cutting concerns (logging, metrics, panic
//     recovery) without per-Lambda duplication.
//
// Revisit if any handler grows materially heavier than the others (so
// they need different memory/timeout limits), develops different scaling
// characteristics, or needs IAM permissions the others shouldn't have.
package auth
