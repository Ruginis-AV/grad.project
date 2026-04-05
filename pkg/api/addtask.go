package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"grad.project/pkg/db"
	"grad.project/pkg/service"
)

func checkDate(task *db.Task) error {
	var next string
	now := time.Now()

	if task.Date == "" {
		task.Date = now.Format(formDate)
	}

	t, err := time.Parse(formDate, task.Date)
	if err != nil {
		return fmt.Errorf("invalid date from task %v\n", err)
	}

	if task.Repeat != "" {
		next, err = service.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("invalid repeat from task %v\n", err)
		}
	}

	if t.Before(now) {
		if task.Repeat == "" {
			task.Date = now.Format("20060102")
		} else {
			task.Date = next
		}
	}
	return nil
}

func addTaskHandle(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		errJson(w, http.StatusBadRequest, "error json decoding")
		return
	}

	if task.Title == "" {
		errJson(w, http.StatusBadRequest, "title is empty")
		return
	}

	err = checkDate(&task)
	if err != nil {
		errJson(w, http.StatusBadRequest, err.Error())
		return
	}

	id, err := db.AddTask(&task)

	writeJSON(w, http.StatusOK, map[string]int64{"id": id})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

func errJson(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
