package api

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// Secrets in an address never reach the debug recording.
func TestSafeAddress(t *testing.T) {
	for in, want := range map[string]string{
		"/api/books?q=dune":                     "/api/books?q=dune",
		"/opds/abc123secret/book/5/x.epub":      "/opds/(token)/book/5/x.epub",
		"/opds/book/5/x.epub":                   "/opds/book/5/x.epub",
		"/opds/search?q=dune":                   "/opds/search?q=dune",
		"/opds/abc123secret":                    "/opds/(token)",
		"/mcp/ncak_secret":                      "/mcp/(token)",
		"/bugs/abc123secret/resolve?ids=1":      "/bugs/(token)/resolve?ids=1",
		"/feed/wishes/abc123secret?type=ebook":  "/feed/wishes/(token)?type=ebook",
		"/feed/wishes/":                         "/feed/wishes/",
		"/api/x?token=abc&q=1":                  "/api/x?q=1&token=%28hidden%29",
		"/api/y?sync_code=blue-duck&password=p": "/api/y?password=%28hidden%29&sync_code=%28hidden%29",
	} {
		u, _ := url.Parse(in)
		if got := safeAddress(u); got != want {
			t.Errorf("%s -> %s, want %s", in, got, want)
		}
	}
}

// Nor the request log; the router still gets the real address, and the recorder outside still learns who is signed in.
func TestHideSecrets(t *testing.T) {
	r := httptest.NewRequest("POST", "/mcp/ncak_secret", nil)
	hideSecrets(http.HandlerFunc(func(_ http.ResponseWriter, in *http.Request) {
		if in.RequestURI != "/mcp/(token)" || in.URL.Path != "/mcp/ncak_secret" {
			t.Errorf("logged as %s, routed as %s", in.RequestURI, in.URL.Path)
		}
		in.Header.Set("x-auth-user", "mom")
	})).ServeHTTP(httptest.NewRecorder(), r)
	if r.Header.Get("x-auth-user") != "mom" || r.RequestURI != "/mcp/ncak_secret" {
		t.Errorf("the request outside: %q %s", r.Header.Get("x-auth-user"), r.RequestURI)
	}
}
