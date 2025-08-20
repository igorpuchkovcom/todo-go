package main

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"

	"todo-go/internal/handlers"
)

// handler serves as the entry point for the create task Lambda. It simply
// forwards the call to the handlers package. This small wrapper adheres to
// the Lambda expectations for a handler signature.
func handler(ctx context.Context, event events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return handlers.CreateTask(ctx, event)
}

func main() {
	lambda.Start(handler)
}
