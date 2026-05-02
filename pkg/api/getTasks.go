package api

import (
	"go-final-project/pkg/db"
	"net/http"
	"time"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func GetTasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.FormValue("search")
	var err error
	var tasks []*db.Task

	if search == "" {
		tasks, err = db.GetTasks(50)
	} else {
		t, parseErr := time.Parse("02.01.2006", search)
		if parseErr == nil {

			date := t.Format(layout)
			tasks, err = db.GetTasksByDate(date, 50)
		} else {

			tasks, err = db.GetTasksBySearch(search, 50)
		}
	}

	if err != nil {
		WriteJson(w, ResponseError{Error: "Ошибка получения задач"}, http.StatusBadRequest)
		return
	}
	WriteJson(w, TasksResp{Tasks: tasks}, http.StatusOK)

}
