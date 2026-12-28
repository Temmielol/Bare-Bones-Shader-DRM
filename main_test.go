package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const demoSource = "Shader \"Temmie/DemoDRM\" { SubShader { Pass { } } }"

func setup(t *testing.T, allow string) (*server, http.Handler) {
	t.Helper()
	dir := t.TempDir()
	shaders := filepath.Join(dir, "shaders")
	if err := os.Mkdir(shaders, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shaders, "Demo.shader"), []byte(demoSource), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "secret.txt"), []byte("not a shader"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := &server{allowPath: filepath.Join(dir, "allowlist.json"), shaderDir: shaders}
	if allow != "" {
		if err := os.WriteFile(s.allowPath, []byte(allow), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return s, http.HandlerFunc(s.handle)
}

func ask(t *testing.T, h http.Handler, method, body string) (int, reply, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, "/shader", strings.NewReader(body)))
	var out reply
	raw := rec.Body.String()
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("reply is not JSON: %q", raw)
	}
	return rec.Code, out, raw
}

func body(key, machine, shader string) string {
	raw, _ := json.Marshal(request{Key: key, Machine: machine, Shader: shader})
	return string(raw)
}

const twoKeys = `{"keys":[{"key":"open-key","machine":""},{"key":"pinned-key","machine":"machine-a"},{"key":"","machine":""}]}`

func TestAllowedKeyGetsTheSource(t *testing.T) {
	_, h := setup(t, twoKeys)
	code, out, _ := ask(t, h, http.MethodPost, body("open-key", "any-machine", "Demo"))
	if code != http.StatusOK || !out.OK || out.Source != demoSource || out.Name != "Demo" || out.Reason != "" {
		t.Fatalf("got %d %+v", code, out)
	}
}

func TestRefusalsNeverCarryTheSource(t *testing.T) {
	_, h := setup(t, twoKeys)
	cases := []struct {
		name   string
		method string
		body   string
		code   int
	}{
		{"unknown key", http.MethodPost, body("wrong-key", "m", "Demo"), http.StatusForbidden},
		{"empty key", http.MethodPost, body("", "m", "Demo"), http.StatusForbidden},
		{"key that is a prefix", http.MethodPost, body("open-ke", "m", "Demo"), http.StatusForbidden},
		{"pinned key on another machine", http.MethodPost, body("pinned-key", "machine-b", "Demo"), http.StatusForbidden},
		{"pinned key with no machine", http.MethodPost, body("pinned-key", "", "Demo"), http.StatusForbidden},
		{"unknown shader", http.MethodPost, body("open-key", "m", "Missing"), http.StatusNotFound},
		{"empty shader name", http.MethodPost, body("open-key", "m", ""), http.StatusNotFound},
		{"path in shader name", http.MethodPost, body("open-key", "m", "../secret"), http.StatusNotFound},
		{"dots in shader name", http.MethodPost, body("open-key", "m", "..%2fsecret.txt"), http.StatusNotFound},
		{"not JSON", http.MethodPost, "key=open-key", http.StatusBadRequest},
		{"GET", http.MethodGet, "", http.StatusMethodNotAllowed},
		{"too large", http.MethodPost, `{"key":"` + strings.Repeat("a", maxBody) + `"}`, http.StatusBadRequest},
	}
	for _, c := range cases {
		code, out, raw := ask(t, h, c.method, c.body)
		if code != c.code || out.OK || out.Source != "" || out.Reason == "" {
			t.Errorf("%s: got %d %+v", c.name, code, out)
		}
		if strings.Contains(raw, "Temmie/DemoDRM") || strings.Contains(raw, "not a shader") {
			t.Errorf("%s: reply leaks file content: %q", c.name, raw)
		}
	}
}

func TestWrongKeyDoesNotRevealWhichShadersExist(t *testing.T) {
	_, h := setup(t, twoKeys)
	_, real, _ := ask(t, h, http.MethodPost, body("wrong-key", "m", "Demo"))
	_, fake, _ := ask(t, h, http.MethodPost, body("wrong-key", "m", "Missing"))
	if real.Reason != fake.Reason {
		t.Fatalf("different answers: %q and %q", real.Reason, fake.Reason)
	}
}

func TestPinnedKeyWorksOnItsMachine(t *testing.T) {
	_, h := setup(t, twoKeys)
	code, out, _ := ask(t, h, http.MethodPost, body("pinned-key", "machine-a", "Demo"))
	if code != http.StatusOK || !out.OK || out.Source != demoSource {
		t.Fatalf("got %d %+v", code, out)
	}
}

func TestRemovingAKeyTakesEffectOnTheNextRequest(t *testing.T) {
	s, h := setup(t, twoKeys)
	if code, _, _ := ask(t, h, http.MethodPost, body("open-key", "m", "Demo")); code != http.StatusOK {
		t.Fatalf("before removal: %d", code)
	}
	if err := os.WriteFile(s.allowPath, []byte(`{"keys":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := ask(t, h, http.MethodPost, body("open-key", "m", "Demo"))
	if code != http.StatusForbidden || out.OK || out.Source != "" {
		t.Fatalf("after removal: %d %+v", code, out)
	}
}

func TestMissingOrBrokenAllowListRefusesEveryone(t *testing.T) {
	_, h := setup(t, "")
	code, out, _ := ask(t, h, http.MethodPost, body("open-key", "m", "Demo"))
	if code != http.StatusForbidden || out.OK || out.Source != "" {
		t.Fatalf("missing list: %d %+v", code, out)
	}
	_, h = setup(t, "{not json")
	code, out, _ = ask(t, h, http.MethodPost, body("open-key", "m", "Demo"))
	if code != http.StatusForbidden || out.OK || out.Source != "" {
		t.Fatalf("broken list: %d %+v", code, out)
	}
}

func TestShippedFilesWorkTogether(t *testing.T) {
	raw, err := os.ReadFile("allowlist.json")
	if err != nil {
		t.Fatal(err)
	}
	var list allowList
	if err := json.Unmarshal(raw, &list); err != nil || len(list.Keys) != 1 || list.Keys[0].Key != "Thisisakey" || list.Keys[0].Machine != "" {
		t.Fatalf("shipped allow list: %v %+v", err, list)
	}
	s := &server{allowPath: "allowlist.json", shaderDir: "shaders"}
	rec := httptest.NewRecorder()
	s.handle(rec, httptest.NewRequest(http.MethodPost, "/shader", bytes.NewReader([]byte(body("Thisisakey", "any-machine", "Demo")))))
	var out reply
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || !out.OK || !strings.HasPrefix(out.Source, "Shader \"Temmie/DemoDRM\"") {
		t.Fatalf("got %d %v %+v", rec.Code, err, reply{OK: out.OK, Reason: out.Reason, Name: out.Name})
	}
	rec = httptest.NewRecorder()
	s.handle(rec, httptest.NewRequest(http.MethodPost, "/shader", bytes.NewReader([]byte(body("thisisakey", "any-machine", "Demo")))))
	if rec.Code != http.StatusForbidden || strings.Contains(rec.Body.String(), "Temmie/DemoDRM") {
		t.Fatalf("a key that differs only in case got %d", rec.Code)
	}
}
