package db

import (
	"database/sql"
	"fmt"
	"strconv"
)

type Task struct {
	ID      int    `json:"id,string"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(task Task) (int, error) {
	var id int64

	res, err := DB.Exec("INSERT INTO scheduler (date, title, comment, repeat) VALUES (:date, :title, :comment, :repeat)",
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat))

	if err == nil {
		id, err = res.LastInsertId()
	}
	return int(id), err
}

func Tasks(limit int) ([]*Task, error) {
	var t []*Task
	res, err := DB.Query("SELECT * FROM scheduler ORDER BY date LIMIT :limit",
		sql.Named("limit", limit))

	if err != nil {
		return t, err
	}
	defer res.Close()
	for res.Next() {
		result := Task{}

		err = res.Scan(&result.ID, &result.Date, &result.Title, &result.Comment, &result.Repeat)
		if err != nil {
			return t, err
		}
		t = append(t, &result)
	}

	if err := res.Err(); err != nil {
		return nil, err
	}
	if t == nil {
		t = make([]*Task, 0)
		return t, nil
	}

	return t, nil
}

func Get(id int) (*Task, error) {
	t := &Task{}
	err := DB.QueryRow("SELECT * FROM scheduler WHERE id = :id",
		sql.Named("id", id)).Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)

	if err != nil {
		return t, err
	}
	return t, nil
}

func Update(task *Task) error {
	res, err := DB.Exec("UPDATE scheduler SET date = :date, title = :title, comment = :comment, repeat = :repeat WHERE id = :id",
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat),
		sql.Named("id", task.ID))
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

func Delete(id string) error {
	if id == "" {
		return fmt.Errorf("empty id")
	}

	di, err := strconv.Atoi(id)
	if err != nil {
		return err
	}

	_, err = DB.Exec("DELETE FROM scheduler WHERE id = :id",
		sql.Named("id", di))

	return err
}
