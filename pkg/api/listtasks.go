package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"grad.project/pkg/db"
	"grad.project/pkg/service"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		errJson(w, http.StatusBadRequest, "invalid request method (get)")
		return
	}
	tasks, err := db.Tasks(50) // в параметре максимальное количество записей
	if err != nil {
		errJson(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJson(w, http.StatusOK, TasksResp{
		Tasks: tasks,
	})
}

func getTask(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		errJson(w, http.StatusBadRequest, "empty id")
		return
	}
	di, err := strconv.Atoi(id)
	if err != nil {
		errJson(w, http.StatusBadRequest, "incorrect id")
		return
	}

	task, err := db.Get(di)
	if err != nil {
		errJson(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJson(w, http.StatusOK, task)
}

func updateTask(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if r.Method != http.MethodPut {
		errJson(w, http.StatusBadRequest, "invalid request method (put)")
		return
	}

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		errJson(w, http.StatusBadRequest, "error  decoding Json")
		return
	}

	if task.ID == 0 {
		errJson(w, http.StatusBadRequest, "incorrect task.id")
		return
	}

	if task.Title == "" {
		errJson(w, http.StatusBadRequest, "incorrect task.title")
		return
	}

	err = checkDate(&task)
	if err != nil {
		errJson(w, http.StatusBadRequest, err.Error())
		return
	}

	err = db.Update(&task)
	if err != nil {
		errJson(w, http.StatusBadRequest, "задача не найдена")
		return
	}
	writeJson(w, http.StatusOK, task)
}

func doneTask(w http.ResponseWriter, r *http.Request) {
	var (
		next string
		task *db.Task
	)

	id := r.URL.Query().Get("id")
	if id == "" {
		errJson(w, http.StatusBadRequest, "empty id")
		return
	}
	di, err := strconv.Atoi(id)
	if err != nil {
		errJson(w, http.StatusBadRequest, "incorrect id")
		return
	}

	task, err = db.Get(di)
	if err != nil {
		errJson(w, http.StatusBadRequest, err.Error())
		return
	}

	if task.Repeat != "" {
		next, err = service.NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			errJson(w, http.StatusBadRequest, err.Error())
			return
		}
		task.Date = next
		err = db.Update(task)
			if err != nil {
				errJson(w, http.StatusBadRequest, err.Error())
				return
			}
	} else {
		err = db.Delete(id)
		if err != nil {
			errJson(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	writeJson(w, http.StatusOK, map[string]any{})
}

func deleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
    if id == "" {
        errJson(w, http.StatusBadRequest, "empty id")
        return
    }
    err := db.Delete(id)
    if err != nil {
        errJson(w, http.StatusBadRequest, err.Error())
        return
    }
    writeJson(w, http.StatusOK, map[string]any{})
}