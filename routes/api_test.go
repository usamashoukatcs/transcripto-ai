package routes_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/golang-jwt/jwt/v5"
	"github.com/usama1031/transcripto-ai/config"
	"github.com/usama1031/transcripto-ai/helpers"
	"github.com/usama1031/transcripto-ai/models"
	"github.com/usama1031/transcripto-ai/routes"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const testSecret = "test-secret-key-that-is-at-least-32-chars"

func setup(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	gin.DefaultWriter = io.Discard
	t.Setenv("SECRET_KEY", testSecret)
	t.Setenv("ASSEMBLY_AI_API_KEY", "")
	t.Setenv("UPLOAD_DIR", t.TempDir())

	db, err := gorm.Open(sqlite.Open("file::memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	if err := db.AutoMigrate(&models.User{}, &models.Transcriptions{}); err != nil {
		t.Fatal(err)
	}
	config.SetDB(db)

	return routes.NewRouter()
}

func createUser(t *testing.T, email, userID string) models.User {
	t.Helper()
	first, last, userType := "Test", "User", "USER"
	u := models.User{Email: &email, First_name: &first, Last_name: &last, User_id: userID, User_type: &userType}
	if err := config.GetDB().Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	return u
}

func tokenFor(t *testing.T, u models.User) string {
	t.Helper()
	token, _, err := helpers.GenerateToken(*u.Email, *u.First_name, *u.Last_name, *u.User_type, u.User_id)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func signToken(t *testing.T, key string, claims jwt.Claims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(key))
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func send(router *gin.Engine, method, path, token string, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.AddCookie(&http.Cookie{Name: "token", Value: token})
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestRequestsWithoutAValidTokenAreRejected(t *testing.T) {
	router := setup(t)
	victim := createUser(t, "alice@example.com", "alice-id")

	claimsFor := func(expires time.Time) *helpers.SignedDetails {
		return &helpers.SignedDetails{
			Email: *victim.Email, Uid: victim.User_id, User_type: "ADMIN",
			RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(expires)},
		}
	}

	noneToken, _ := jwt.NewWithClaims(jwt.SigningMethodNone, claimsFor(time.Now().Add(time.Hour))).
		SignedString(jwt.UnsafeAllowNoneSignatureType)

	valid := tokenFor(t, victim)
	parts := strings.Split(valid, ".")
	payload, _ := base64.RawURLEncoding.DecodeString(parts[1])
	payload = bytes.Replace(payload, []byte(`"User_type":"USER"`), []byte(`"User_type":"ADMIN"`), 1)
	tamperedPayload := base64.RawURLEncoding.EncodeToString(payload)

	cases := map[string]string{
		"no token":                     "",
		"garbage token":                "not-a-jwt",
		"signed with the wrong key":    signToken(t, "attacker-guessed-key-attacker-guessed", claimsFor(time.Now().Add(time.Hour))),
		"signed with an empty key":     signToken(t, "", claimsFor(time.Now().Add(time.Hour))),
		"alg none (no signature)":      noneToken,
		"expired":                      signToken(t, testSecret, claimsFor(time.Now().Add(-time.Minute))),
		"no expiry claim":              signToken(t, testSecret, &helpers.SignedDetails{Email: *victim.Email}),
		"payload edited after signing": parts[0] + "." + tamperedPayload + "." + parts[2],
	}

	for name, token := range cases {
		t.Run(name, func(t *testing.T) {
			rec := send(router, http.MethodGet, "/transcripts", token, nil)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected 401, got %d: %s", rec.Code, rec.Body)
			}
		})
	}

	t.Run("a correctly signed token is accepted", func(t *testing.T) {
		rec := send(router, http.MethodGet, "/transcripts", valid, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body)
		}
	})
}

func TestUserCannotReachAnotherUsersTranscript(t *testing.T) {
	router := setup(t)
	alice := createUser(t, "alice@example.com", "alice-id")
	bob := createUser(t, "bob@example.com", "bob-id")

	alicesTranscript := models.Transcriptions{TranscriptID: "alice-transcript", Text: "private", UserID: alice.ID}
	config.GetDB().Create(&alicesTranscript)

	bobToken := tokenFor(t, bob)

	t.Run("bob cannot read it", func(t *testing.T) {
		rec := send(router, http.MethodGet, "/transcript/alice-transcript", bobToken, nil)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", rec.Code)
		}
	})

	t.Run("bob cannot delete it", func(t *testing.T) {
		rec := send(router, http.MethodDelete, "/transcript/alice-transcript", bobToken, nil)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", rec.Code)
		}
		var count int64
		config.GetDB().Model(&models.Transcriptions{}).Where("transcript_id = ?", "alice-transcript").Count(&count)
		if count != 1 {
			t.Fatal("alice's transcript was deleted by bob")
		}
	})

	t.Run("bob's list does not include it", func(t *testing.T) {
		rec := send(router, http.MethodGet, "/transcripts", bobToken, nil)
		if strings.Contains(rec.Body.String(), "alice-transcript") {
			t.Fatalf("bob's list leaked alice's transcript: %s", rec.Body)
		}
	})

	t.Run("alice passes the ownership check and only fails at AssemblyAI (no key in tests)", func(t *testing.T) {
		rec := send(router, http.MethodGet, "/transcript/alice-transcript", tokenFor(t, alice), nil)
		if rec.Code != http.StatusBadGateway {
			t.Fatalf("expected 502, got %d", rec.Code)
		}
	})
}

func TestSignupIgnoresPrivilegedFields(t *testing.T) {
	router := setup(t)
	alice := createUser(t, "alice@example.com", "alice-id")
	config.GetDB().Create(&models.Transcriptions{TranscriptID: "alice-transcript", UserID: alice.ID})

	rec := send(router, http.MethodPost, "/users/signup", "", map[string]any{
		"first_name":  "Mallory",
		"last_name":   "Attacker",
		"email":       "mallory@example.com",
		"password":    "password123",
		"user_type":   "ADMIN",
		"user_id":     "alice-id",
		"ID":          500,
		"transcripts": []map[string]any{{"TranscriptID": "alice-transcript"}},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("signup failed: %d %s", rec.Code, rec.Body)
	}

	var mallory models.User
	config.GetDB().Preload("Transcripts").Where("email = ?", "mallory@example.com").First(&mallory)

	if *mallory.User_type != "USER" {
		t.Errorf("user_type = %q, want USER", *mallory.User_type)
	}
	if mallory.User_id == "alice-id" {
		t.Error("client chose its own user_id")
	}
	if mallory.ID == 500 {
		t.Error("client chose its own database ID")
	}
	if len(mallory.Transcripts) != 0 {
		t.Errorf("client attached %d transcripts to its new account", len(mallory.Transcripts))
	}
}

func TestAudioPathMustStayInsideUploadDir(t *testing.T) {
	router := setup(t)
	token := tokenFor(t, createUser(t, "alice@example.com", "alice-id"))

	for _, path := range []string{
		"../../etc/passwd",
		"../secret.mp3",
		"talks/../../outside.mp3",
		"/etc/passwd",
		".",
	} {
		t.Run(path, func(t *testing.T) {
			rec := send(router, http.MethodPost, "/transcript", token, map[string]any{"audio_url": path})
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", rec.Code)
			}
		})
	}

	t.Run("a file inside the upload dir passes and only fails at AssemblyAI (no key in tests)", func(t *testing.T) {
		rec := send(router, http.MethodPost, "/transcript", token, map[string]any{"audio_url": "talks/meeting.mp3"})
		if rec.Code != http.StatusBadGateway {
			t.Fatalf("expected 502, got %d", rec.Code)
		}
	})
}
