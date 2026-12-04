package handlers

import "database/sql"

type UserHandler struct {
	DB *sql.DB
}
