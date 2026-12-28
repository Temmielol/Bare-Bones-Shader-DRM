package main

import (
	"crypto/subtle"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

type entry struct {
	Key     string `json:"key"`
	Machine string `json:"machine"`
	Note    string `json:"note"`
}

type allowList struct {
	Keys []entry `json:"keys"`
}

type request struct {
	Key     string `json:"key"`
	Machine string `json:"machine"`
	Shader  string `json:"shader"`
}

type reply struct {
	OK     bool   `json:"ok"`
	Reason string `json:"reason,omitempty"`
	Name   string `json:"name,omitempty"`
	Source string `json:"source,omitempty"`
}

type server struct {
	allowPath string
	shaderDir string
}

const maxBody = 16 << 10

var shaderName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func same(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func (s *server) allowed(key, machine string) (bool, string) {
	raw, err := os.ReadFile(s.allowPath)
	if err != nil {
		return false, "The server has no allow list yet."
	}
	var list allowList
	if err := json.Unmarshal(raw, &list); err != nil {
		return false, "The server's allow list could not be read."
	}
	found := false
	pinned := ""
	for _, e := range list.Keys {
		if e.Key != "" && same(e.Key, key) {
			found = true
			pinned = e.Machine
		}
	}
	if key == "" || !found {
		return false, "This access key is not on the allow list."
	}
	if pinned != "" && !same(pinned, machine) {
		return false, "This access key belongs to another machine."
	}
	return true, ""
}

func (s *server) decide(req request) (int, reply) {
	ok, reason := s.allowed(req.Key, req.Machine)
	if !ok {
		return http.StatusForbidden, reply{Reason: reason}
	}
	if !shaderName.MatchString(req.Shader) {
		return http.StatusNotFound, reply{Reason: "There is no shader with that name."}
	}
	source, err := os.ReadFile(filepath.Join(s.shaderDir, req.Shader+".shader"))
	if err != nil {
		return http.StatusNotFound, reply{Reason: "There is no shader with that name."}
	}
	return http.StatusOK, reply{OK: true, Name: req.Shader, Source: string(source)}
}

func (s *server) handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		send(w, http.StatusMethodNotAllowed, reply{Reason: "Use POST."})
		return
	}
	var req request
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		send(w, http.StatusBadRequest, reply{Reason: "The request could not be read."})
		return
	}
	status, out := s.decide(req)
	send(w, status, out)
}

func send(w http.ResponseWriter, status int, out reply) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(out)
}

func main() {
	addr := flag.String("addr", ":8080", "address to listen on")
	allow := flag.String("allow", "allowlist.json", "path of the allow list")
	shaders := flag.String("shaders", "shaders", "folder that holds the .shader files")
	flag.Parse()

	s := &server{allowPath: *allow, shaderDir: *shaders}
	mux := http.NewServeMux()
	mux.HandleFunc("/shader", s.handle)
	web := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
	}
	log.Printf("shader server listening on %s", *addr)
	log.Fatal(web.ListenAndServe())
}
