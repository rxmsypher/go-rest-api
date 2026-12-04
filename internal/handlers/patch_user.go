package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type UpdateUserRequest struct {
	Name   *string `json:"name"`
	Age    *int    `json:"age"`
	Status *string `json:"status"`
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPatch {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.PathValue("id")

	userID, err := strconv.Atoi(id)
	if err != nil || userID <= 0 {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var reqPatchUser UpdateUserRequest

	if err := decoder.Decode(&reqPatchUser); err != nil {
		http.Error(w, "JSON decode error", http.StatusBadRequest)
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		http.Error(w, "The request body must contain only one JSON object", http.StatusBadRequest)
		return
	}

	if reqPatchUser.Name == nil &&
		reqPatchUser.Age == nil &&
		reqPatchUser.Status == nil {
		http.Error(w, "No fields to update", http.StatusBadRequest)
		return
	}

	if reqPatchUser.Name != nil {
		*reqPatchUser.Name = strings.TrimSpace(*reqPatchUser.Name)
		if *reqPatchUser.Name == "" {
			http.Error(w, "Name cannot be empty", http.StatusBadRequest)
			return
		}
	}

	if reqPatchUser.Age != nil && *reqPatchUser.Age < 18 {
		http.Error(w, "Age must be 18 or older", http.StatusBadRequest)
		return
	}

	if reqPatchUser.Status != nil {
		*reqPatchUser.Status = strings.TrimSpace(*reqPatchUser.Status)
		if *reqPatchUser.Status == "" {
			http.Error(w, "Status cannot be empty", http.StatusBadRequest)
			return
		}
		if !allowedStatus(*reqPatchUser.Status) {
			http.Error(w, "status must be active or inactive", http.StatusBadRequest)
			return
		}
	}

	query := `
        UPDATE users
        SET
            name = COALESCE($1, name),
            age = COALESCE($2, age),
            status = COALESCE($3, status)
        WHERE id = $4
        RETURNING id, name, age, status, created_at
    `

	var user User

	err = h.DB.QueryRowContext(
		r.Context(),
		query,
		reqPatchUser.Name,
		reqPatchUser.Age,
		reqPatchUser.Status,
		userID,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Age,
		&user.Status,
		&user.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	if err != nil {
		log.Printf("UpdateUser database error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(user); err != nil {
		log.Printf("UpdateUser response error: %v", err)
	}
}
