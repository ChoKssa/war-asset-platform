package xerrors

type ErrorCode uint

const (
	UnknownError ErrorCode = iota
	InvalidCredentials
	InvalidToken
	InvalidRequest
	ServerErr
	NotFound
	AlreadyExists
	Unauthorized
	Forbidden
	InvalidInput
	Conflict
	TooManyRequests
	OTPInvalid
	OTPTooMany
)

// @Description Represents a standardized error response.
type AppError struct {
	Code    ErrorCode
	Message string
	Err     error
}

// @Description Implements the error interface for AppError.
// This method returns the error message as a string.
func (e *AppError) Error() string {
	return e.Message
}

// @Description Implements the Unwrap method for AppError, allowing for error unwrapping.
// This is useful for error handling and checking the underlying error.
func (e *AppError) Unwrap() error {
	return e.Err
}

// @Description Creates a new AppError instance with the specified error code and message.
// This function is useful for creating custom errors in the application.
func New(code ErrorCode, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

// @Description Wraps an existing error with a new AppError instance, adding a custom message and error code.
// This function is useful for adding context to existing errors.
func Wrap(code ErrorCode, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

// @Description Checks if the provided error is of type AppError and matches the specified error code.
func Is(err error, code ErrorCode) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Code == code
	}
	return false
}
