package api

import (
	"encoding/json"
	"final-project/database/db"
	"final-project/pkg/api/nextdate"
	"net/http"
	"time"
)

func doneHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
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
	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]string{
				"error": "issue deletion error",
			})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{})

	} else {
		data, err := nextdate.NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]string{
				"error": "error in calculating the next date",
			})
			return
		}
		err = db.UptadeDate(data, id)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]string{
				"error": "issue update error",
			})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{})
	}

}
