package main

import (
	"github.com/aws/aws-lambda-go/lambda"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/custommessage"
)

func main() {
	lambda.Start(custommessage.Handler)
}
