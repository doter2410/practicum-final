package api

import (
	"encoding/json"
	"fmt"
	"go-final-project/pkg/db"
	"net/http"
	"time"
)

const layout = "20060102"

type ResponseID struct {
	ID string `json:"id"`
}

type ResponseError struct {
	Error string `json:"error"`
}

func WriteJson(w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	resp, err := json.Marshal(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Write(resp)
}

func CheckDate(task *db.Task) error {
	now, _ := time.Parse(layout, time.Now().Format(layout))
	if task.Date == "" || task.Date == "today" {
		task.Date = now.Format(layout)
	}
	t, err := time.Parse(layout, task.Date)
	if err != nil {
		return err
	}
	var next string
	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}
	if ok := afterNow(now, t); ok {
		if len(task.Repeat) == 0 {
			task.Date = now.Format(layout)
		} else {
			task.Date = next
		}
	}
	return nil
}
func decodeTask(task *db.Task, w http.ResponseWriter) error {
	if task.Title == "" {
		WriteJson(w, ResponseError{Error: "Пожалуйста, заполните заголовок"}, http.StatusBadRequest)
		return fmt.Errorf("пустой заголовок")
	}
	if err := CheckDate(task); err != nil {
		WriteJson(w, ResponseError{Error: "Неправильный формат даты"}, http.StatusBadRequest)
		return err
	}
	return nil
}
