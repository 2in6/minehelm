package auth

import "testing"

func TestPasswordRoundTrip(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword(hash, "correct horse battery staple") {
		t.Fatal("expected password to verify")
	}
	if VerifyPassword(hash, "wrong") {
		t.Fatal("expected wrong password to fail")
	}
}

func TestValidation(t *testing.T) {
	if err := ValidateUsername("ok_name-1"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateUsername("no spaces"); err == nil {
		t.Fatal("expected space to fail")
	}
	if err := ValidatePassword("short"); err == nil {
		t.Fatal("expected short password to fail")
	}
	if err := ValidatePassword("long enough password"); err != nil {
		t.Fatal(err)
	}
}
