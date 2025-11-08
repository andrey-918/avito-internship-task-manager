package main

import (
	"log"
	"net/http"
	"os"

	"task-manager/database"
	"task-manager/handlers"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load("../.env")
	database.Init()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r := mux.NewRouter()
	r.HandleFunc("/api/tasks", handlers.GetTasksHandler).Methods("GET")
	r.HandleFunc("/api/tasks", handlers.CreateTaskHandler).Methods("POST")
	r.HandleFunc("/api/tasks/{id}", handlers.GetTaskHandler).Methods("GET")
	r.HandleFunc("/api/tasks/{id}", handlers.UpdateTaskHandler).Methods("PUT")
	r.HandleFunc("/api/tasks/{id}", handlers.DeleteTaskHandler).Methods("DELETE")

	log.Printf("Server started at :%s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Connection failed: %v", err)
	}
}
