package bookings

type applicationErrorKind uint8

const (
	applicationBadRequest applicationErrorKind = iota + 1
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

func notFound(message string) error {
	return &applicationError{kind: applicationNotFound, message: message}
}

func conflict(message string) error {
	return &applicationError{kind: applicationConflict, message: message}
}
