package main

import (
	"log"
	"net/http"
)

func main() {
	cfg := LoadConfig()
	db := ConnectDB(cfg)

	app := &App{DB: db, Config: cfg}

	mux := http.NewServeMux()

	mux.HandleFunc("/register", app.RegisterHandler)
	mux.HandleFunc("/login", app.LoginHandler)

	auth := AuthMiddleware(cfg.JWTSecret)
	mux.Handle("/tasks/create", auth(http.HandlerFunc(app.CreateTaskHandler)))
	mux.Handle("/tasks/list", auth(http.HandlerFunc(app.ListTasksHandler)))
	mux.Handle("/tasks/delete", auth(http.HandlerFunc(app.DeleteTaskHandler)))

	log.Println("Server running on port " + cfg.ServerPort)
	log.Fatal(http.ListenAndServe(":"+cfg.ServerPort, mux))
}
