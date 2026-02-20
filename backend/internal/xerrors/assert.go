package xerrors

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func AssertAppError(t *testing.T, err error, expectedCode ErrorCode) *AppError {
	t.Helper()
	var appErr *AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, expectedCode, appErr.Code)
	return appErr
}
