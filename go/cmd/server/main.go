package main

import (
	"crypto/rand"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"local-pastebin/internal/store"
)

type createReq struct {
	Title     string `json:"title"`
	Content   string `json:"content"`
	Language  string `json:"language"`
	TTL       int64  `json:"ttlSeconds"`
	Passcode  string `json:"passcode"`
}

type createResp struct {
	ID        string   `json:"id"`
	URLs      []string `json:"urls"`
	ExpiresAt int64    `json:"expiresAt"`
}

func genID(n int) (string, error) {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil { return "", err }
	for i := 0; i < n; i++ { b[i] = letters[int(b[i])%len(letters)] }
	return string(b), nil
}

func lanURLs(port int) []string {
	urls := []string{fmt.Sprintf("http://localhost:%d", port)}
	ifaces, _ := net.Interfaces()
	seen := map[string]bool{}
	for _, ifc := range ifaces {
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() { continue }
			ip = ip.To4()
			if ip == nil { continue }
			s := fmt.Sprintf("http://%s:%d", ip.String(), port)
			if !seen[s] { urls = append(urls, s); seen[s] = true }
		}
	}
	return urls
}

func main() {
	var port int
	var bind string
	var publicDir string
	flag.IntVar(&port, "port", 7777, "port to listen on")
	flag.StringVar(&bind, "host", "0.0.0.0", "host bind address")
	flag.StringVar(&publicDir, "public", "public", "path to public assets")
	flag.Parse()

	// ensure correct content-type for .js
	_ = mime.AddExtensionType(".js", "text/javascript")

	st := store.New()

	mux := http.NewServeMux()

	// Static files
	absPublic, _ := filepath.Abs(publicDir)
	fs := http.FileServer(http.Dir(absPublic))
	mux.Handle("/", fs)

	// Create paste
	mux.HandleFunc("/api/pastes", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w, "method not allowed", http.StatusMethodNotAllowed); return }
		var req createReq
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20)) // 2MB
		if err != nil { http.Error(w, "bad request", http.StatusBadRequest); return }
		if err := json.Unmarshal(body, &req); err != nil { http.Error(w, "invalid json", http.StatusBadRequest); return }
		if strings.TrimSpace(req.Content) == "" { http.Error(w, "content required", http.StatusBadRequest); return }
		id, err := genID(10)
		if err != nil { http.Error(w, "id gen failed", http.StatusInternalServerError); return }
		now := time.Now().UnixMilli()
		maxTTL := int64(7*24*60*60) // 7 days seconds
		if req.TTL < 0 { req.TTL = 0 }
		if req.TTL > maxTTL { req.TTL = maxTTL }
		var expires int64
		if req.TTL > 0 { expires = now + req.TTL*1000 }
		p := store.Paste{ID: id, Title: strings.TrimSpace(req.Title), Content: req.Content, Language: strings.TrimSpace(req.Language), CreatedAt: now, ExpiresAt: expires, Passcode: req.Passcode}
		st.Set(p)
		urls := lanURLs(port)
		for i := range urls { urls[i] = fmt.Sprintf("%s/p/%s", urls[i], id) }
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(createResp{ID: id, URLs: urls, ExpiresAt: expires})
	})

	// Get paste JSON
	mux.HandleFunc("/api/pastes/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet { http.Error(w, "method not allowed", http.StatusMethodNotAllowed); return }
		id := strings.TrimPrefix(r.URL.Path, "/api/pastes/")
		p, ok := st.Get(id)
		if !ok { http.Error(w, "not found", http.StatusNotFound); return }
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(p)
	})

	// HTML view uses static file; route to paste.html
	mux.HandleFunc("/p/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(absPublic, "paste.html"))
	})

	addr := fmt.Sprintf("%s:%d", bind, port)
	server := &http.Server{ Addr: addr, Handler: logRequests(mux) }

	go func() {
		time.Sleep(100 * time.Millisecond)
		fmt.Println("Local Pastebin (Go) running on:")
		for _, u := range lanURLs(port) { fmt.Println(" -", u) }
		fmt.Println("POST pastes to", fmt.Sprintf("http://localhost:%d/api/pastes", port))
	}()

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
