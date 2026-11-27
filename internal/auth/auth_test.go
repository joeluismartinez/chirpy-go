package auth

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestHash(t *testing.T) {
	passTest := "password"
	hash, err := HashPassword(passTest)

	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	if hash == passTest {
		t.Fatalf("hash must not equal plaintext password")
	}
}

func TestCheckHashwordPass(t *testing.T) {
	passwd := "password"
	hash, err := HashPassword(passwd)

	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	checkedHash, err := CheckPasswordHash(passwd, hash)
	if err != nil {
		t.Fatalf("hashed and passwd do not match: %v", err)
	}

	if checkedHash != true {
		t.Fatalf("hashed and passwd do not match: %v", err)
	}
}

func TestJWTRoundTrip(t *testing.T) {
	userID := uuid.New()
	token, err := MakeJWT(userID, "secret", time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT() error = %v", err)
	}

	got, err := ValidateJWT(token, "secret")
	if err != nil {
		t.Fatalf("ValidateJWT() error = %v", err)
	}
	if got != userID {
		t.Fatalf("ValidateJWT() = %v, want %v", got, userID)
	}
}

func TestValidateJWTExpired(t *testing.T) {
	token, err := MakeJWT(uuid.New(), "secret", -time.Minute)
	if err != nil {
		t.Fatalf("MakeJWT() error = %v", err)
	}

	got, err := ValidateJWT(token, "secret")
	if !errors.Is(err, jwt.ErrTokenExpired) {
		t.Fatalf("ValidateJWT() error = %v, want %v", err, jwt.ErrTokenExpired)
	}
	if got != uuid.Nil {
		t.Fatalf("ValidateJWT() = %v, want uuid.Nil", got)
	}
}

func TestValidateJWTWrongSecret(t *testing.T) {
	token, err := MakeJWT(uuid.New(), "secret", time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT() error = %v", err)
	}

	got, err := ValidateJWT(token, "wrong-secret")
	if !errors.Is(err, jwt.ErrTokenSignatureInvalid) {
		t.Fatalf("ValidateJWT() error = %v, want %v", err, jwt.ErrTokenSignatureInvalid)
	}
	if got != uuid.Nil {
		t.Fatalf("ValidateJWT() = %v, want uuid.Nil", got)
	}
}

func TestValidateJWTMalformed(t *testing.T) {
	if _, err := ValidateJWT("not.a.token", "secret"); err == nil {
		t.Fatal("ValidateJWT() error = nil, want error for malformed token")
	}
}

func TestValidateJWTWrongIssuer(t *testing.T) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    "someone-else",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		Subject:   uuid.New().String(),
	})
	tokenString, err := token.SignedString([]byte("secret"))
	if err != nil {
		t.Fatalf("SignedString() error = %v", err)
	}

	if _, err := ValidateJWT(tokenString, "secret"); !errors.Is(err, jwt.ErrTokenInvalidIssuer) {
		t.Fatalf("ValidateJWT() error = %v, want %v", err, jwt.ErrTokenInvalidIssuer)
	}
}

func TestValidateJWTWrongAlgorithm(t *testing.T) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS512, jwt.RegisteredClaims{
		Issuer:    tokenIssuer,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		Subject:   uuid.New().String(),
	})
	tokenString, err := token.SignedString([]byte("secret"))
	if err != nil {
		t.Fatalf("SignedString() error = %v", err)
	}

	if _, err := ValidateJWT(tokenString, "secret"); !errors.Is(err, jwt.ErrTokenSignatureInvalid) {
		t.Fatalf("ValidateJWT() error = %v, want %v", err, jwt.ErrTokenSignatureInvalid)
	}
}

func TestValidateJWTNoneAlgorithm(t *testing.T) {
	token := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{
		Issuer:    tokenIssuer,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		Subject:   uuid.New().String(),
	})
	tokenString, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("SignedString() error = %v", err)
	}

	if _, err := ValidateJWT(tokenString, "secret"); err == nil {
		t.Fatal("ValidateJWT() error = nil, want error for alg=none")
	}
}

func TestValidateJWTNonUUIDSubject(t *testing.T) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    tokenIssuer,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		Subject:   "not-a-uuid",
	})
	tokenString, err := token.SignedString([]byte("secret"))
	if err != nil {
		t.Fatalf("SignedString() error = %v", err)
	}

	got, err := ValidateJWT(tokenString, "secret")
	if err == nil {
		t.Fatal("ValidateJWT() error = nil, want error for non-UUID subject")
	}
	if got != uuid.Nil {
		t.Fatalf("ValidateJWT() = %v, want uuid.Nil", got)
	}
}

func TestGetBearerToken(t *testing.T) {
	const mockToken = "header123.payload456.signature789"

	tests := []struct {
		name    string
		headers http.Header
		want    string
		wantErr bool
	}{
		{
			name:    "valid bearer token",
			headers: http.Header{"Authorization": []string{"Bearer " + mockToken}},
			want:    mockToken,
		},
		{
			name:    "no authorization header",
			headers: http.Header{},
			wantErr: true,
		},
		{
			name:    "wrong scheme",
			headers: http.Header{"Authorization": []string{"Basic dXNlcjpwYXNz"}},
			wantErr: true,
		},
		{
			name:    "bearer with no token",
			headers: http.Header{"Authorization": []string{"Bearer "}},
			wantErr: true,
		},
		{
			name:    "bearer with no space or token",
			headers: http.Header{"Authorization": []string{"Bearer"}},
			wantErr: true,
		},
		{
			name:    "empty header value",
			headers: http.Header{"Authorization": []string{""}},
			wantErr: true,
		},
		{
			name:    "extra spaces after scheme",
			headers: http.Header{"Authorization": []string{"Bearer    " + mockToken}},
			want:    mockToken,
		},
		{
			name:    "trailing whitespace",
			headers: http.Header{"Authorization": []string{"Bearer " + mockToken + "  "}},
			want:    mockToken,
		},
		{
			name:    "other scheme",
			headers: http.Header{"Authorization": []string{"Token " + mockToken}},
			wantErr: true,
		},
		{
			name:    "lowercase bearer",
			headers: http.Header{"Authorization": []string{"bearer " + mockToken}},
			wantErr: true,
		},
		{
			name:    "bare token with no scheme",
			headers: http.Header{"Authorization": []string{mockToken}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetBearerToken(tt.headers)
			if (err != nil) != tt.wantErr {
				t.Fatalf("GetBearerToken() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("GetBearerToken() = %q, want %q", got, tt.want)
			}
		})
	}
}
