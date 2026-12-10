package transferbridge

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// fakeQbit mimics the parts of the qBittorrent API this package uses.
func fakeQbit(t *testing.T, added map[string]string) *httptest.Server {
	authed := func(r *http.Request) bool {
		c, err := r.Cookie("SID")
		return err == nil && c.Value == "sess123"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v2/auth/login", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("username") != "admin" || r.FormValue("password") != "pw" {
			w.Write([]byte("Fails."))
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "SID", Value: "sess123", Path: "/"})
		w.Write([]byte("Ok."))
	})
	mux.HandleFunc("POST /api/v2/torrents/add", func(w http.ResponseWriter, r *http.Request) {
		if !authed(r) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("not multipart: %v", err)
		}
		for k, v := range r.MultipartForm.Value {
			added[k] = v[0]
		}
		w.Write([]byte("Ok."))
	})
	mux.HandleFunc("GET /api/v2/torrents/info", func(w http.ResponseWriter, r *http.Request) {
		if !authed(r) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		if r.URL.Query().Get("category") != "iso" {
			w.Write([]byte(`[]`))
			return
		}
		w.Write([]byte(`[{"hash":"abc","name":"debian.iso","progress":0.5,"state":"downloading",
			"content_path":"/dl/debian.iso","size":123}]`))
	})
	return httptest.NewServer(mux)
}

func TestClientFlow(t *testing.T) {
	added := map[string]string{}
	srv := fakeQbit(t, added)
	defer srv.Close()
	c := NewClient(srv.URL, "admin", "pw")
	ctx := t.Context()

	if err := c.Login(ctx); err != nil {
		t.Fatal(err)
	}
	if err := c.SubmitURI(ctx, "magnet:?xt=urn:btih:abc", "iso", "/dl"); err != nil {
		t.Fatal(err)
	}
	if added["urls"] != "magnet:?xt=urn:btih:abc" || added["category"] != "iso" || added["savepath"] != "/dl" {
		t.Errorf("submitted fields = %v", added)
	}

	got, err := c.GetStatus(ctx, "iso")
	if err != nil {
		t.Fatal(err)
	}
	want := TransferStatus{Hash: "abc", Name: "debian.iso", Progress: 0.5,
		State: "downloading", ContentPath: "/dl/debian.iso"}
	if len(got) != 1 || got[0] != want {
		t.Errorf("status = %+v, want [%+v]", got, want)
	}
}

func TestSubmitOmitsEmptyFields(t *testing.T) {
	added := map[string]string{}
	srv := fakeQbit(t, added)
	defer srv.Close()
	c := NewClient(srv.URL, "admin", "pw")
	if err := c.Login(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := c.SubmitURI(t.Context(), "http://x/1.torrent", "", ""); err != nil {
		t.Fatal(err)
	}
	if _, ok := added["category"]; ok || len(added) != 1 {
		t.Errorf("submitted fields = %v", added)
	}
}

func TestLoginRejected(t *testing.T) {
	srv := fakeQbit(t, nil)
	defer srv.Close()
	if err := NewClient(srv.URL, "admin", "wrong").Login(t.Context()); err == nil {
		t.Fatal("expected login error")
	}
}

func TestCallsWithoutLoginFail(t *testing.T) {
	srv := fakeQbit(t, map[string]string{})
	defer srv.Close()
	c := NewClient(srv.URL, "admin", "pw")
	if err := c.SubmitURI(t.Context(), "magnet:?x", "", ""); err == nil {
		t.Error("SubmitURI: expected error without session")
	}
	if _, err := c.GetStatus(t.Context(), "iso"); err == nil {
		t.Error("GetStatus: expected error without session")
	}
}
