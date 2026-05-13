// Command custom-message is the Lambda entry point for Cognito's Custom
// Message trigger. It delegates rendering to internal/custommessage.
package main

import (
	"github.com/aws/aws-lambda-go/lambda"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/custommessage"
)

func main() {
	lambda.Start(custommessage.Handler)
}
