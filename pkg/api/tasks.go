package api

import (
	"Task-Scheduler/pkg/db"
	"net/http"
)

// структура ответа JSON
type TasksResponse struct {
	Tasks []*db.Task `json:"tasks"`
}

// обработчик GET /api/tasks
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	// разблокируем поиск
	// получаем search из URL
	search := r.URL.Query().Get("search")
	// получаем макс 50 задач
	tasks, err := db.Tasks(50, search)
	if err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		}, http.StatusInternalServerError)
		return
	}

	// если таскс = nil
	// делаем пустой слайс
	if tasks == nil {
		tasks = []*db.Task{}
	}

	// отправляем JSON
	writeJSON(w, TasksResponse{
		Tasks: tasks,
	}, http.StatusOK)
}
