package main

import (
	"final-project/database/db"
	"final-project/pkg/api"
	"fmt"
	"net/http"
)

func main() {

	err := db.Init("scheduler.db")
	if err != nil {
		fmt.Println("Ошибка запуска БД:", err)

	}
	api.Init()
	fs := http.FileServer(http.Dir("./web"))
	http.Handle("/", fs)
	err = http.ListenAndServe(":7540", nil)
	if err != nil {
		fmt.Println("Ошибка запуска:", err)
	}
}
