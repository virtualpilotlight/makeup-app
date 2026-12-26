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

	if _, err := db.Exec(`TRUNCATE users, sessions, products, photos, wear_logs, looks, look_products RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}
	// something saved by the earlier version, before there were users
	if _, err := db.Exec(`INSERT INTO products (name) VALUES ('old balm')`); err != nil {
		t.Fatal(err)
	}
	var cookie *http.Cookie
	call := func(method, path, kind string, body io.Reader, want int) string {
		req := httptest.NewRequest(method, path, body)
		if cookie != nil {
			req.AddCookie(cookie)
		}
		req.Header.Set("X-Makeup-App", "1")
		req.Header.Set("Content-Type", kind)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, rec.Code, want, rec.Body)
		}
		if c := rec.Result().Cookies(); len(c) > 0 {
			cookie = c[0]
		}
		return rec.Body.String()
	}
	js := func(method, path, body string, want int) string {
		return call(method, path, "application/json", strings.NewReader(body), want)
	}

	js("GET", "/api/products", "", 401)
	js("POST", "/api/register", `{"username":"Omega","password":"short"}`, 400)
	js("POST", "/api/register", `{"username":"Omega","password":"longenough"}`, 200)
	if got := js("GET", "/api/products", "", 200); !strings.Contains(got, "old balm") {
		t.Error("first account should keep earlier products:", got)
	}
	js("DELETE", "/api/products/1", "", 204)

	js("POST", "/api/products", `{"name":"Lip","type":"lips","subtype":"gloss","url":"https://example.com/lip","claimedHours":18,"details":{"finish":"matte"}}`, 201)
	js("POST", "/api/products", `{"name":""}`, 400)
	js("POST", "/api/products", `{"name":"x","url":"javascript:alert(1)"}`, 400)
	js("PUT", "/api/products/2", `{"name":"Lip 2","rating":4,"claimedHours":18}`, 200)
	js("PUT", "/api/products/999", `{"name":"x"}`, 404)
	js("POST", "/api/products/2/wears", `{"hours":6}`, 201)
	js("POST", "/api/products/2/wears", `{"hours":8}`, 201)
	js("POST", "/api/looks", `{"name":"Goth","productIds":[2]}`, 201)

	upload := func(data []byte, want int) {
		var b bytes.Buffer
		m := multipart.NewWriter(&b)
		f, _ := m.CreateFormFile("photo", "a.png")
		f.Write(data)
		m.Close()
		call("POST", "/api/products/2/photos", m.FormDataContentType(), &b, want)
	}
	upload([]byte("\x89PNG\r\n\x1a\nxxxx"), 201)
	upload([]byte("<html><script>alert(1)</script>"), 400)

	list := js("GET", "/api/products?q=lip", "", 200)
	for _, want := range []string{`"avgHours":7`, `"photoIds":[1]`, `"wearCount":2`} {
		if !strings.Contains(list, want) {
			t.Errorf("missing %s in %s", want, list)
		}
	}

	// a second user must not see or touch any of it
	first := cookie
	js("POST", "/api/register", `{"username":"omega","password":"longenough"}`, 409)
	js("POST", "/api/register", `{"username":"friend","password":"longenough"}`, 200)
	for _, path := range []string{"/api/products", "/api/looks"} {
		if got := strings.TrimSpace(js("GET", path, "", 200)); got != "[]" {
			t.Error("second user sees", path, got)
		}
	}
	js("PUT", "/api/products/2", `{"name":"mine now"}`, 404)
	js("DELETE", "/api/products/2", "", 404)
	js("POST", "/api/products/2/wears", `{"hours":1}`, 404)
	js("POST", "/api/looks", `{"name":"copy","productIds":[2]}`, 404)
	js("GET", "/api/photos/1", "", 404)
	js("DELETE", "/api/photos/1", "", 404)
	js("DELETE", "/api/looks/1", "", 404)
	upload([]byte("\x89PNG\r\n\x1a\nxxxx"), 404)

	// logging out kills the session, not just the cookie
	second := cookie
	js("POST", "/api/logout", "", 204)
	cookie = second
	js("GET", "/api/me", "", 401)
	js("POST", "/api/login", `{"username":"omega","password":"wrong-password"}`, 401)
	js("POST", "/api/login", `{"username":"nobody","password":"wrong-password"}`, 401)
	js("POST", "/api/login", `{"username":"OMEGA","password":"longenough"}`, 200)
	if cookie == first || !cookie.HttpOnly {
		t.Error("want a new HttpOnly session cookie")
	}

	js("GET", "/api/photos/1", "", 200)
	js("DELETE", "/api/products/2", "", 204)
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
