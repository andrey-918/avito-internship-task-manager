package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"task-manager/models"

	"github.com/gorilla/mux"
)

func GetTasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := models.GetTasks()
	if err != nil {
		http.Error(w, "Failed to fetch tasks", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

func CreateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task models.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	id, err := models.CreateTask(task)
	if err != nil {
		http.Error(w, "Failed to create task", http.StatusInternalServerError)
		return
	}
	createdTask, err := models.GetTaskByID(id)
	if err != nil { 
		http.Error(w, "Failed to fetch created task", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdTask)
}

func GetTaskHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
    idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	task, err := models.GetTaskByID(id)
	if err != nil {
        if err.Error() == "no rows in result set" {
            http.Error(w, "Task not found", http.StatusNotFound)
        } else {
            http.Error(w, "Failed to fetch task", http.StatusInternalServerError)
        }
        return
    }
	w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(task)
}

func UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
    idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	var task models.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	err = models.UpdateTask(id, task)
	if err != nil {
		if errors.Is(err, models.ErrTaskNotFound) {
            http.Error(w, "Task not found", http.StatusNotFound)
        } else {
            http.Error(w, "Failed to update task", http.StatusInternalServerError)
        }
        return
	}
	w.WriteHeader(http.StatusNoContent)
}

func DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
    idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	err = models.DeleteTask(id)
	if err != nil {
		if errors.Is(err, models.ErrTaskNotFound) {
            http.Error(w, "Task not found", http.StatusNotFound)
        } else {
            http.Error(w, "Failed to delete task", http.StatusInternalServerError)
        }
        return
	}
	w.WriteHeader(http.StatusNoContent)
}