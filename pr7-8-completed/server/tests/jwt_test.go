package test

import (
	"testing"
	"web_dev/utils"
)

func TestJWTGenerateAndParse(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")

	token, err := utils.GenerateToken(42, "admin", "admin@material-express.ru")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	if token == "" {
		t.Fatal("GenerateToken returned empty token")
	}

	claims, err := utils.ParseToken(token)
	if err != nil {
		t.Fatalf("ParseToken failed: %v", err)
	}
	if claims.UserID != 42 {
		t.Errorf("UserID = %d, want 42", claims.UserID)
	}
	if claims.Role != "admin" {
		t.Errorf("Role = %q, want admin", claims.Role)
	}
	if claims.Email != "admin@material-express.ru" {
		t.Errorf("Email = %q, want admin@material-express.ru", claims.Email)
	}
	if claims.Subject != "42" {
		t.Errorf("Subject = %q, want 42", claims.Subject)
	}
	if claims.Issuer != "MATERIAL_EXPRESS" {
		t.Errorf("Issuer = %q, want MATERIAL_EXPRESS", claims.Issuer)
	}
	if claims.ExpiresAt == nil || claims.ExpiresAt.Time.Unix() <= claims.IssuedAt.Time.Unix() {
		t.Errorf("ExpiresAt is missing or not after IssuedAt: %v", claims.ExpiresAt)
	}
}

func TestJWTTamperedToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")

	token, err := utils.GenerateToken(1, "buyer", "buyer@example.com")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	if _, err := utils.ParseToken(token + "spoiled-signature"); err == nil {
		t.Error("ParseToken should fail on tampered token")
	}
}

func TestJWTWrongSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "key-one")

	token, err := utils.GenerateToken(1, "buyer", "buyer@example.com")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	t.Setenv("JWT_SECRET", "key-two")
	if _, err := utils.ParseToken(token); err == nil {
		t.Error("ParseToken should fail with a different signing key")
	}
}

func TestJWTTTLFromEnv(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("JWT_TTL_HOURS", "1")

	token, err := utils.GenerateToken(1, "buyer", "buyer@example.com")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	claims, err := utils.ParseToken(token)
	if err != nil {
		t.Fatalf("ParseToken failed: %v", err)
	}

	ttl := claims.ExpiresAt.Time.Unix() - claims.IssuedAt.Time.Unix()
	if ttl != 3600 {
		t.Errorf("TTL = %d seconds, want 3600", ttl)
	}
}
