// Пакет api реализует и регистрирует API обработчики
package api

import (
	"encoding/json"
	"net/http"

	"diploma/pkg/db"
)

func Init(scheduler *db.Storage) {
	http.HandleFunc("/api/signin", signinHandler)
	http.HandleFunc("/api/nextdate", nextDateHandler)
	http.HandleFunc("/api/task", auth(taskHandler))
	http.HandleFunc("/api/tasks", auth(tasksHandler))
	http.HandleFunc("/api/task/done", auth(doneTaskHandler))
}

// taskHandler проверяет, каким методом отправлен запрос
func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	case http.MethodPost:
		addTaskHandler(w, r)
	default:
		writeJson(w, map[string]string{"error": "метод не поддерживается"}, http.StatusMethodNotAllowed)
	}
}

// writeJson сериализует полученные данные в JSON для отправки ответа
func writeJson(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(statusCode)

	d, err := json.Marshal(data)
	if err != nil {
		http.Error(w, "ошибка сериализации JSON", http.StatusInternalServerError)
	}

	_, err = w.Write(d)
	if err != nil {
		http.Error(w, "ошибка выдачи ответа", http.StatusInternalServerError)
		return
	}
	//json.NewEncoder(w).Encode(data)
}
