package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Silo-Server/silo-server/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSystemCapabilitiesRequiresAuthentication(t *testing.T) {
	cfg, err := config.LoadFromDB(map[string]string{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(context.Background(), "postgres://nobody:nobody@127.0.0.1:1/none?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	router := NewRouter(Dependencies{DB: pool, Config: cfg})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/system/capabilities", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous discovery status = %d, want 401; body=%s", rec.Code, rec.Body.String())
	}
}
