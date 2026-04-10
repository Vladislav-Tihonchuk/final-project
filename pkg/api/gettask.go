package api

import (
	"encoding/json"
	"final-project/database/db"
	"net/http"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		json.NewEncoder(w).Encode(map[string]string{
			"error": "id is required",
		})
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{
			"error": "task not found",
		})
		return
	}
	json.NewEncoder(w).Encode(task)
}
