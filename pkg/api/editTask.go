package api

import (
	"bytes"
	"encoding/json"
	"go-final-project/pkg/db"
	"net/http"
)

func EditTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	var buf bytes.Buffer

	_, err := buf.ReadFrom(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err = json.Unmarshal(buf.Bytes(), &task); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if task.ID == "" {
		WriteJson(w, ResponseError{Error: "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}

	if err := decodeTask(&task, w); err != nil {
		return
	}

	err = db.UpdateTask(&task)
	if err != nil {
		WriteJson(w, ResponseError{Error: "Ошибка редактирования задачи"}, http.StatusInternalServerError)
		return
	}
	WriteJson(w, map[string]any{}, http.StatusOK)

}
