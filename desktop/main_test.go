package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestGame(t *testing.T) {
	base, e := original()
	if e != nil {
		t.Fatal(e)
	}
	src, e := os.ReadFile("../index.html")
	if e != nil || !bytes.Equal(src, base) {
		t.Fatal("embedded game mismatch")
	}
	if valid(base[:len(base)/2]) {
		t.Fatal("accepted truncated page")
	}
	dir := t.TempDir()
	newer := bytes.Replace(base, []byte("</body>"), []byte("<!--update--></body>"), 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.Header().Set("ETag", "\"rev\"")
			w.Write(newer)
		case "/same":
			if r.Header.Get("If-None-Match") != "\"rev\"" {
				t.Error("missing etag")
			}
			w.WriteHeader(304)
		case "/bad":
			w.Write([]byte("broken"))
		case "/redirect":
			http.Redirect(w, r, "/bad", 302)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	check := func(p string, expected []byte) {
		b, msg := refresh(dir, srv.URL+p, base)
		t.Log(p, msg)
		if !bytes.Equal(b, expected) {
			t.Fatal(p)
		}
	}
	check("/missing", base)
	check("/ok", newer)
	check("/same", newer)
	check("/bad", newer)
	check("/redirect", newer)
	srv.Close()
	check("/offline", newer)
	os.WriteFile(filepath.Join(dir, "current.html"), []byte("broken"), 0600)
	check("/corrupt", base)
	h := page(base)
	for _, host := range []string{address, "other.example"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "http://"+host+"/", nil)
		h.ServeHTTP(rec, req)
		if host == address {
			b, _ := io.ReadAll(rec.Result().Body)
			if !bytes.Equal(base, b) {
				t.Fatal("wrong page")
			}
		} else if rec.Code != 404 {
			t.Fatal("invalid host")
		}
	}
}
