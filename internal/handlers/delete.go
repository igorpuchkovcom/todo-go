package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/aws/aws-lambda-go/events"

	"todo-go/internal/db"
)

// DeleteTask removes an existing task from the database. The id must be
// supplied as a path parameter. A 400 status is returned when the id is
// missing. A 500 status is returned on internal errors. On success the
// handler returns a simple confirmation message.
func DeleteTask(ctx context.Context, event events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	id := event.PathParameters["id"]
	if id == "" {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusBadRequest,
			Body:       `{"error":"Task ID is required"}`,
		}, nil
	}
	cfg := db.NewConfig()
	if err := db.DeleteTask(ctx, cfg, id); err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusInternalServerError,
			Body:       `{"error":"Internal server error"}`,
		}, nil
	}
	respBody, _ := json.Marshal(map[string]string{"message": "Task deleted successfully"})
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(respBody),
	}, nil
}
