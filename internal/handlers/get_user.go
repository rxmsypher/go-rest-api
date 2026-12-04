package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"
)

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Age       int       `json:"age"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// Retrieve a user by ID
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed GET", http.StatusMethodNotAllowed)
		return
	}

	idValue := r.PathValue("id")
	if idValue == "" {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(idValue, 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var user User

	err = h.DB.QueryRowContext(
		r.Context(),
		"SELECT id, name, age, status, created_at FROM users WHERE id = $1",
		id,
	).Scan(&user.ID, &user.Name, &user.Age, &user.Status, &user.CreatedAt)

	// Checking if the user exists
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	// Checking for other potential errors in the database
	if err != nil {
		log.Printf("GetUser database error: %v", err)

		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(user); err != nil {
		log.Printf("GetUser JSON response error: %v", err)
	}

}

// Retrieve all users from the database
func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	rows, err := h.DB.QueryContext(
		r.Context(),
		"SELECT id, name, age, status, created_at FROM users",
	)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	users := make([]User, 0)

	for rows.Next() {
		var u User
		err := rows.Scan(&u.ID, &u.Name, &u.Age, &u.Status, &u.CreatedAt)
		if err != nil {
			http.Error(w, "Scan error", http.StatusInternalServerError)
			return
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "Rows iteration error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(users); err != nil {
		http.Error(w, "JSON encode error", http.StatusInternalServerError)
		return
	}
}
