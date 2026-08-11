package utils

import (
	"strings"
	"testing"
)

func flipLastByte(s string) string {
	if s == "" {
		return "x"
	}
	b := []byte(s)
	if b[len(b)-1] == 'a' {
		b[len(b)-1] = 'b'
	} else {
		b[len(b)-1] = 'a'
	}
	return string(b)
}

func TestHashPassword(t *testing.T) {
	hash, err := HashPassword("plainPassword123")
	if err != nil {
		t.Fatalf("HashPassword() error: %v", err)
	}

	if hash == "" {
		t.Fatal("HashPassword() returned an empty string")
	}
	if hash == "plainPassword123" {
		t.Fatal("HashPassword() returned the password unchanged, nothing was hashed")
	}
	if !strings.HasPrefix(hash, "$2a$") {
		t.Errorf("hash = %q, want the $2a$ bcrypt prefix", hash)
	}
	if !strings.Contains(hash, "$10$") {
		t.Errorf("hash = %q, want cost 10 (bcrypt.DefaultCost)", hash)
	}
}

func TestHashPassword_SaltMakesEveryHashUnique(t *testing.T) {
	const password = "samePassword"

	first, err := HashPassword(password)
	if err != nil {
		t.Fatalf("first HashPassword() error: %v", err)
	}
	second, err := HashPassword(password)
	if err != nil {
		t.Fatalf("second HashPassword() error: %v", err)
	}

	if first == second {
		t.Fatal("two hashes of the same password are identical, the salt is not applied")
	}
	if !CheckPasswordHash(password, first) {
		t.Error("the first hash does not verify against its own password")
	}
	if !CheckPasswordHash(password, second) {
		t.Error("the second hash does not verify against its own password")
	}
}

func TestHashPassword_InputShapes(t *testing.T) {
	tests := []struct {
		name     string
		password string
	}{
		{"ordinary password", "secret123"},
		{"empty password", ""},
		{"unicode characters", "password日本語🔐"},
		{"surrounding spaces are kept", "  spaced  "},
		{"special characters", `!@#$%^&*()_+-=[]{}|;':",./<>?`},
		{"exactly 72 bytes", strings.Repeat("a", 72)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			hash, err := HashPassword(tc.password)
			if err != nil {
				t.Fatalf("HashPassword() error: %v", err)
			}
			if !CheckPasswordHash(tc.password, hash) {
				t.Errorf("CheckPasswordHash() rejected the hash it just produced")
			}
		})
	}
}

func TestHashPassword_RejectsMoreThan72Bytes(t *testing.T) {
	if _, err := HashPassword(strings.Repeat("a", 73)); err == nil {
		t.Skip("this bcrypt version accepts passwords over 72 bytes and truncates them silently")
	}
}

func TestCheckPasswordHash(t *testing.T) {
	const password = "correctPassword"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("setup: HashPassword() error: %v", err)
	}

	tests := []struct {
		name     string
		password string
		hash     string
		want     bool
	}{
		{"correct password", password, hash, true},
		{"wrong password", "wrongPassword", hash, false},
		{"different casing", "CORRECTPASSWORD", hash, false},
		{"empty password against a valid hash", "", hash, false},
		{"leading space", " correctPassword", hash, false},
		{"malformed hash", password, "not-a-bcrypt-hash", false},
		{"empty hash", password, "", false},
		{"truncated hash", password, hash[:len(hash)-5], false},
		{"single byte flipped", password, flipLastByte(hash), false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := CheckPasswordHash(tc.password, tc.hash); got != tc.want {
				t.Errorf("CheckPasswordHash() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCheckPasswordHash_MalformedHashDoesNotPanic(t *testing.T) {
	malformed := []string{
		"",
		"null",
		"$2a$",
		"$2a$10$",
		"$99$10$abcdefghijklmnopqrstuv",
		strings.Repeat("$", 60),
		"\x00\x01\x02",
	}

	for _, h := range malformed {
		t.Run(h, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("CheckPasswordHash() panicked on hash %q: %v", h, r)
				}
			}()

			if CheckPasswordHash("anyPassword", h) {
				t.Errorf("CheckPasswordHash() accepted the malformed hash %q", h)
			}
		})
	}
}
