package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/aws/aws-lambda-go/events"

	"todo-go/internal/db"
	"todo-go/internal/models"
)

// UpdateTask updates the title and description for a given task. The task id
// must be provided as a path parameter. The request body must contain
// non‑empty `title` and `description` fields. On success the handler
// returns the updated task. Errors are surfaced with the appropriate
// HTTP status code.
func UpdateTask(ctx context.Context, event events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	id := event.PathParameters["id"]
	if id == "" {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusBadRequest,
			Body:       `{"error":"Task ID is required"}`,
		}, nil
	}
	// Parse the body into a map. Using a map here allows clients to send
	// additional fields without breaking the handler; unknown fields are
	// ignored.
	var bodyMap map[string]string
	if err := json.Unmarshal([]byte(event.Body), &bodyMap); err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusBadRequest,
			Body:       `{"error":"Invalid request body"}`,
		}, nil
	}
	title := bodyMap["title"]
	description := bodyMap["description"]
	if title == "" || description == "" {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusBadRequest,
			Body:       `{"error":"Missing required fields"}`,
		}, nil
	}
	cfg := db.NewConfig()
	if err := db.UpdateTask(ctx, cfg, id, title, description); err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusInternalServerError,
			Body:       `{"error":"Internal server error"}`,
		}, nil
	}
	updated := models.Task{ID: id, Title: title, Description: description}
	respBody, _ := json.Marshal(map[string]any{"task": updated})
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(respBody),
	}, nil
}
