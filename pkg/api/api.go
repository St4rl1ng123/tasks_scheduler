package api

import (
	"fmt"
	"net/http"
	"time"
)

// константа формат даты
const DateFormat = "20060102"

// Init() - регистрирует все обработчики (пример из ТЗ)
func Init() {
	// если прошёл запрос на api/nexdate - вызывай nextDayHandler
	http.HandleFunc("/api/nextdate", nextDayHandler)

	http.HandleFunc("/api/task", auth(taskHandler))

	http.HandleFunc("/api/tasks", auth(tasksHandler))

	http.HandleFunc("/api/task/done", auth(doneTaskHandler))

	http.HandleFunc("/api/signin", signinHandler)
	// я потратил полтора-два часа на исправлении ошибки
	// а по итогу в Init() в хендлере tasks
	// я написал auth(taskHandler) :))))))))
	// всем спасибо
}

// nextDayHandler - обработчик GET /api/nextdate
func nextDayHandler(w http.ResponseWriter, r *http.Request) {

	// получаем параметры из запроса
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeatStr := r.FormValue("repeat")

	// обрабатываем дни
	var now time.Time
	var err error

	if nowStr == "" {
		// если now не передан, берём текущее значение
		now = time.Now()
	} else {
		// иначе парсим
		now, err = time.Parse(DateFormat, nowStr)
		if err != nil {
			http.Error(w, "invalid now", http.StatusBadRequest)
			return
		}
	}

	// проверка date
	if dateStr == "" {
		http.Error(w, "date is required", http.StatusBadRequest)
		return
	}

	// вызываем функцию NextDate
	result, err := NextDate(now, dateStr, repeatStr)
	if err != nil {
		// если ошибка, возвращаем её в текст
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// возвращаем результат
	fmt.Fprint(w, result)
}
