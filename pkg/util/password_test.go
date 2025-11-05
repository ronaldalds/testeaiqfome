package util_test

import (
	"testing"

	"github.com/ronaldalds/testeaiqfome/pkg/util"
)

func TestHashPassword(t *testing.T) {
	password := "password"
	hashedPassword, err := util.HashPassword(password)
	if err != nil {
		t.Errorf("HashPassword failed: %v", err)
	}
	if hashedPassword == "" {
		t.Errorf("HashPassword returned empty string")
	}
	if !util.CheckPasswordHash(password, hashedPassword) {
		t.Errorf("CheckPasswordHash failed")
	}
	if util.CheckPasswordHash("other_password", hashedPassword) {
		t.Errorf("CheckPasswordHash failed")
	}
	if util.CheckPasswordHash(password, "other_hashed_password") {
		t.Errorf("CheckPasswordHash failed")
	}
}
