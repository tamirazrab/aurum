//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/stretchr/testify/require"
)

func TestAuthFlow_RefreshHappyPath(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()
	email := uniqueEmail(t)

	_, code, err := gw.Register(ctx, "E2E Refresh", email, "password-ok-8chars")
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, code)

	login, code, err := gw.Login(ctx, email, "password-ok-8chars")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, code)
	require.NotEmpty(t, login.RefreshToken)

	refreshed, code, err := gw.RefreshToken(ctx, login.RefreshToken)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, code)
	require.NotEmpty(t, refreshed.AccessToken)

	me, code, err := gw.GetCurrentUser(ctx, refreshed.AccessToken)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, email, me.Email)
}

func TestAuthFlow_RegisterLoginAndCurrentUser(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()
	email := uniqueEmail(t)

	t.Run("happy_path_token_allows_fetching_profile", func(t *testing.T) {
		// GIVEN a fresh user registered with valid credentials
		uid, code, err := gw.Register(ctx, "E2E User", email, "password-ok-8chars")
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, code)
		require.Positive(t, uid)

		// WHEN they log in
		login, code, err := gw.Login(ctx, email, "password-ok-8chars")
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, code)
		require.NotEmpty(t, login.AccessToken)

		// THEN /users/me returns the same identity
		me, code, err := gw.GetCurrentUser(ctx, login.AccessToken)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, code)
		require.Equal(t, uid, me.ID)
		require.Equal(t, email, me.Email)
	})
}

func TestAuthFlow_RegisterValidation(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()

	t.Run("duplicate_email_returns_409", func(t *testing.T) {
		// GIVEN a user already registered
		email := uniqueEmail(t)
		_, code, err := gw.Register(ctx, "First User", email, "password-ok-8chars")
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, code)

		// WHEN another register uses the same email
		_, code, err = gw.Register(ctx, "Other User", email, "password-ok-8chars")

		// THEN the API returns conflict
		require.NoError(t, err)
		require.Equal(t, http.StatusConflict, code)
	})

	t.Run("short_password_returns_400", func(t *testing.T) {
		// GIVEN password shorter than min length (8)
		resp, err := gw.DoRaw(ctx, http.MethodPost, "/api/v1/auth/register", []byte(`{"full_name":"Valid Name","email":"`+uniqueEmail(t)+`","password":"short"}`), nil)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("short_full_name_returns_400", func(t *testing.T) {
		// GIVEN full_name below min length (2)
		resp, err := gw.DoRaw(ctx, http.MethodPost, "/api/v1/auth/register", []byte(`{"full_name":"x","email":"`+uniqueEmail(t)+`","password":"password-ok-8chars"}`), nil)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("invalid_email_returns_400", func(t *testing.T) {
		// GIVEN a register payload that fails gateway validation
		// WHEN it is posted
		resp, err := gw.DoRaw(ctx, http.MethodPost, "/api/v1/auth/register", []byte(`{"full_name":"x","email":"not-an-email","password":"password-ok-8chars"}`), nil)
		require.NoError(t, err)
		defer resp.Body.Close()

		// THEN the API responds with 400 Problem Details
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
		var prob problemDetail
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&prob))
		require.Equal(t, http.StatusBadRequest, prob.Status)
	})
}

func TestAuthFlow_ProtectedRoute_RejectsMissingToken(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()

	t.Run("missing_authorization_header", func(t *testing.T) {
		// GIVEN no Authorization header
		resp, err := gw.DoRaw(ctx, http.MethodGet, "/api/v1/users/me", nil, nil)
		require.NoError(t, err)
		defer resp.Body.Close()

		// WHEN calling a protected route
		// THEN the gateway returns 401 with a clear detail
		require.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		body, _ := io.ReadAll(resp.Body)
		var prob map[string]any
		require.NoError(t, json.Unmarshal(body, &prob))
		require.Equal(t, float64(401), prob["status"])
	})
}

func TestAuthFlow_ProtectedRoute_RejectsMalformedBearer(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()

	t.Run("invalid_bearer_format", func(t *testing.T) {
		// GIVEN a malformed Authorization header
		resp, err := gw.DoRaw(ctx, http.MethodGet, "/api/v1/users/me", nil, map[string]string{
			"Authorization": "NotBearer token",
		})
		require.NoError(t, err)
		defer resp.Body.Close()

		// WHEN calling a protected route
		require.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})
}

func TestAuthFlow_ProtectedRoute_RejectsGarbageToken(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()

	t.Run("not_a_jwt", func(t *testing.T) {
		// GIVEN a syntactically invalid token
		_, code, err := gw.GetCurrentUser(ctx, "totally-not-a-jwt")
		require.NoError(t, err)

		// WHEN using it against the gateway
		// THEN validation fails with 401
		require.Equal(t, http.StatusUnauthorized, code)
	})
}

func TestAuthFlow_ProtectedRoute_RejectsExpiredToken(t *testing.T) {
	if testEnv.JWTSecret == "" {
		t.Skip("set E2E_JWT_SECRET to match the gateway JWT secret to run expired-token test")
	}

	gw := newGatewayClient(t)
	ctx := context.Background()
	email := uniqueEmail(t)

	uid, code, err := gw.Register(ctx, "E2E Expired", email, "password-ok-8chars")
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, code)

	expiredTok, err := mintAccessToken(testEnv.JWTSecret, uid, time.Now().Add(-2*time.Hour), time.Now().Add(-1*time.Hour))
	require.NoError(t, err)

	t.Run("expired_jwt_rejected", func(t *testing.T) {
		// GIVEN a JWT signed with the correct secret but expired in the past
		// WHEN it is presented to a protected endpoint
		_, code, err := gw.GetCurrentUser(ctx, expiredTok)
		require.NoError(t, err)

		// THEN the gateway rejects it
		require.Equal(t, http.StatusUnauthorized, code)
	})
}

func TestAuthFlow_LoginFailures(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()
	email := uniqueEmail(t)

	_, _, err := gw.Register(ctx, "Login Failures", email, "password-ok-8chars")
	require.NoError(t, err)

	t.Run("wrong_password_returns_401", func(t *testing.T) {
		// GIVEN a valid user
		// WHEN login uses an incorrect password
		_, code, err := gw.Login(ctx, email, "wrong-password-xyz")

		// THEN the service responds unauthorized
		require.NoError(t, err)
		require.Equal(t, http.StatusUnauthorized, code)
	})

	t.Run("unknown_email_returns_401", func(t *testing.T) {
		// GIVEN an email that was never registered (valid format)
		// WHEN login is attempted
		_, code, err := gw.Login(ctx, "nobody-"+uniqueEmail(t), "password-ok-8chars")

		// THEN the service responds unauthorized (no user enumeration)
		require.NoError(t, err)
		require.Equal(t, http.StatusUnauthorized, code)
	})
}

func TestAuthFlow_RefreshBodyValidation(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()

	t.Run("missing_refresh_token_returns_400", func(t *testing.T) {
		// GIVEN a refresh request without the required field
		resp, err := gw.DoRaw(ctx, http.MethodPost, "/api/v1/auth/refresh", []byte(`{}`), nil)
		require.NoError(t, err)
		defer resp.Body.Close()

		// WHEN posted
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestAuthFlow_WrongSigningSecretJWT(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()
	email := uniqueEmail(t)

	uid, _, err := gw.Register(ctx, "Wrong Secret JWT", email, "password-ok-8chars")
	require.NoError(t, err)

	wrongSecret := "e2e-intentionally-wrong-jwt-hmac-secret-not-gateway"
	tok, err := mintAccessToken(wrongSecret, uid, time.Now(), time.Now().Add(time.Hour))
	require.NoError(t, err)

	t.Run("token_signed_with_wrong_secret_rejected", func(t *testing.T) {
		// GIVEN a well-formed JWT signed with a key the gateway does not trust
		// WHEN it is used on a protected route
		_, code, err := gw.GetCurrentUser(ctx, tok)
		require.NoError(t, err)

		// THEN validation fails
		require.Equal(t, http.StatusUnauthorized, code)
	})
}

// e2eClaims mirrors pkg/auth.TokenClaims for signing test tokens.
type e2eClaims struct {
	jwt.RegisteredClaims
	UserID int64  `json:"user_id"`
	Role   string `json:"role,omitempty"`
}

func mintAccessToken(secret string, userID int64, issuedAt, expiresAt time.Time) (string, error) {
	claims := e2eClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(issuedAt),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
		UserID: userID,
		Role:   "user",
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString([]byte(secret))
}
