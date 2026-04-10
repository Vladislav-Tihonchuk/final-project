package api

import (
	"encoding/json"
	db "final-project/database/db"
	"final-project/pkg/api/nextdate"
	"net/http"
	"strconv"
	"time"
)

func checkDate(task *db.Task) error {
	now := time.Now()
	var t time.Time
	if task.Date == "" {
		task.Date = time.Now().Format("20060102")
		return nil
	}
	t, err := time.Parse("20060102", task.Date)
	if err != nil {
		return err

	}
	nowDate, _ := time.Parse("20060102", now.Format("20060102"))
	if task.Repeat != "" {
		if t.Before(nowDate) {
			next, err := nextdate.NextDate(nowDate, task.Date, task.Repeat)
			if err != nil {
				return err
			}
			task.Date = next
		}
		return nil
	}

	if t.Before(nowDate) {
		task.Date = nowDate.Format("20060102")
	}

	return nil

}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return

	}
	if task.Title == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "title is required",
		})
		return
	}
	err = checkDate(&task)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}
	id, err := db.AddTask(&task)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"id": strconv.FormatInt(id, 10),
	})
}
