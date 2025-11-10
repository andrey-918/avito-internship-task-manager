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

	// CORS middleware
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	})

	r.HandleFunc("/api/tasks", handlers.GetTasksHandler).Methods("GET", "OPTIONS")
	r.HandleFunc("/api/tasks", handlers.CreateTaskHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/api/tasks/{id}", handlers.GetTaskHandler).Methods("GET", "OPTIONS")
	r.HandleFunc("/api/tasks/{id}", handlers.UpdateTaskHandler).Methods("PUT", "OPTIONS")
	r.HandleFunc("/api/tasks/{id}", handlers.DeleteTaskHandler).Methods("DELETE", "OPTIONS")

	log.Printf("Server started at :%s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Connection failed: %v", err)
	}
}
