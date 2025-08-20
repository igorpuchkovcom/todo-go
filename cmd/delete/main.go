package main

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"

	"todo-go/internal/handlers"
)

// handler is the entry point for the delete task Lambda. It forwards
// execution to the DeleteTask handler. This wrapper ensures the function
// conforms to the expected Lambda signature.
func handler(ctx context.Context, event events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return handlers.DeleteTask(ctx, event)
}

func main() {
	lambda.Start(handler)
}
