package util_test

import (
	"testing"

	"github.com/ronaldalds/testeaiqfome/pkg/schema"
	"github.com/ronaldalds/testeaiqfome/pkg/util"
)

func TestValidate(t *testing.T) {
	t.Run("Simple validation", func(t *testing.T) {
		if err := util.ValidateStruct(&schema.RegisterSchema{
			Email:    "example@example.com",
			Name:     "name",
			Active:   true,
			Password: "password",
		}); err != nil {
			t.Errorf("ValidateStruct failed: %v", err)
		}
	})
	t.Run("Email field validation", func(t *testing.T) {
		if err := util.ValidateStruct(&schema.RegisterSchema{
			Email:    "example",
			Name:     "name",
			Active:   true,
			Password: "password",
		}); err == nil {
			t.Errorf("ValidateStruct failed to validate the email field.")
		}

		if err := util.ValidateStruct(&schema.RegisterSchema{
			Name:     "name",
			Active:   true,
			Password: "password",
		}); err == nil {
			t.Errorf("ValidateStruct failed to validate the email field.")
		}
	})

	t.Run("Name field validation", func(t *testing.T) {
		if err := util.ValidateStruct(&schema.RegisterSchema{
			Email:    "example@example.com",
			Name:     "ae",
			Active:   true,
			Password: "password",
		}); err == nil {
			t.Errorf("ValidateStruct failed to validate the name field.")
		}

		if err := util.ValidateStruct(&schema.RegisterSchema{
			Email:    "example@example.com",
			Active:   true,
			Password: "password",
		}); err == nil {
			t.Errorf("ValidateStruct failed to validate the name field.")
		}

		if err := util.ValidateStruct(&schema.RegisterSchema{
			Email:    "example@example.com",
			Name:     "aasdfafgasdfghqetytrghyfdbswrh6ytgbw46ethyrgbwqetre",
			Active:   true,
			Password: "password",
		}); err == nil {
			t.Errorf("ValidateStruct failed to validate the name field.")
		}
	})

	t.Run("Active field validation", func(t *testing.T) {
		if err := util.ValidateStruct(&schema.RegisterSchema{
			Email:    "example@example.com",
			Name:     "name",
			Password: "password",
		}); err == nil {
			t.Errorf("ValidateStruct failed to validate the active field.")
		}
	})

	t.Run("Password field validation", func(t *testing.T) {
		if err := util.ValidateStruct(&schema.RegisterSchema{
			Email:  "example@example.com",
			Name:   "name",
			Active: true,
		}); err == nil {
			t.Errorf("ValidateStruct failed to validate the password field.")
		}

		if err := util.ValidateStruct(&schema.RegisterSchema{
			Email:    "example@example.com",
			Name:     "name",
			Active:   true,
			Password: "pass",
		}); err == nil {
			t.Errorf("ValidateStruct failed to validate the password field.")
		}

		if err := util.ValidateStruct(&schema.RegisterSchema{
			Email:    "example@example.com",
			Name:     "name",
			Active:   true,
			Password: "pethw46uhwrythjgn46yhhq456hqwe65thq4thasdgfgfrasthwt6r535542524jqhjw46ass",
		}); err == nil {
			t.Errorf("ValidateStruct failed to validate the password field.")
		}
	})
}

func TestValidatePassword(t *testing.T) {
	if err := util.ValidatePassword("Password1@"); err != nil {
		t.Errorf("ValidatePassword failed: %v", err)
	}

	if err := util.ValidatePassword("Password1"); err == nil {
		t.Errorf("ValidatePassword failed: %v", err)
	}

	if err := util.ValidatePassword("Password@"); err == nil {
		t.Errorf("ValidatePassword failed: %v", err)
	}

	if err := util.ValidatePassword("password1@"); err == nil {
		t.Errorf("ValidatePassword failed: %v", err)
	}

	if err := util.ValidatePassword("Pass1@"); err == nil {
		t.Errorf("ValidatePassword failed: %v", err)
	}
}
