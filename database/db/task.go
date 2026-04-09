package db

import (
	"fmt"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Comment string `json:"comment"`
	Title   string `json:"title"`
	Repeat  string `json:"repeat"`
}

func AddTask(task *Task) (int64, error) {
	var id int64
	query := `INSERT INTO scheduler (date,title,comment,repeat) VALUES (?, ?, ?, ?)`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err == nil {
		id, err = res.LastInsertId()
	}
	return id, err
}

func GetTask(id string) (*Task, error) {
	var task Task
	err := db.QueryRow(`select id,date,title,comment,repeat from scheduler where id= ?`, id).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		return nil, err
	}

	return &task, nil
}

func UpdateTask(task *Task) error {
	query := `UPDATE scheduler SET date= ?, title= ?,comment= ?, repeat=  ? where id= ?`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, &task.ID)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf(`incorrect id for updating task`)
	}
	return nil
}
func UptadeDate(data, id string) error {
	query := `update scheduler set date= ? where id= ?`
	_, err := db.Exec(query, data, id)
	if err != nil {
		return fmt.Errorf("date update error")
	}
	return nil
}

func DeleteTask(id string) error {
	query := `delete from scheduler where id= ?`
	res, err := db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("issue deletion error")
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf(`incorrect id for updating task`)
	}
	return nil
}

func Tasks(limit int) ([]*Task, error) {
	var tasks []*Task
	rows, err := db.Query(`select id,date,title,comment,repeat from scheduler order by date asc limit ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var t Task
		err = rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, &t)
	}
	if tasks == nil {
		tasks = []*Task{}
	}
	return tasks, nil
}
