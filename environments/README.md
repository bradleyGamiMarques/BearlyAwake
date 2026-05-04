# Developer Workflow

## Understanding Environments

### Local 
Use this environment for local development.

Clone the repository and modify code on your local machine. Build the apps in the apps folder with `docker compose build`. Start containers for the apps in the apps folder with `docker compose up`.

Treat the locally checked-out source code as the source of truth: the changes on your machine are the changes included in the Docker-built image.

### Sandbox
Use the Sandbox environment to explore, build proofs of concept, discover required permissions, and experiment with infrastructure in AWS.

### Pre-production
Use the Pre-production environment as the stable version of code before deploying to production.

**TODO:** CI/CD will deploy a ephemeral stack of your PR changes into this environment and provide a link in the pull request so that the team can view your changes.

### Global
Use this environment to deploy Terraform resources that are truly global, such as the GitHub OIDC provider, API Gateway account settings, and shared Route 53 records.

### Back-End
Changes to the back-end are done via the /cmd directory. Define the Go code for AWS lambda functions and other compute here.
## Required tools

- AWS CLI
- git
- Terraform
- tflint
- yarn
- lefthook
- commitlint
- Go
- TypeScript
