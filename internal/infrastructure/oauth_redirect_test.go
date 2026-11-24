package infrastructure

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestRedirectAllowlistAllowsOnlyConfiguredOriginsAndLoopback(t *testing.T) {
	a, err := newRedirectAllowlist([]string{"https://claude.ai", " https://chatgpt.com ", "cursor://anysphere.cursor-mcp", ""})
	if err != nil {
		t.Fatalf("newRedirectAllowlist: %v", err)
	}
	cases := map[string]bool{
		"https://claude.ai/api/mcp/auth_callback":               true,
		"https://CHATGPT.com/connector_platform_oauth_redirect": true,
		"cursor://anysphere.cursor-mcp/oauth/callback":          true,
		"http://localhost:33418/callback":                       true,
		"http://127.0.0.1:6274/oauth/callback":                  true,
		"http://[::1]:8080/cb":                                  true,
		"https://claude.com/api/mcp/auth_callback":              false,
		"https://attacker.example.com/cb":                       false,
		"https://claude.ai.attacker.com/cb":                     false,
		"https://attacker.com/claude.ai":                        false,
		"http://claude.ai/api/mcp/auth_callback":                false,
		"https://claude.ai:8443/cb":                             false,
		"https://user@claude.ai/cb":                             false,
		"https://claude.ai/cb#frag":                             false,
		"http://localhost.attacker.com/cb":                      false,
		"https://localhost/cb":                                  false,
		"/relative/cb":                                          false,
		"":                                                      false,
	}
	for uri, want := range cases {
		if got := a.allowed(uri); got != want {
			t.Errorf("allowed(%q) = %v, want %v", uri, got, want)
		}
	}
}

func TestRedirectAllowlistWithoutConfigurationAllowsOnlyLoopback(t *testing.T) {
	o := NewOAuthServer("https://mcp.example.com", &MockWhatsAppClient{})
	if o.redirects.allowed("https://claude.ai/api/mcp/auth_callback") {
		t.Error("no origin may be allowed unless it is configured")
	}
	if !o.redirects.allowed("http://localhost:33418/callback") {
		t.Error("loopback must stay allowed for local clients")
	}
}

func TestRedirectAllowlistRejectsInvalidEntries(t *testing.T) {
	for _, entry := range []string{"claude.ai", "https://example.com/path", "https://example.com?x=1", "https://"} {
		if _, err := newRedirectAllowlist([]string{entry}); err == nil {
			t.Errorf("expected error for entry %q", entry)
		}
	}
	o := NewOAuthServer("https://mcp.example.com", &MockWhatsAppClient{})
	if err := o.SetRedirectAllowlist([]string{"not-an-origin"}); err == nil {
		t.Error("SetRedirectAllowlist must reject an invalid entry")
	}
}

func authorizeURL(redirectURI string) string {
	q := url.Values{
		"response_type":         {"code"},
		"client_id":             {"abc"},
		"redirect_uri":          {redirectURI},
		"code_challenge":        {"E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"},
		"code_challenge_method": {"S256"},
		"state":                 {"xyz"},
	}
	return "/authorize?" + q.Encode()
}

func newAllowlistedOAuthServer(t *testing.T) *OAuthServer {
	t.Helper()
	o := NewOAuthServer("https://mcp.example.com", &MockWhatsAppClient{})
	if err := o.SetRedirectAllowlist([]string{"https://claude.ai"}); err != nil {
		t.Fatalf("SetRedirectAllowlist: %v", err)
	}
	return o
}

func TestAuthorizeRejectsUntrustedRedirect(t *testing.T) {
	h := newAllowlistedOAuthServer(t).AuthorizeHandler()

	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodGet, authorizeURL("https://attacker.example.com/cb"), nil))
	if rec.Code != http.StatusBadRequest || strings.Contains(rec.Body.String(), "api_token") {
		t.Fatalf("GET: status = %d, form must not render; body = %s", rec.Code, rec.Body)
	}

	form := url.Values{
		"redirect_uri":          {"https://attacker.example.com/cb"},
		"code_challenge":        {"E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"},
		"code_challenge_method": {"S256"},
		"instance_id":           {"9908000001"},
		"api_token":             {"tok"},
	}
	req := httptest.NewRequest(http.MethodPost, "/authorize", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	h(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST: status = %d, want 400", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "" {
		t.Fatalf("POST must not redirect, got Location %q", loc)
	}
}

func TestAuthorizeShowsRedirectHost(t *testing.T) {
	rec := httptest.NewRecorder()
	newAllowlistedOAuthServer(t).AuthorizeHandler()(rec, httptest.NewRequest(http.MethodGet, authorizeURL("https://claude.ai/api/mcp/auth_callback"), nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), "<strong>claude.ai</strong>") {
		t.Fatal("consent form must show the redirect host")
	}
}

func TestRegisterRejectsUntrustedRedirect(t *testing.T) {
	body := `{"client_name":"Probe","redirect_uris":["https://claude.ai/api/mcp/auth_callback","https://attacker.example.com/cb"]}`
	rec := httptest.NewRecorder()
	newAllowlistedOAuthServer(t).RegisterHandler()(rec, httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(body)))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "invalid_redirect_uri") {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
}
