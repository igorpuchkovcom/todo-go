package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/aws/aws-lambda-go/events"

	"todo-go/internal/db"
	"todo-go/internal/models"
)

// GetTasks retrieves all tasks and returns them as a JSON object keyed by task
// identifiers. This mirrors the behaviour of the original TypeScript
// implementation, which transformed the list into a map keyed by id. The
// handler returns a 200 on success or a 500 on error.
func GetTasks(ctx context.Context) (events.APIGatewayProxyResponse, error) {
	cfg := db.NewConfig()
	tasks, err := db.GetAllTasks(ctx, cfg)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusInternalServerError,
			Body:       `{"error":"Internal server error"}`,
		}, nil
	}
	// Transform the slice into a map keyed by id. If duplicate ids are
	// present later entries will overwrite earlier ones; this is consistent
	// with the reduce behaviour used in the TypeScript code.
	tasksMap := make(map[string]models.Task)
	for _, t := range tasks {
		tasksMap[t.ID] = t
	}
	body, _ := json.Marshal(tasksMap)
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
	}, nil
}
