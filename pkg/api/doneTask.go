package api

import (
	"go-final-project/pkg/db"
	"net/http"
	"time"
)

func TaskDoneHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		WriteJson(w, ResponseError{Error: "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		WriteJson(w, ResponseError{Error: err.Error()}, http.StatusBadRequest)
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			WriteJson(w, ResponseError{Error: err.Error()}, http.StatusInternalServerError)
			return
		}
		WriteJson(w, map[string]any{}, http.StatusOK)
	} else {
		now, _ := time.Parse(layout, time.Now().Format(layout))
		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			WriteJson(w, ResponseError{Error: "Ошибка обновления интервала повторений"}, http.StatusInternalServerError)
			return
		}
		err = db.UpdateDate(next, task.ID)
		if err != nil {
			WriteJson(w, ResponseError{Error: "Ошибка обновления интервала в базе данных"}, http.StatusInternalServerError)
			return
		}
		WriteJson(w, map[string]any{}, http.StatusOK)
	}

}
