
package util

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestPassword(t *testing.T) {
	password := RandomString(6)

	// Test password hashing
	hashedPassword1, err := HashPassword(password)
	require.NoError(t, err)
	require.NotEmpty(t, hashedPassword1)

	// Test correct password
	err = CheckPassword(password, hashedPassword1)
	require.NoError(t, err)

	// Test incorrect password
	wrongPassword := RandomString(6)
	err = CheckPassword(wrongPassword, hashedPassword1)

	require.ErrorIs(t, err, bcrypt.ErrMismatchedHashAndPassword)

	hashedPassword2, err := HashPassword(password)
	require.NoError(t, err)
	require.NotEmpty(t, hashedPassword2)

	// Test that the two hashed passwords are different
	require.NotEqual(t, hashedPassword1, hashedPassword2)
	

}
