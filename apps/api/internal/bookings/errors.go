package bookings

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

type applicationErrorKind uint8

const (
	applicationBadRequest applicationErrorKind = iota + 1
	applicationForbidden
	applicationNotFound
	applicationConflict
)

type applicationError struct {
	kind    applicationErrorKind
	message string
}

func (e *applicationError) Error() string { return e.message }

func badRequest(message string) error {
	return &applicationError{kind: applicationBadRequest, message: message}
}

func forbidden(message string) error {
	return &applicationError{kind: applicationForbidden, message: message}
}

func notFound(message string) error {
	return &applicationError{kind: applicationNotFound, message: message}
}

func conflict(message string) error {
	return &applicationError{kind: applicationConflict, message: message}
}

// checkVersion refuses a decision made on an outdated view of the record.
func checkVersion(actual, expected int) error {
	if actual != expected {
		return conflict("The record was changed; refresh and try again")
	}
	return nil
}

func mapBookingWriteError(operation string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		// Two bookings that swap places can deadlock on the exclusion constraint.
		case "23P01", "23505", "40P01":
			return conflict("The requested time is no longer available")
		}
	}
	return fmt.Errorf("%s: %w", operation, err)
}
