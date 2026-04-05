package api

import (
	"log"
	"net/http"
	"time"

	"grad.project/pkg/service"
)

const (
	formDate = "20060102"
)

type Handler struct {
	logger *log.Logger
}

func New(logger *log.Logger) *Handler {
	return &Handler{
		logger: logger,
	}
}

func (h *Handler) Init(mux *http.ServeMux) {
	mux.HandleFunc("/api/nextdate", h.NextDayHandler)

	mux.Handle("/js/", http.StripPrefix("/js/", http.FileServer(http.Dir("./web/js"))))
	mux.Handle("/css/", http.StripPrefix("/css/", http.FileServer(http.Dir("./web/css"))))

	mux.HandleFunc("/", h.MainHandler)
	mux.HandleFunc("/favicon.ico", h.IconHandler)
	mux.HandleFunc("/api/task", h.TaskHandler)
}

func (h *Handler) MainHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./web/index.html")
}

func (h *Handler) IconHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./web/favicon.ico")
}

func (h *Handler) NextDayHandler(w http.ResponseWriter, r *http.Request) {
	now := r.FormValue("now")
	if now == "" {
		now = time.Now().Format(formDate)
	}

	date := r.FormValue("date")
	repeat := r.FormValue("repeat")
	if date == "" || repeat == "" {
		http.Error(w, "date or repeat are nil", http.StatusBadRequest)
		return
	}

	timeNow, err := time.Parse(formDate, now)
	if err != nil {
		http.Error(w, "invalid now date format", http.StatusBadRequest)
		return
	}

	nextDate, err := service.NextDate(timeNow, date, repeat)

	w.Header().Set("Content-Type", "text/plain")

	w.Write([]byte(nextDate))
}

func (h *Handler) TaskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodPost:
		addTaskHandle(w, r)
	}
}
