package main

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// Run with: TEST_DATABASE_URL=postgres://... go test ./...   (use an empty database)
func TestAPI(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to run")
	}
	db, err := openDB(url)
	if err != nil {
		t.Fatal(err)
	}
	h := (&server{db}).routes()

	call := func(method, path, kind string, body io.Reader, want int) string {
		req := httptest.NewRequest(method, path, body)
		req.Header.Set("X-Makeup-App", "1")
		req.Header.Set("Content-Type", kind)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, rec.Code, want, rec.Body)
		}
		return rec.Body.String()
	}
	js := func(method, path, body string, want int) string {
		return call(method, path, "application/json", strings.NewReader(body), want)
	}

	js("POST", "/api/products", `{"name":"Lip","type":"lips","claimedHours":18,"details":{"finish":"matte"}}`, 201)
	js("POST", "/api/products", `{"name":""}`, 400)
	js("PUT", "/api/products/1", `{"name":"Lip 2","rating":4,"claimedHours":18}`, 200)
	js("PUT", "/api/products/999", `{"name":"x"}`, 404)
	js("POST", "/api/products/1/wears", `{"hours":6}`, 201)
	js("POST", "/api/products/1/wears", `{"hours":8}`, 201)
	js("POST", "/api/looks", `{"name":"Goth","productIds":[1]}`, 201)

	upload := func(data []byte, want int) {
		var b bytes.Buffer
		m := multipart.NewWriter(&b)
		f, _ := m.CreateFormFile("photo", "a.png")
		f.Write(data)
		m.Close()
		call("POST", "/api/products/1/photos", m.FormDataContentType(), &b, want)
	}
	upload([]byte("\x89PNG\r\n\x1a\nxxxx"), 201)
	upload([]byte("<html><script>alert(1)</script>"), 400)

	list := js("GET", "/api/products?q=lip", "", 200)
	for _, want := range []string{`"avgHours":7`, `"photoIds":[1]`, `"wearCount":2`} {
		if !strings.Contains(list, want) {
			t.Errorf("missing %s in %s", want, list)
		}
	}
	js("DELETE", "/api/products/1", "", 204)
	if got := js("GET", "/api/looks", "", 200); !strings.Contains(got, `"productIds":[]`) {
		t.Error("deleting a product should drop it from looks:", got)
	}

	// no header, no changes
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/looks", strings.NewReader(`{"name":"x"}`)))
	if rec.Code != http.StatusForbidden {
		t.Error("want 403, got", rec.Code)
	}
}

func TestLookups(t *testing.T) {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ai" {
			io.WriteString(w, `{"stop_reason":"end_turn","content":[{"type":"text","text":"Here: {\"name\":\"Glaze\",\"claimedHours\":3}"}]}`)
			return
		}
		io.WriteString(w, `{"products":[{"code":"123","product_name":"Balm","brands":"NYX"}]}`)
	}))
	defer fake.Close()
	beautyFactsURL, anthropicURL = fake.URL, fake.URL+"/ai"

	rec := httptest.NewRecorder()
	lookupDatabase(rec, httptest.NewRequest("GET", "/?q=balm", nil))
	if !strings.Contains(rec.Body.String(), `"brand":"NYX"`) {
		t.Error(rec.Code, rec.Body)
	}
	s, err := askClaude(t.Context(), "k", "glaze")
	if err != nil || s.Name != "Glaze" || s.ClaimedHours != 3 {
		t.Error(s, err)
	}
}
