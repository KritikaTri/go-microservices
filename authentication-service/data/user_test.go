package data

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestPasswordMatches(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("correct password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	user := User{Password: string(hash)}
	if !user.PasswordMatches("correct password") {
		t.Error("correct password was rejected")
	}
	if user.PasswordMatches("incorrect password") {
		t.Error("incorrect password was accepted")
	}
}