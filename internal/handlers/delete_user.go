package handlers

import (
	"log"
	"net/http"
	"strconv"
)

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodDelete {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.PathValue("id")
	userID, err := strconv.Atoi(id)
	if err != nil || userID <= 0 {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	res, err := h.DB.ExecContext(r.Context(), "DELETE FROM users WHERE id = $1", userID)
	if err != nil {
		log.Printf("database error: %v", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if rowsAffected == 0 {
		http.Error(w, "user not found", http.StatusNotFound) // 404, если такого ID нет
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
