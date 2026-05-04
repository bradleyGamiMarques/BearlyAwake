# Getting started

## Front end

### Web
Web is a React / Next.js application for the https://bearlyawake.io domain.

- It is responsible for handling auth flows including (sign-in, create-account, forgot-password, reset-password, verify account, confirm-signup).

- It is responsible for handling the main features of the app including chat, topic discovery, etc.

- It is hosted in AWS Elastic Container Service

### About
About is a React / Next.js app for the https://about.bearlyawake.io domain.

- It is responsible for handling marketing of the Web application.

- It is hosted as a static site in Amazon S3 behind a CloudFront distribution.

## Notes and tradeoffs

- By hosting login/main app functionality in one app they scale together.

- React components live in a components folder and follow the pattern `[a-z]+(?:-[a-z]+)*\.component\.tsx` This is enforced by an ESLint rule
