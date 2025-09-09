package main

import (
	"database/sql"
	"errors"
)

type User struct {
	ID       string
	Username string
	Email    string
	Password string
	Role     string
}

type Task struct {
	ID          string
	Title       string
	Description string
	Status      string
	UserID      string
}

func CreateUser(db *sql.DB, u User) error {
	_, err := db.Exec(`INSERT INTO users (username, email, password, role) VALUES ($1, $2, $3, $4)`,
		u.Username, u.Email, u.Password, u.Role)
	return err
}

func GetUserByEmail(db *sql.DB, email string) (User, error) {
	row := db.QueryRow(`SELECT id, username, email, password, role FROM users WHERE email=$1`, email)
	var u User
	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.Password, &u.Role)
	return u, err
}

func CreateTask(db *sql.DB, t Task) error {
	_, err := db.Exec(`INSERT INTO tasks (title, description, status, user_id) VALUES ($1, $2, $3, $4)`,
		t.Title, t.Description, t.Status, t.UserID)
	return err
}

func ListTasksForUser(db *sql.DB, userID string, isAdmin bool) ([]Task, error) {
	var rows *sql.Rows
	var err error
	if isAdmin {
		rows, err = db.Query(`SELECT id, title, description, status, user_id FROM tasks`)
	} else {
		rows, err = db.Query(`SELECT id, title, description, status, user_id FROM tasks WHERE user_id=$1`, userID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.UserID); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func DeleteTask(db *sql.DB, taskID, userID string, isAdmin bool) error {
	if isAdmin {
		_, err := db.Exec(`DELETE FROM tasks WHERE id=$1`, taskID)
		return err
	}
	res, err := db.Exec(`DELETE FROM tasks WHERE id=$1 AND user_id=$2`, taskID, userID)
	if err != nil {
		return err
	}
	count, _ := res.RowsAffected()
	if count == 0 {
		return errors.New("no task deleted (not owner?)")
	}
	return nil
}
