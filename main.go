package main

import (
	"crypto/rand"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed assets/*
var files embed.FS

type progress struct {
	Percent int
	Message string
}
type server struct {
	host, token string
	busy        sync.Mutex
	last        atomic.Int64
	state       atomic.Value
}

func (a *server) report(p int, m string) { a.state.Store(progress{p, m}) }
func (a *server) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	if r.Host != a.host || r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+a.host {
		http.Error(w, "Forbidden", 403)
		return
	}
	if r.Method == "GET" {
		if r.URL.Path == "/" {
			r.URL.Path = "/assets/"
		}
		http.FileServer(http.FS(files)).ServeHTTP(w, r)
		return
	}
	if r.Method != "POST" || r.Header.Get("X-Session") != a.token {
		http.Error(w, "Forbidden", 403)
		return
	}
	a.last.Store(time.Now().Unix())
	w.Header().Set("Content-Type", "application/json")
	out := json.NewEncoder(w)
	if r.URL.Path == "/progress" {
		out.Encode(a.state.Load())
		return
	}
	if !a.busy.TryLock() {
		http.Error(w, "Busy", 409)
		return
	}
	defer a.busy.Unlock()
	defer func() {
		if e := recover(); e != nil {
			out.Encode(map[string]string{"error": fmt.Sprint(e)})
		}
	}()
	list := devices()
	if r.URL.Path == "/devices" {
		out.Encode(list)
		return
	}
	addr := r.Header.Get("X-Pair")
	require(slices.Contains(list, addr), "Pair your Liberty 4 NC in Bluetooth settings, then refresh.")
	switch r.URL.Path {
	case "/read", "/apply":
		s := dial(addr, 15)
		defer s.close()
		if r.URL.Path == "/read" {
			out.Encode(status(s))
			return
		}
		require(r.Header.Get("X-Confirm") == "1.0.0", "Confirm 1.0.0 first")
		out.Encode(apply(s, r.Header.Get("X-Before"), r.Header.Get("X-Next")))
	case "/sound":
		var change soundChange
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 512))
		check(err)
		check(json.Unmarshal(raw, &change))
		s := dial(addr, 15)
		defer s.close()
		out.Encode(setSound(s, change))
	case "/flash":
		require(r.Header.Get("X-Confirm") == "INSTALL-1.0.0", "Confirmation required")
		a.report(0, "Checking package and battery")
		raw, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 1400000))
		check(e)
		data := image(raw)
		power(addr, 3)
		time.Sleep(2 * time.Second)
		s := dial(addr, 13)
		defer s.close()
		a.report(0, "Checking A3947 build and update service")
		transfer(s, raw, data, time.Sleep, func() { power(addr, 2) }, a.report)
		out.Encode(a.state.Load())
	default:
		http.NotFound(w, r)
	}
}
func main() {
	if len(os.Args) == 2 && os.Args[1] == "--check" {
		list := devices()
		require(len(list) == 1, "Expected one paired Liberty 4 NC")
		s := dial(list[0], 15)
		defer s.close()
		fmt.Println(status(s))
		return
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	check(e)
	var secret [32]byte
	_, e = rand.Read(secret[:])
	check(e)
	a := &server{host: l.Addr().String(), token: fmt.Sprintf("%x", secret)}
	a.last.Store(time.Now().Unix())
	a.report(0, "Ready")
	url := "http://" + a.host + "/#" + a.token
	fmt.Println(url)
	if len(os.Args) < 2 || os.Args[1] != "--headless" {
		browse(url)
	}
	go func() {
		for range time.Tick(10 * time.Second) {
			if time.Now().Unix()-a.last.Load() > 240 && a.busy.TryLock() {
				l.Close()
				return
			}
		}
	}()
	srv := http.Server{Handler: http.HandlerFunc(a.serve), ReadTimeout: 20 * time.Second, IdleTimeout: 30 * time.Second}
	srv.Serve(l)
}
