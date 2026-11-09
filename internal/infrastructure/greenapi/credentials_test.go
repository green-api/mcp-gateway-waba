package greenapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/green-api/mcp-gateway-waba/internal/domain"
	"github.com/green-api/mcp-gateway-waba/internal/infrastructure"
	"github.com/green-api/mcp-gateway-waba/internal/infrastructure/greenapi"
	"github.com/green-api/mcp-gateway-waba/internal/infrastructure/monitoring"
)

func TestClient_SignedInSessionUsesItsOwnCredentials(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"stateInstance":"authorized"}`))
	}))
	defer srv.Close()

	mgr := infrastructure.NewCredentialManager()
	mgr.AddInstance(&domain.InstanceCredentials{InstanceID: testInstanceID, APIToken: "store-token", APIURL: srv.URL})
	client := greenapi.NewClient(mgr, monitoring.NoopMetricsProvider{}, nil)

	ctx := infrastructure.WithCredentials(context.Background(), &domain.InstanceCredentials{
		InstanceID: testInstanceID,
		APIToken:   "session-token",
		APIURL:     srv.URL,
	})
	if _, err := client.GetStateInstance(ctx, testInstanceID); err != nil {
		t.Fatalf("GetStateInstance: %v", err)
	}
	if !strings.HasSuffix(gotPath, "/session-token") {
		t.Errorf("path = %s, want the session's token, not the shared store's", gotPath)
	}
}

func TestClient_SignedInSessionCannotReachAnotherInstance(t *testing.T) {
	var hits int
	client, cleanup := newClientWithHandler(t, func(w http.ResponseWriter, _ *http.Request) {
		hits++
		_, _ = w.Write([]byte(`{"stateInstance":"authorized"}`))
	})
	defer cleanup()

	ctx := infrastructure.WithCredentials(context.Background(), &domain.InstanceCredentials{
		InstanceID: 1101000002,
		APIToken:   "other-token",
		APIURL:     "https://api.green-api.com",
	})
	_, err := client.GetStateInstance(ctx, testInstanceID)
	if err == nil {
		t.Fatal("expected an error when a signed-in session asks for another instance")
	}
	if hits != 0 {
		t.Errorf("the API was called %d times; the shared store must not be used for a signed-in session", hits)
	}
}

func TestClient_NetworkErrorDoesNotLeakToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	deadURL := srv.URL
	srv.Close()

	mgr := infrastructure.NewCredentialManager()
	mgr.AddInstance(&domain.InstanceCredentials{InstanceID: testInstanceID, APIToken: "secret-token-123", APIURL: deadURL})
	client := greenapi.NewClient(mgr, monitoring.NoopMetricsProvider{}, nil)

	checks := map[string]error{}
	_, checks["getStateInstance"] = client.GetStateInstance(context.Background(), testInstanceID)
	checks["deleteNotification"] = client.DeleteNotification(context.Background(), testInstanceID, 42)
	_, checks["sendFileByUpload"] = client.SendFileByUpload(context.Background(), testInstanceID, "11001234567@c.us", "", "a.txt", []byte("x"))
	for name, err := range checks {
		if err == nil {
			t.Errorf("%s: expected a network error", name)
			continue
		}
		if strings.Contains(err.Error(), "secret-token-123") {
			t.Errorf("%s: error leaks the token: %v", name, err)
		}
	}
}
