package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestMakeJWT(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret"
	expiresIn := time.Hour

	before := time.Now()
	tokenString, err := MakeJWT(userID, secret, expiresIn)
	after := time.Now()

	if err != nil {
		t.Fatalf("MakeJWT() error: %v", err)
	}

	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			return []byte(secret), nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
	)
	if err != nil {
		t.Fatalf("Cannot parse and verify token: %v", err)
	}
	if !token.Valid {
		t.Fatal("Expected a valid token")
	}

	if claims.Subject != userID.String() {
		t.Errorf("Subject = %q, want %q", claims.Subject, userID.String())
	}
	if claims.Issuer != "chirpy-access" {
		t.Errorf("Issuer = %q, want %q", claims.Issuer, "chirpy-access")
	}

	if claims.IssuedAt == nil || claims.ExpiresAt == nil {
		t.Fatal("IssuedAt and ExpiresAt must be present")
	}

	minIssuedAt := before.Truncate(jwt.TimePrecision)
	maxIssuedAt := after.Truncate(jwt.TimePrecision)
	if claims.IssuedAt.Before(minIssuedAt) || claims.IssuedAt.After(maxIssuedAt) {
		t.Errorf("IssuedAt = %v, want between %v and %v",
			claims.IssuedAt.Time, minIssuedAt, maxIssuedAt)
	}

	minExpiresAt := before.Add(expiresIn).Truncate(jwt.TimePrecision)
	maxExpiresAt := after.Add(expiresIn).Truncate(jwt.TimePrecision)
	if claims.ExpiresAt.Before(minExpiresAt) || claims.ExpiresAt.After(maxExpiresAt) {
		t.Errorf("ExpiresAt = %v, want between %v and %v",
			claims.ExpiresAt.Time, minExpiresAt, maxExpiresAt)
	}
}

func TestValidateJWT(t *testing.T) {
	userID := uuid.New()
	const secret = "test-secret"

	tests := []struct {
		name      string
		secret    string
		expiresIn time.Duration
		wantErr   error
	}{
		{
			name:      "valid token",
			secret:    secret,
			expiresIn: time.Hour,
		},
		{
			name:      "wrong secret",
			secret:    "wrong-secret",
			expiresIn: time.Hour,
			wantErr:   jwt.ErrTokenSignatureInvalid,
		},
		{
			name:      "expired token",
			secret:    secret,
			expiresIn: -time.Hour,
			wantErr:   jwt.ErrTokenExpired,
		},
		{
			name:      "zero expiration",
			secret:    secret,
			expiresIn: 0,
			wantErr:   jwt.ErrTokenExpired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenString, err := MakeJWT(userID, secret, tt.expiresIn)
			if err != nil {
				t.Fatalf("MakeJWT() error: %v", err)
			}

			got, err := ValidateJWT(tokenString, tt.secret)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateJWT() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				if got != uuid.Nil {
					t.Errorf("Expected zero UUID on error, got %v", got)
				}
				return
			}

			if got != userID {
				t.Errorf("ValidateJWT() = %v, want %v", got, userID)
			}
		})
	}
}

func TestValidateJWTMalformedToken(t *testing.T) {
	for _, tokenString := range []string{"", "not-a-jwt", "a.b.c"} {
		t.Run(tokenString, func(t *testing.T) {
			got, err := ValidateJWT(tokenString, "test-secret")
			if err == nil {
				t.Fatal("Expected an error for a malformed token")
			}
			if got != uuid.Nil {
				t.Errorf("Expected zero UUID on error, got %v", got)
			}
		})
	}
}
