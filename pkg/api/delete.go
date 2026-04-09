package api

import (
	"encoding/json"
	"final-project/database/db"
	"net/http"
)

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		json.NewEncoder(w).Encode(map[string]string{
			"error": "id is required",
		})
		return
	}
	err := db.DeleteTask(id)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{
			"error": "task not found",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{})
}
