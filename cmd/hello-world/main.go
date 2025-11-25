package main

import (
	"context"
	"log"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/bradleyGamiMarques/BearlyAwake/internal/lambda/handlers/helloworld"
)

func init() {
	_, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		log.Fatalf("failed to load AWS config: %v", err)
	}
}

func main() {
	lambda.Start(helloworld.Handler)
}
