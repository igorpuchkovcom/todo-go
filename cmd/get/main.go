package main

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"

	"todo-go/internal/handlers"
)

// handler is the entry point for the AWS Lambda function that retrieves all
// tasks. It simply delegates to the corresponding handler in the handlers
// package. Separating the main function from the handler simplifies unit
// testing and mirrors the structure of the original serverless functions.
func handler(ctx context.Context, _ events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return handlers.GetTasks(ctx)
}

func main() {
	lambda.Start(handler)
}
