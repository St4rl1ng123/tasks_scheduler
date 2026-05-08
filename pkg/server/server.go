package server

import (
	"log"
	"net/http"
	"os"
)

func Run() error {
	// указываем директорию с файлами (относительный путь)
	webDir := "web"
	// создаём обработчик, который будет отдавать файлы из webDir
	http.Handle("/", http.FileServer(http.Dir(webDir)))
	// Получаем значение переменной окрудения TODO_PORT
	port := os.Getenv("TODO_PORT")
	// если переменная не задана, используем порт 7540 по умолчанию
	if port == "" {
		port = "7540"
	}
	// формируем адрес для сервера в зависимости от TODO_PORT
	addr := ":" + port

	// выводим сообщение, если порт не задан, по умолчанию порт :7540
	log.Println("Starting the server on port", addr, "->")
	// запускаем сервер
	return http.ListenAndServe(addr, nil)
}
