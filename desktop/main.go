package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed game.gz
var packed []byte

const source = "https://raw.githubusercontent.com/dopaminis/pokemon-battle/main/index.html"
const address = "127.0.0.1:49173"
const maxSize = 96 << 20

var build = "0.4.1"

func valid(b []byte) bool {
	if len(b) < 100000 || len(b) > maxSize || !bytes.HasSuffix(bytes.TrimSpace(b), []byte("</html>")) {
		return false
	}
	for _, key := range []string{"<!DOCTYPE html>", "포켓몬스터 모험의 시작", "window.ART_DATA=", "const Controls=", "const Prologue=", "btn-title-newgame", "function startBattle", "</body>"} {
		if !bytes.Contains(b, []byte(key)) {
			return false
		}
	}
	return !bytes.Contains(b, []byte("src=\"./adventure/"))
}
func sum(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func read(r io.Reader) ([]byte, error) {
	b, e := io.ReadAll(io.LimitReader(r, maxSize+1))
	if e != nil || !valid(b) {
		return nil, fmt.Errorf("올바른 단일 게임 파일이 아닙니다")
	}
	return b, nil
}
func original() ([]byte, error) {
	z, e := gzip.NewReader(bytes.NewReader(packed))
	if e != nil {
		return nil, e
	}
	defer z.Close()
	return read(z)
}
func atomic(path string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), "stage-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), path)
}
func refresh(dir, url string, base []byte) ([]byte, string) {
	path := filepath.Join(dir, "current.html")
	baseHash := sum(base)
	tag := ""
	status := "내장 버전"
	if meta, e := os.ReadFile(path + ".info"); e == nil {
		parts := strings.Split(string(meta), "\n")
		if len(parts) == 3 && parts[0] == sum(base) {
			if b, e := os.ReadFile(path); e == nil && sum(b) == parts[1] && valid(b) {
				base = b
				tag = parts[2]
				status = "저장된 버전"
			}
		}
	}
	client := http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, e := http.NewRequest("GET", url, nil)
	if e != nil {
		return base, status
	}
	req.Header.Set("Cache-Control", "no-cache")
	if tag != "" {
		req.Header.Set("If-None-Match", tag)
	}
	r, e := client.Do(req)
	if e != nil {
		return base, status + " · 연결 불가"
	}
	defer r.Body.Close()
	if r.StatusCode == 304 {
		return base, "최신 버전"
	}
	if r.StatusCode != 200 {
		return base, fmt.Sprintf("%s · HTTP %d", status, r.StatusCode)
	}
	b, e := read(r.Body)
	if e != nil || r.ContentLength >= 0 && r.ContentLength != int64(len(b)) {
		return base, status + " · 업데이트 파일 확인 필요"
	}
	// Keep a cache tied to this build so a new executable never inherits an older offline snapshot.
	if atomic(path, b) != nil || atomic(path+".info", []byte(baseHash+"\n"+sum(b)+"\n"+r.Header.Get("ETag"))) != nil {
		return b, "이번 실행에만 적용"
	}
	if bytes.Equal(base, b) {
		return b, "최신 버전"
	}
	return b, "업데이트 완료"
}
func page(game []byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != address || r.Method != "GET" || r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
		w.Write(game)
	})
}
func run() error {
	dir, e := os.UserCacheDir()
	if e != nil {
		return e
	}
	dir = filepath.Join(dir, "Dopaminis", "Adventure")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	listener, e := net.Listen("tcp4", address)
	if e != nil {
		return fmt.Errorf("게임이 이미 실행 중이거나 49173 포트를 사용 중입니다")
	}
	defer listener.Close()
	data, e := original()
	if e != nil {
		return e
	}
	data, status := refresh(dir, source, data)
	label := fmt.Sprintf("PC %s · %s · %s", build, status, sum(data)[:8])
	os.WriteFile(filepath.Join(dir, "version.txt"), []byte(label), 0600)
	data = bytes.Replace(data, []byte("RPG ENGINE v16.5"), []byte(label), 1)
	srv := http.Server{Handler: page(data), ReadHeaderTimeout: 5 * time.Second}
	go srv.Serve(listener)
	defer srv.Close()
	return launch(dir, "http://"+address+"/")
}
func main() {
	if e := run(); e != nil {
		notice(e.Error())
	}
}
