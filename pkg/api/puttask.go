package api

import (
	"encoding/json"
	"final-project/database/db"
	"io"
	"net/http"
)

func putTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	body, err := io.ReadAll(r.Body)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}
	err = json.Unmarshal(body, &task)
	err = json.Unmarshal(body, &task)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}
	if task.ID == "" {
		json.NewEncoder(w).Encode(map[string]string{
			"error": "empty id",
		})
		return
	}
	if task.Title == "" {
		json.NewEncoder(w).Encode(map[string]string{
			"error": "empty title",
		})
		return
	}
	err = checkDate(&task)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}
	err = db.UpdateTask(&task)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{})

}
