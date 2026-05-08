package db

// добавляет задачу в базу данных
func AddTask(task *Task) (int64, error) {
	var id int64
	// SQL - запрос на вставку
	query := `
	INSERT INTO scheduler (date, title, comment, repeat)
	VALUES (?, ?, ?, ?)
	`
	// выполняем запрос
	res, err := DB.Exec(query,
		task.Date,
		task.Title,
		task.Comment,
		task.Repeat,
	)
	// проверяем сразу с правильного
	if err == nil {
		id, err = res.LastInsertId()
	}
	return id, err
}
