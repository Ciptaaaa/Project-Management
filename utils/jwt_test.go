package utils

import (
	"testing"
	"time"

	"github.com/Ciptaaaa/Project-Management.git/config"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func withConfig(t *testing.T, secret, expire, refreshExpire string) {
	t.Helper()

	original := config.AppConfig
	t.Cleanup(func() { config.AppConfig = original })

	config.AppConfig = &config.Config{
		JWTSecret:       secret,
		JWTExpire:       expire,
		JWTRefreshToken: refreshExpire,
	}
}

func readClaims(t *testing.T, tokenStr, secret string) jwt.MapClaims {
	t.Helper()

	claims := jwt.MapClaims{}
	if _, err := jwt.ParseWithClaims(tokenStr, claims, func(*jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	}); err != nil {
		t.Fatalf("could not read the token: %v", err)
	}
	return claims
}

func readClaimsUnverified(t *testing.T, tokenStr string) jwt.MapClaims {
	t.Helper()

	claims := jwt.MapClaims{}
	if _, _, err := jwt.NewParser().ParseUnverified(tokenStr, claims); err != nil {
		t.Fatalf("could not read the token without validating it: %v", err)
	}
	return claims
}

func flipMiddleByte(token string) string {
	b := []byte(token)
	middle := len(b) / 2
	if b[middle] == 'a' {
		b[middle] = 'b'
	} else {
		b[middle] = 'a'
	}
	return string(b)
}

func TestGenerateToken_Claims(t *testing.T) {
	withConfig(t, "a-long-enough-test-secret", "6h", "24h")

	publicID := uuid.New()
	tokenStr, err := GenerateToken(42, "admin", "person@example.com", publicID)
	if err != nil {
		t.Fatalf("GenerateToken() error: %v", err)
	}

	claims := readClaims(t, tokenStr, "a-long-enough-test-secret")

	if got, ok := claims["user_id"].(float64); !ok || int64(got) != 42 {
		t.Errorf("user_id claim = %v, want 42", claims["user_id"])
	}
	if claims["role"] != "admin" {
		t.Errorf("role claim = %v, want admin", claims["role"])
	}
	if claims["email"] != "person@example.com" {
		t.Errorf("email claim = %v, want person@example.com", claims["email"])
	}
	if claims["public_id"] != publicID.String() {
		t.Errorf("public_id claim = %v, want %s", claims["public_id"], publicID)
	}
	if _, present := claims["password"]; present {
		t.Error("the token carries a password claim")
	}

	exp, ok := claims["exp"].(float64)
	if !ok {
		t.Fatalf("exp claim is not a number: %v", claims["exp"])
	}
	if ttl := time.Until(time.Unix(int64(exp), 0)); ttl < 5*time.Hour || ttl > 6*time.Hour {
		t.Errorf("exp is %v away, want close to 6h", ttl)
	}
}

func TestGenerateToken_RejectsAnotherSecret(t *testing.T) {
	withConfig(t, "real-secret", "6h", "24h")

	tokenStr, err := GenerateToken(1, "user", "a@b.com", uuid.New())
	if err != nil {
		t.Fatalf("GenerateToken() error: %v", err)
	}

	_, err = jwt.Parse(tokenStr, func(*jwt.Token) (interface{}, error) {
		return []byte("forged-secret"), nil
	})
	if err == nil {
		t.Fatal("the token validated under a different secret, the signature is not checked")
	}
}

func TestRefreshToken_RoundTrip(t *testing.T) {
	withConfig(t, "test-secret", "6h", "24h")

	tokenStr, err := GenerateRefreshToken(777)
	if err != nil {
		t.Fatalf("GenerateRefreshToken() error: %v", err)
	}

	userID, err := ParseRefreshToken(tokenStr)
	if err != nil {
		t.Fatalf("ParseRefreshToken() error: %v", err)
	}
	if userID != 777 {
		t.Errorf("userID = %d, want 777", userID)
	}
}

func TestParseRefreshToken_Rejected(t *testing.T) {
	withConfig(t, "test-secret", "6h", "24h")

	valid, err := GenerateRefreshToken(5)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	tests := []struct {
		name  string
		token string
	}{
		{"empty string", ""},
		{"not a jwt", "just-some-text"},
		{"too few segments", "abc.def"},
		{"tampered signature", valid[:len(valid)-3] + "xyz"},
		{"tampered payload", flipMiddleByte(valid)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseRefreshToken(tc.token); err == nil {
				t.Errorf("ParseRefreshToken(%q) succeeded, want an error", tc.token)
			}
		})
	}
}

func TestParseRefreshToken_ExpiredToken(t *testing.T) {
	withConfig(t, "test-secret", "6h", "-1h")

	tokenStr, err := GenerateRefreshToken(9)
	if err != nil {
		t.Fatalf("GenerateRefreshToken() error: %v", err)
	}

	if _, err := ParseRefreshToken(tokenStr); err == nil {
		t.Fatal("an expired token was accepted")
	}
}

func TestParseRefreshToken_RejectsAlgNone(t *testing.T) {
	withConfig(t, "test-secret", "6h", "24h")

	token := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{
		"user_id": float64(1),
		"exp":     time.Now().Add(time.Hour).Unix(),
	})
	tokenStr, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("setup of the alg=none token: %v", err)
	}

	if _, err := ParseRefreshToken(tokenStr); err == nil {
		t.Fatal("an alg=none token was accepted, anyone could forge a session")
	}
}

func TestParseRefreshToken_MissingUserIDClaim(t *testing.T) {
	withConfig(t, "test-secret", "6h", "24h")

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"exp": time.Now().Add(time.Hour).Unix(),
	})
	tokenStr, err := token.SignedString([]byte("test-secret"))
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	if _, err := ParseRefreshToken(tokenStr); err == nil {
		t.Fatal("a token without a user_id claim was accepted")
	}
}

func TestGenerateToken_UnparsableDurationExpiresImmediately(t *testing.T) {
	// Known gap: ParseDuration fails silently, so a malformed JWT_EXPIRE yields a
	// token that is already expired instead of an error at startup.
	withConfig(t, "test-secret", "6 hours", "24h")

	tokenStr, err := GenerateToken(1, "user", "a@b.com", uuid.New())
	if err != nil {
		t.Fatalf("GenerateToken() error: %v", err)
	}

	claims := readClaimsUnverified(t, tokenStr)
	exp, ok := claims["exp"].(float64)
	if !ok {
		t.Fatalf("exp claim is not a number: %v", claims["exp"])
	}
	if ttl := time.Until(time.Unix(int64(exp), 0)); ttl > 2*time.Second {
		t.Errorf("token lives for %v, the ParseDuration error is now handled — update this test", ttl)
	}
}

func TestGenerateToken_EmptySecretStillSigns(t *testing.T) {
	// Known gap: an unset JWT_SECRET signs with an empty key, which anyone can
	// reproduce. Rejecting it at startup flips this test red by design.
	withConfig(t, "", "6h", "24h")

	tokenStr, err := GenerateToken(1, "admin", "a@b.com", uuid.New())
	if err != nil {
		t.Fatalf("GenerateToken() error: %v", err)
	}

	_, err = jwt.Parse(tokenStr, func(*jwt.Token) (interface{}, error) {
		return []byte(""), nil
	})
	if err != nil {
		t.Errorf("an empty secret no longer validates (%v), the guard was added — update this test", err)
	}
}
