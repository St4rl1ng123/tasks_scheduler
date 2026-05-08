// Вот тут уже:
// 1 читаем JSON
// 2 валидириуем
// 3 вызываем db
// 4 возвращаем JSON

package api

import (
	"Task-Scheduler/pkg/db"
	"encoding/json"
	"net/http"
	"time"
)

// функция ответа JSON
func writeJSON(w http.ResponseWriter, data any, status int) {
	// устанавливаем тип контента
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	// HTTP статус
	w.WriteHeader(status)
	// кодируем данные и отправляем ответ
	json.NewEncoder(w).Encode(data)
}

// идём по пунктам Тз:
// 3 ставим текущую дату - если дата пустая
// 4 парсим строки даты в объект time.Time
// 5 вычисляем следующую дату по правилам повторения repeat
// 6 проверка и корректировка
func checkDate(task *db.Task) error {
	// получаем текю дату и время
	now := time.Now()

	// 3 пункт
	if task.Date == "" {
		task.Date = now.Format(DateFormat)
	}

	// 4 пункт
	t, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		return err
	}

	// переменная для хранения следующей даты
	var next string

	if task.Repeat != "" {
		// вычисляем следующую дату
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err // if NextDate back to err - give it next
		}
	}

	// пункт 6
	//првоеряем не находится ли дата задачи в прошлом
	// функция afterNow возвращает true, if текущая дата (now)
	// позже задачи (t)
	if afterNow(now, t) {
		if len(task.Repeat) == 0 { // если нет правила
			task.Date = now.Format(DateFormat) // ставим текущую дату
		} else {
			task.Date = next // ставим вычисленную следующую дату
		}
	}
	// возвращаем nil - когда нет ошибки
	return nil
}

// обработчик запросов HTTP для добавления задачи (POST)
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	// 1 десериализуем JSON из тела запроса в структуру db.Task
	var task db.Task
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		}, http.StatusBadRequest)
		return
	}

	// 2 проверяем что поле title не пустое
	if task.Title == "" {
		writeJSON(w, map[string]string{
			"error": "title is required",
		}, http.StatusBadRequest)
		return
	}

	// вызываем функцию checkDate для проверки и коррекции поля
	if err := checkDate(&task); err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		}, http.StatusInternalServerError)
		return
	}

	// добавляем задачу в базу данных
	// db.AddTask возвращает ID и возможную ошибку
	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		}, http.StatusInternalServerError)
		return
	}

	// отправялем JSON with ID добавленной задачей
	writeJSON(w, map[string]int64{"id": id}, http.StatusOK) // делаем ID in JSON
}
