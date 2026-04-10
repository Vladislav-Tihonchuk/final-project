package main

import (
	"final-project/database/db"
	"final-project/pkg/api"
	"fmt"
	"log"
	"net/http"
)

func main() {
	err := db.Init("scheduler.db")
	if err != nil {
		fmt.Println("Ошибка запуска БД:", err)

	}
	defer db.Close()
	api.Init()
	fs := http.FileServer(http.Dir("./web"))
	http.Handle("/", fs)
	log.Println("Сервер запущен на порту 7540")
	err = http.ListenAndServe(":7540", nil)
	if err != nil {
		fmt.Println("Ошибка запуска:", err)
	}
}
