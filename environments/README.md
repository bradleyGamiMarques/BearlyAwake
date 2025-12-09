# Developer Workflow

## Understanding Environments

### Local 
Use this environment for local development. Clone the repository and modify code here.

### Ephemeral
Open a pull request into the main branch will trigger CI to automatically create an ephemeral environment for that PR. 

CI will deploy a short-lived preview of the web app and post the environment URL as a GitHub pull request comment in the form https://pr-<id>.preview.bearlyawake.io, so reviewers can access and test the changes. 

CI will automatically destroy terraform resources in AWS when the pull request is merged or closed.

⚠️ **Important!** 

Do not expect changes made in environments/ephemeral to apply to higher environments (dev, prod). 

After validating changes in ephemeral, update the corresponding Terraform files under environments/* for the higher environments.

### Dev
Use this environment as a pre-production environment for the web app. Code here should be the latest stable version and is what is currently in the main branch.

Access this environment via https://dev.bearlyawake.io

### Global
Use this environment to deploy terraform resources that are truly global e.g. GitHub OIDC provider, api_gateway_account, route53 records.

## Getting started
### Front-End 
Changes to the front-end will be made under the /apps/web directory

React components live in the /apps/web/components directory and follow the pattern `[a-z]+(?:-[a-z]+)*\.component\.tsx`

### Back-End
Changes to the back-end are done via the /cmd directory. Define the Go code for AWS lambda functions here.
## Required tools

- AWS CLI
- git
- Terraform
- tflint
- yarn
