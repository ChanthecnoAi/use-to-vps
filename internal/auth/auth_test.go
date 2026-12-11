package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testToken = "0123456789abcdef0123456789abcdef"

func newServer(t *testing.T) http.Handler {
	t.Helper()

	a, err := New(testToken, false, "/api/github/webhook")
	if err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/login", a.Login)
	mux.HandleFunc("/api/data", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("/api/github/webhook", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("hook")) })
	mux.HandleFunc("/index.html", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("page")) })

	return a.Middleware(mux)
}

func do(h http.Handler, method, path, body string, cookies []*http.Cookie, csrf bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.RemoteAddr = "203.0.113.9:1234"
	if csrf {
		req.Header.Set("X-Requested-With", "use-to-vps")
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	return rec
}

func TestTokenTooShort(t *testing.T) {
	if _, err := New("pendek", false); err == nil {
		t.Fatal("token pendek seharusnya ditolak")
	}
}

func TestLoginFlow(t *testing.T) {
	h := newServer(t)

	if rec := do(h, "GET", "/api/data", "", nil, false); rec.Code != http.StatusUnauthorized {
		t.Fatalf("tanpa sesi: %d", rec.Code)
	}
	if rec := do(h, "GET", "/index.html", "", nil, false); rec.Code != http.StatusOK {
		t.Fatalf("halaman statis harus publik: %d", rec.Code)
	}
	if rec := do(h, "POST", "/api/github/webhook", "{}", nil, false); rec.Code != http.StatusOK {
		t.Fatalf("webhook harus melewati sesi: %d", rec.Code)
	}

	if rec := do(h, "POST", "/api/login", `{"token":"salah"}`, nil, false); rec.Code != http.StatusForbidden {
		t.Fatalf("login tanpa header CSRF: %d", rec.Code)
	}
	if rec := do(h, "POST", "/api/login", `{"token":"salah"}`, nil, true); rec.Code != http.StatusUnauthorized {
		t.Fatalf("token salah: %d", rec.Code)
	}

	rec := do(h, "POST", "/api/login", `{"token":"`+testToken+`"}`, nil, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("login benar: %d %s", rec.Code, rec.Body)
	}

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie sesi tidak aman: %+v", cookies)
	}

	if rec := do(h, "GET", "/api/data", "", cookies, false); rec.Code != http.StatusOK {
		t.Fatalf("dengan sesi: %d", rec.Code)
	}

	forged := &http.Cookie{Name: cookies[0].Name, Value: "9999999999.deadbeef"}
	if rec := do(h, "GET", "/api/data", "", []*http.Cookie{forged}, false); rec.Code != http.StatusUnauthorized {
		t.Fatalf("cookie palsu: %d", rec.Code)
	}

	if rec := do(h, "POST", "/api/data", "{}", cookies, false); rec.Code != http.StatusForbidden {
		t.Fatalf("POST tanpa header CSRF: %d", rec.Code)
	}
	if rec := do(h, "POST", "/api/data", "{}", cookies, true); rec.Code != http.StatusOK {
		t.Fatalf("POST dengan header CSRF: %d", rec.Code)
	}
}

func TestLoginRateLimit(t *testing.T) {
	h := newServer(t)

	for i := 0; i < maxFailures; i++ {
		do(h, "POST", "/api/login", `{"token":"salah"}`, nil, true)
	}

	rec := do(h, "POST", "/api/login", `{"token":"`+testToken+`"}`, nil, true)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("seharusnya 429, dapat %d", rec.Code)
	}
}
