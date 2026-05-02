package api

import (
	"bytes"
	"encoding/json"
	"go-final-project/pkg/db"
	"net/http"
	"strconv"
	"time"
)

func afterNow(date, now time.Time) bool {
	return date.After(now)
}

func PostTaskHandler(w http.ResponseWriter, r *http.Request) {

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
	if err := decodeTask(&task, w); err != nil {
		return
	}
	idTask, err := db.AddTask(&task)
	if err != nil {
		WriteJson(w, ResponseError{Error: "Ошибка в добавлении в базу данных"}, http.StatusInternalServerError)
		return
	}
	WriteJson(w, ResponseID{ID: strconv.Itoa(idTask)}, http.StatusCreated)

}
