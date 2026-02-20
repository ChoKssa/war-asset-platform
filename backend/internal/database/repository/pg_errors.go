package repository

import (
	"errors"
	"strings"

	"github.com/jackc/pgconn"
)

// isUniqueViolation returns true for Postgres unique constraint violations.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		// 23505 = unique_violation
		return pgErr.Code == "23505"
	}

	// Fallback string match (rarely needed)
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate key value violates unique constraint") ||
		strings.Contains(msg, "unique constraint")
}
