package api

import (
	"Task-Scheduler/pkg/db"
	"encoding/json"
	"net/http"
	"time"
)

// api/task - основной эндпоинт для работы с задачами

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	// добавляем методы для
	// возможности создавания задач
	case http.MethodPost:
		addTaskHandler(w, r)
	// GET - обработка запроса
	case http.MethodGet:
		getTaskHandler(w, r)
		// PUT - для обновления задач
	case http.MethodPut:
		putTaskHandler(w, r)
		// Delete - удалить задачу
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	}
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {

	// получаем id from URL
	id := r.URL.Query().Get("id")

	// id == ""
	if id == "" {
		writeJSON(w, map[string]string{
			"error": "Не указан идентификатор",
		})
		return
	}

	// ищем задачу в БД
	task, err := db.GetTask(id)

	if err != nil {
		writeJSON(w, map[string]string{
			"error": "Задача не найдена",
		})
		return
	}
	// отправляем задачу JSON
	writeJSON(w, task)
}

func putTaskHandler(w http.ResponseWriter, r *http.Request) {

	// структура задачи
	var task db.Task

	// читаем JSON из тела
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJSON(w, map[string]string{
			"error": "invalid json",
		})
		return
	}

	// проверяем что поле title не пустое
	if task.Title == "" {
		writeJSON(w, map[string]string{
			"error": "title is required",
		})
		return
	}

	// проверяем что поле title не пустое
	if task.ID == "" {
		writeJSON(w, map[string]string{
			"error": "id is required",
		})
		return
	}

	// првоеряем дату функцией CheckDate
	err = checkDate(&task)
	if err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}

	// обновляем задачу в базе данных
	err = db.UpdateTask(&task)
	if err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}
	// отправляем пустой JSON - служит сигналом успешном запросе
	writeJSON(w, map[string]string{})
}

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	// получаем id from URL
	id := r.URL.Query().Get("id")

	// id == ""
	if id == "" {
		writeJSON(w, map[string]string{
			"error": "Не указан идентификатор",
		})
		return
	}

	// ищем задачу в БД
	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}

	// если задача одноразовая (repeat пустой)
	if task.Repeat == "" {
		// just delete this
		err = db.DeleteTask(id)
		if err != nil {
			writeJSON(w, map[string]string{
				"error": err.Error(),
			})
			return
		}
		// всё хорошо - возвращаем пустой JSON
		writeJSON(w, map[string]string{})
		return
	}
	// задача периодическая - считаем следующую дату
	next, err := NextDate(time.Now(), task.Date, task.Repeat)
	if err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}

	// обновляем только дату
	err = db.UpdateDate(next, id)
	if err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}
	// всё хорошо - возвращаем пустой JSON
	writeJSON(w, map[string]string{})
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {

	// получаем id from URL
	id := r.URL.Query().Get("id")

	// id == ""
	if id == "" {
		writeJSON(w, map[string]string{
			"error": "Не указан идентификатор",
		})
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}
	// отправляем задачу JSON
	writeJSON(w, map[string]string{})
}
