package api

import (
	"go-final-project/pkg/db"
	"net/http"
)

func DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		WriteJson(w, ResponseError{Error: "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}
	err := db.DeleteTask(id)
	if err != nil {
		WriteJson(w, ResponseError{Error: err.Error()}, http.StatusInternalServerError)
		return
	}
	WriteJson(w, map[string]any{}, http.StatusOK)
}
