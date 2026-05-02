package api

import (
	"github.com/go-chi/chi/v5"
)

func Init(r *chi.Mux) {
	r.Post("/api/signin", SignInHandler)
	r.HandleFunc("/api/nextdate", NextDayHandler)

	r.Post("/api/task", Auth(PostTaskHandler))
	r.Get("/api/tasks", Auth(GetTasksHandler))
	r.Get("/api/task", Auth(GetTaskHandler))
	r.Put("/api/task", Auth(EditTaskHandler))
	r.Post("/api/task/done", Auth(TaskDoneHandler))
	r.Delete("/api/task", Auth(DeleteTaskHandler))
	r.HandleFunc("/*", HandlerIndex)
}
