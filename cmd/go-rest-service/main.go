package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"
	database "github.com/rxmsypher/go-rest-service/internal/databse"
	"github.com/rxmsypher/go-rest-service/internal/handlers"
)

func main() {
	loadEnv()

	// Connecting to the database
	db, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Println("Database connected")

	userHandler := &handlers.UserHandler{
		DB: db,
	}

	mux := http.NewServeMux()

	// get users
	mux.HandleFunc("GET /users/{id}", userHandler.GetUser)
	mux.HandleFunc("GET /users", userHandler.GetUsers)

	// create user
	mux.HandleFunc("POST /users", userHandler.CreateUser)

	// patch user
	mux.HandleFunc("PATCH /users/{id}", userHandler.UpdateUser)

	// delete user
	mux.HandleFunc("DELETE /users/{id}", userHandler.DeleteUser)

	log.Fatal(http.ListenAndServe(":8080", mux))

}

func loadEnv() {
	if err := godotenv.Load(); err == nil {
		return
	}
	if err := godotenv.Load("cmd/go-rest-service/.env"); err != nil {
		log.Println("no .env file, using environment variables")
	}
}
