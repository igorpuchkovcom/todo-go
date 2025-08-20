# Todo API in Go

This repository is a Go port of the original TypeScript/Express serverless
application located at `https://github.com/igorpuchkovcom/todo`. It provides
simple CRUD operations for managing to‑do items backed by Amazon DocumentDB
(compatible with MongoDB) and exposes its functionality through AWS Lambda
functions behind an API Gateway. Authentication is delegated to Amazon
Cognito via an API Gateway authorizer, just like the original project.

## Features

* **Create a task** – POST `/tasks/create` with a JSON body containing
  `title` and `description`.
* **List tasks** – GET `/tasks/get` to retrieve all tasks. The response
  maps task IDs to task objects, mirroring the original implementation.
* **Update a task** – PUT `/tasks/update/{id}` with a JSON body containing
  new `title` and `description` values.
* **Delete a task** – DELETE `/tasks/delete/{id}` to remove a task.

## Getting Started

1. Install Go ≥ 1.20.
2. Clone this repository and run `go mod tidy` to fetch dependencies.
3. Build the binaries for deployment:

   ```bash
   GOOS=linux GOARCH=amd64 go build -o bin/get ./cmd/get
   GOOS=linux GOARCH=amd64 go build -o bin/create ./cmd/create
   GOOS=linux GOARCH=amd64 go build -o bin/update ./cmd/update
   GOOS=linux GOARCH=amd64 go build -o bin/delete ./cmd/delete
   ```

4. Deploy using the Serverless Framework, ensuring you set the
   `DocumentDBHost`, `DatabaseName` and `ApiGatewayAuthorizerId` environment
   variables in your terminal or CI/CD pipeline:

   ```bash
   npm install -g serverless
   sls deploy
   ```

## Environment Variables

* `DocumentDBHost` – The MongoDB connection string for your Amazon DocumentDB
  cluster. If this value does not start with `mongodb://` the prefix is
  automatically added at runtime.
* `DatabaseName` – The logical database to use within the cluster. Defaults
  to `todo` if unspecified.
* `ApiGatewayAuthorizerId` – The identifier of the Cognito authorizer used
  by API Gateway to secure the endpoints.

## Notes

This Go implementation faithfully reproduces the behaviour of the original
TypeScript project but leverages Go’s strong typing and concurrency model. It
opens and closes a MongoDB connection per request, which is appropriate in
serverless environments where Lambdas are short‑lived. If running in a
long‑lived environment consider reusing clients for efficiency.