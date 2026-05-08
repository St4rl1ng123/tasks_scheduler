package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

// глобальная переменная подключения к базе данных
var DB *sql.DB

// schema - SQL команды для создания таблицы
const schema = `
CREATE TABLE scheduler (
   id INTEGER PRIMARY KEY AUTOINCREMENT,   -- уникальный ID
   date CHAR(8) NOT NULL DEFAULT "",       -- дата YYYYMMDD
   title VARCHAR(255) NOT NULL DEFAULT "", -- заголовок
   comment TEXT NOT NULL DEFAULT "",       -- комментарий
   repeat VARCHAR(128) NOT NULL DEFAULT "" -- правило повторения
   );
   
CREATE INDEX idx_date ON scheduler(date);  -- индекс по дате
`

// Init - инициализация базы данных
// если файла нет - создаём базу, таблицу и индекс
func Init(dbFile string) error {

	// проверка существования файла
	_, err := os.Stat(dbFile)

	// флаг: нужно ли создавать таблицу
	var install bool

	// если есть ошибка - значит файла нет
	if err != nil {
		install = true
	}

	// SQLite - создаст файл, если его нет
	DB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}

	// если файл новый, создаём таблицу и индекс
	if install {
		_, err = DB.Exec(schema)
		if err != nil {
			return err
		}
	}

	// Если всё хорошо - ошибок нет
	return nil
}
