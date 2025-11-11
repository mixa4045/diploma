package api

import (
	"diploma/pkg/db"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJson(w, map[string]string{"error": "ошибка десереализации JSON"}, http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		writeJson(w, map[string]string{"error": "не указан заголовок задачи"}, http.StatusBadRequest)
		return
	}

	now := time.Now()
	var t time.Time

	if task.Date == "" {
		task.Date = now.Format(DateFormat)
	}

	t, err = time.Parse(DateFormat, task.Date)
	if err != nil {
		writeJson(w, map[string]string{"error": "дата представлена в неправильном формате"}, http.StatusBadRequest)
		return
	}

	var nextDate string

	if task.Repeat != "" {
		nextDate, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeJson(w, map[string]string{"error": "правило повторения указано в неправильном формате"}, http.StatusBadRequest)
			return
		}
	}

	if afterNow(now, t) {
		if len(task.Repeat) == 0 {
			task.Date = now.Format(DateFormat)
		} else {
			task.Date = nextDate
		}
	}

	addedTask, err := db.Init(db.GetDBPath())
	if err != nil {
		writeJson(w, map[string]string{"error": "ошибка подключения к базе данных"}, http.StatusInternalServerError)
		return
	}
	id, err := addedTask.AddTask(&task)
	if err != nil {
		writeJson(w, map[string]string{"error": "ошибка добавления задачи"}, http.StatusInternalServerError)
		return
	}

	writeJson(w, map[string]string{"id": fmt.Sprintf("%d", id)}, http.StatusOK)

}
