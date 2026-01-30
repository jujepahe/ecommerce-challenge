package catalog

import "fmt"

type ValidationError struct {
	message string
}

func (e ValidationError) Error() string {
	return e.message
}

func NewValidationError(message string) ValidationError {
	return ValidationError{message: message}
}

func NewValidationErrorf(format string, args ...any) ValidationError {
	return NewValidationError(fmt.Sprintf(format, args...))
}

type NotFoundError struct {
	message string
}

func (e NotFoundError) Error() string {
	return e.message
}
func NewNotFoundError(message string) NotFoundError {
	return NotFoundError{message: message}
}

func NewNotFoundErrorf(format string, args ...any) NotFoundError {
	return NewNotFoundError(fmt.Sprintf(format, args...))
}

type AlreadyExistsError struct {
	message string
}

func (e AlreadyExistsError) Error() string {
	return e.message
}

func NewAlreadyExistsError(message string) AlreadyExistsError {
	return AlreadyExistsError{message: message}
}

func NewAlreadyExistsErrorf(format string, args ...any) AlreadyExistsError {
	return NewAlreadyExistsError(fmt.Sprintf(format, args...))
}
