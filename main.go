package main

import (
	"Task-Scheduler/pkg/api"
	"Task-Scheduler/pkg/db"
	"Task-Scheduler/pkg/server"
	"log"
)

func main() {

	// инициализируем базу данных
	err := db.Init("scheduler.db")
	// если произошла ошибка - завершаем программу
	if err != nil {
		log.Fatal("The database is not connected", err)
	}
	// если всё успешно
	log.Println("The database has been successfully connected")
	// при завершении программы закрываем БД
	defer db.DB.Close()

	// регистрируем обработчики
	api.Init()

	// запускаем сервер
	err = server.Run()
	if err != nil {
		log.Fatal(err)
	}
}
