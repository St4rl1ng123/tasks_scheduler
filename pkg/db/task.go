package db

import (
	"fmt"
	"time"
)

// модель данных
type Task struct {
	ID      string `json:"id"`      // ID записи (из БД)
	Date    string `json:"date"`    // дата в формате YYYYMMDD
	Title   string `json:"title"`   // заголовок задачи
	Comment string `json:"comment"` // комментарий
	Repeat  string `json:"repeat"`  // правило повторения
}

// Так интересно:
// HTTP → api.addTaskHandler → db.AddTask → SQLite
// и api, и db будут использовать эту структуру
// значит она должна лежать в нижнем уровне

func Tasks(limit int, search string) ([]*Task, error) {
	// складываем SQL запрос
	var query string
	// складываем параметры SQL
	var args []any

	// if search ""
	if search == "" {
		// получение задач
		query = `
	SELECT id, date, title, comment, repeat
	FROM scheduler
	ORDER BY date
	LIMIT ?
	`

		args = append(args, limit)
	} else {
		// првоерка
		// search = date?
		t, err := time.Parse("02.01.2006", search)

		if err == nil {
			// поиск по дате
			query = `
	SELECT id, date, title, comment, repeat
	FROM scheduler
	WHERE date = ?
	ORDER BY date
	LIMIT ?
	`
			// параметры для SQL
			args = append(args, t.Format("20060102"), limit)
		} else {
			// поиск по тексту
			// убрал ToLower - т.к. для кириллицы работает плохо и тесты не проходят
			search = "%" + search + "%"

			// LOWER делает поиск без учёта регистра
			query = `
	SELECT id, date, title, comment, repeat
	FROM scheduler
	WHERE LOWER(title) LIKE ?
	OR LOWER(comment) LIKE ?
	ORDER BY date
	LIMIT ?
	`

			args = append(args, search, search, limit)
		}
	}

	// SQL запрос
	// ... - распаковывает слайс о_____о
	rows, err := DB.Query(query, args...)

	if err != nil {
		return nil, err
	}

	// закрываем rows
	defer rows.Close()

	// slice задач
	var tasks []*Task

	// перебираем стркои результата
	for rows.Next() {

		// создаём задачу
		task := &Task{}

		// считываем данные
		err = rows.Scan(
			&task.ID,
			&task.Date,
			&task.Title,
			&task.Comment,
			&task.Repeat,
		)

		if err != nil {
			return nil, err
		}

		// добавляем задачу в слайс
		tasks = append(tasks, task)
	}
	// проверяем курсор на наличие ошибок
	if err = rows.Err(); err != nil {
		return nil, err
	}
	// возвращаем список задач
	return tasks, nil
}

func GetTask(id string) (*Task, error) {

	// делаем SQL - запрос
	query := `
	SELECT id, date, title, comment, repeat
	FROM scheduler
	WHERE id = ?
	`
	// создаём задачу
	task := &Task{}

	// т.к. нужна только одна запись
	// используем QueryRow
	err := DB.QueryRow(query, id).Scan(
		&task.ID,
		&task.Date,
		&task.Title,
		&task.Comment,
		&task.Repeat,
	)

	if err != nil {
		return nil, err
	}
	return task, nil
}

func UpdateTask(task *Task) error {
	// параметры SQL - запрос обновления
	query := `
	UPDATE scheduler
	SET date = ?, title = ?, comment = ?, repeat = ?
	WHERE id = ?
	`
	// выполняем обновления
	res, err := DB.Exec(
		query,
		task.Date,
		task.Title,
		task.Comment,
		task.Repeat,
		task.ID,
	)
	if err != nil {
		return err // ошибка SQL
	}

	// метод RowsAffected() возвращает количество записей к которым
	// была применена SQL команда
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	// если кол-во записей = 0
	// задача не найдена
	if count == 0 {
		return fmt.Errorf(`incorrect id for updating task`)
	}
	return nil
}

func UpdateDate(next string, id string) error {
	// параметры SQL - запрос обновления
	query := `
	UPDATE scheduler
	SET date = ?
	WHERE id = ?
	`
	// выполняем обновления
	res, err := DB.Exec(query, next, id)
	if err != nil {
		return err
	}

	// метод RowsAffected() возвращает количество записей к которым
	// была применена SQL команда
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	// если кол-во записей = 0
	// задача не найдена
	if count == 0 {
		return fmt.Errorf(`task not found`)
	}
	return nil
}

func DeleteTask(id string) error {
	// параметры SQL - запрос обновления
	query := `
	DELETE FROM scheduler
	WHERE id = ?
	`
	// выполняем обновления
	res, err := DB.Exec(query, id)
	if err != nil {
		return err
	}

	// проверяем количество удалённых строк
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	// если кол-во записей = 0
	// задача не найдена
	if count == 0 {
		return fmt.Errorf(`task not found`)
	}
	return nil
}

/*
(это строчка кода, мне очень понравилась, поэтому я решил сохранить её)
примечание: id - должен быть строкой
		but SQL back to int64
		because we r used FormatInt
		task.ID = strconv.FormatInt(id, 10)
*/
