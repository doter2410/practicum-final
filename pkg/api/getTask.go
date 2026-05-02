package api

import (
	"go-final-project/pkg/db"
	"net/http"
)

func GetTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		WriteJson(w, ResponseError{Error: "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		WriteJson(w, ResponseError{Error: "Задача не найдена"}, http.StatusBadRequest)
		return
	}
	WriteJson(w, task, http.StatusOK)

}
