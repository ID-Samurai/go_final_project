package db

import (
	"database/sql"
	"errors"
	"time"
)

const (
	TaskLimit = 50
	DateFmt   = "20060102"
)

type Task struct {
	ID      int64  `json:"id" db:"id"`
	Date    string `json:"date" db:"date"`
	Title   string `json:"title" db:"title"`
	Comment string `json:"comment" db:"comment"`
	Repeat  string `json:"repeat" db:"repeat"`
}

func AddTask(task *Task) (int64, error) {
	query := `INSERT INTO scheduler(date, title, comment, repeat) VALUES(?, ?, ?, ?)`
	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}
func Tasks(limit int) ([]*Task, error) {
	if limit <= 0 {
		limit = TaskLimit
	}
	rows, err := DB.Query(`SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date ASC, id ASC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*Task
	for rows.Next() {
		t := &Task{}
		if err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat); err != nil {
			return nil, err
		}
		items = append(items, t)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if items == nil {
		items = make([]*Task, 0)
	}
	return items, nil
}
func TasksFilter(limit int, search string) ([]*Task, error) {
	if limit <= 0 {
		limit = TaskLimit
	}
	if search == "" {
		return Tasks(limit)
	}

	if dt, err := time.Parse("02.01.2006", search); err == nil {
		ds := dt.Format(DateFmt)
		r, e := DB.Query(`SELECT id, date, title, comment, repeat FROM scheduler WHERE date = ? ORDER BY date ASC, id ASC LIMIT ?`, ds, limit)
		if e != nil {
			return nil, e
		}
		return scanTasks(r)
	}

	like := "%" + search + "%"
	r, e := DB.Query(`SELECT id, date, title, comment, repeat FROM scheduler 
        WHERE title LIKE ? OR comment LIKE ? 
        ORDER BY date ASC, id ASC LIMIT ?`, like, like, limit)
	if e != nil {
		return nil, e
	}
	return scanTasks(r)
}
func scanTasks(rows *sql.Rows) ([]*Task, error) {
	defer rows.Close()
	var items []*Task
	for rows.Next() {
		t := &Task{}
		if err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat); err != nil {
			return nil, err
		}
		items = append(items, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if items == nil {
		items = make([]*Task, 0)
	}
	return items, nil
}

func GetTask(id string) (*Task, error) {
	row := DB.QueryRow(`SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`, id)
	t := &Task{}
	if err := row.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		return nil, err
	}
	return t, nil
}

func UpdateTask(task *Task) error {
	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`
	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("incorrect id for updating task")
	}
	return nil
}
func DeleteTask(id string) error {
	query := `DELETE FROM scheduler WHERE id = ?`
	res, err := DB.Exec(query, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("task not found")
	}
	return nil
}

func UpdateDate(next string, id string) error {
	query := `UPDATE scheduler SET date = ? WHERE id = ?`
	res, err := DB.Exec(query, next, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("task not found")
	}
	return nil
}
