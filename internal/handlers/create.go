package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/aws/aws-lambda-go/events"

	"todo-go/internal/db"
	"todo-go/internal/models"
)

// CreateTask handles requests to create a new to‑do item. It expects the
// request body to be a JSON object with `title` and `description` fields.
// Both fields are required. On success the handler responds with HTTP 200
// and returns a message plus the identifier of the newly created task. On
// validation errors the handler responds with HTTP 400. For all other
// errors the handler responds with HTTP 500.
func CreateTask(ctx context.Context, event events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var input models.Task
	if err := json.Unmarshal([]byte(event.Body), &input); err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusBadRequest,
			Body:       `{"error":"Invalid request body"}`,
		}, nil
	}
	if input.Title == "" || input.Description == "" {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusBadRequest,
			Body:       `{"error":"Missing required fields"}`,
		}, nil
	}
	cfg := db.NewConfig()
	id, err := db.InsertTask(ctx, cfg, &input)
	if err != nil {
		// Hide the implementation detail from clients but return a 500 status
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusInternalServerError,
			Body:       `{"error":"Internal server error"}`,
		}, nil
	}
	// Include the id in the response for convenience. This is not strictly
	// required but helps clients link to the newly created resource.
	input.ID = id
	respMap := map[string]any{
		"message": "New task created successfully",
		"id":      id,
	}
	respBody, _ := json.Marshal(respMap)
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(respBody),
	}, nil
}
