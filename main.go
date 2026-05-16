package main

import "github.com/emad/todo_app/cmd"

// @title ToDo Task Manager API
// @version 1.0
// @description REST API for managing ToDo tasks with Gin, PostgreSQL, Prometheus metrics, and simple tracing.
// @host localhost:8080
// @BasePath /
// @schemes http
func main() {
	cmd.Execute()
}
