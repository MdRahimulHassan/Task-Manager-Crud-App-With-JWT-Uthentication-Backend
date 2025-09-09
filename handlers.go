package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

type App struct {
	DB     *sql.DB
	Config Config
}

func (a *App) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string
		Email    string
		Password string
	}
	json.NewDecoder(r.Body).Decode(&req)

	hash, _ := HashPassword(req.Password, a.Config.BcryptCost)

	u := User{Username: req.Username, Email: req.Email, Password: hash, Role: "user"}
	if err := CreateUser(a.DB, u); err != nil {
		http.Error(w, "Error creating user", 400)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (a *App) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string
		Password string
	}
	json.NewDecoder(r.Body).Decode(&req)

	u, err := GetUserByEmail(a.DB, req.Email)
	if err != nil || !CheckPasswordHash(req.Password, u.Password) {
		http.Error(w, "Invalid credentials", 401)
		return
	}

	token, _ := GenerateJWT(u, a.Config.JWTSecret)
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}

func (a *App) CreateTaskHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	var req struct {
		Title       string
		Description string
	}
	json.NewDecoder(r.Body).Decode(&req)

	t := Task{Title: req.Title, Description: req.Description, Status: "pending", UserID: userID}
	if err := CreateTask(a.DB, t); err != nil {
		http.Error(w, "Error creating task", 500)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (a *App) ListTasksHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	role := r.Context().Value("role").(string)

	isAdmin := role == "admin"
	tasks, err := ListTasksForUser(a.DB, userID, isAdmin)
	if err != nil {
		http.Error(w, "Error listing tasks", 500)
		return
	}
	json.NewEncoder(w).Encode(tasks)
}

func (a *App) DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	role := r.Context().Value("role").(string)

	var req struct{ TaskID string }
	json.NewDecoder(r.Body).Decode(&req)

	isAdmin := role == "admin"
	if err := DeleteTask(a.DB, req.TaskID, userID, isAdmin); err != nil {
		http.Error(w, "Not authorized or error deleting task", 403)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
