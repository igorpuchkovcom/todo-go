package main

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"

	"todo-go/internal/handlers"
)

// handler is the entry point for the update task Lambda function. It
// delegates to the dedicated update handler located in the handlers package.
func handler(ctx context.Context, event events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return handlers.UpdateTask(ctx, event)
}

func main() {
	lambda.Start(handler)
}
