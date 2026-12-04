package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
)

type CreateNewUser struct {
	Name   string `json:"name"`
	Age    int    `json:"age"`
	Status string `json:"status"`
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var reqUser CreateNewUser

	if err := dec.Decode(&reqUser); err != nil {
		http.Error(w, "JSON decode error", http.StatusBadRequest)
		return
	}

	if err := dec.Decode(&struct{}{}); err != io.EOF {
		http.Error(w, "the request body must contain only one JSON object", http.StatusBadRequest)
		return
	}

	reqUser.Name = strings.TrimSpace(reqUser.Name)
	reqUser.Status = strings.TrimSpace(reqUser.Status)

	if strings.TrimSpace(reqUser.Name) == "" {
		http.Error(w, "the 'name' field is required", http.StatusUnprocessableEntity)
		return
	}
	if reqUser.Age < 18 {
		http.Error(w, "must be 18 years of age or older", http.StatusUnprocessableEntity)
		return
	}
	if reqUser.Status == "" {
		http.Error(w, "The 'status' field is required", http.StatusUnprocessableEntity)
		return
	}
	if !allowedStatus(reqUser.Status) {
		http.Error(w, "status must be active or inactive", http.StatusUnprocessableEntity)
		return
	}

	query := `
		INSERT INTO users (name, age, status)
		VALUES ($1, $2, $3)
		RETURNING id, name, age, status, created_at
	`

	var user User

	err := h.DB.QueryRowContext(
		r.Context(),
		query,
		reqUser.Name,
		reqUser.Age,
		reqUser.Status,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Age,
		&user.Status,
		&user.CreatedAt,
	)

	if err != nil {
		log.Printf("Create user database error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(user); err != nil {
		log.Printf("Create user response error: %v", err)
	}
}
