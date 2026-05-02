package api

import (
	"github.com/go-chi/chi/v5"
)

func Init(r *chi.Mux) {

	r.HandleFunc("/api/nextdate", NextDayHandler)
	r.Post("/api/task", PostTaskHandler)
	r.Get("/api/tasks", GetTasksHandler)
	r.Get("/api/task", GetTaskHandler)
	r.Put("/api/task", EditTaskHandler)
	r.Post("/api/task/done", TaskDoneHandler)
	r.Delete("/api/task", DeleteTaskHandler)
	r.HandleFunc("/*", HandlerIndex)
}
