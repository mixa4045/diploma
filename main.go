package main

import (
	"diploma/pkg/api"
	"diploma/pkg/db"
	"diploma/pkg/server"
)

func main() {
	// Инициализация подключения к базе данных
	scheduler, err := db.Init(db.GetDBPath())
	if err != nil {
		panic(err)
	}

	defer db.Close(scheduler)

	// Регистрация API обработчиков
	api.Init(scheduler)

	// Запуск HTTP-сервера
	if err := server.Run(); err != nil {
		panic(err)
	}
}
