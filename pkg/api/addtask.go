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
	//var next string
	now := time.Now()

	if task.Date == "" || task.Date == "today" {
		task.Date = now.Format(formDate)
	}

	t, err := time.Parse(formDate, task.Date)
	if err != nil {
		return fmt.Errorf("invalid date from task %v\n", err)
	}

	if task.Repeat != "" {
		_, err = service.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("invalid repeat from task %v\n", err)
		}
	}

	if service.AfterDate(now, t) {
		// в тз зачем то предлагают установить дату как дату следующего выполнения, а для чего??? сутки не мог понять че происходит
		// if len(task.Repeat) == 0 {
		task.Date = now.Format(formDate)
		// } else {
		//     task.Date = next
	}
	return nil
}

func addTaskHandle(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		errJson(w, http.StatusBadRequest, err.Error())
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

	id, err := db.AddTask(task)
	if err != nil {
		errJson(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJson(w, http.StatusOK, map[string]int{"id": id})
}

func writeJson(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

func errJson(w http.ResponseWriter, status int, message string) {
	writeJson(w, status, map[string]string{"error": message})
}
