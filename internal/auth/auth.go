// Package auth melindungi dashboard dengan satu ADMIN_TOKEN. Setelah login,
// browser menerima cookie sesi bertanda tangan (HMAC) yang berlaku 24 jam.
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	MinTokenLength = 32

	sessionCookie = "uvps_session"
	sessionTTL    = 24 * time.Hour

	// Header ini tidak bisa dikirim lintas-situs tanpa preflight CORS,
	// sehingga menjadi perlindungan CSRF untuk request yang mengubah data.
	csrfHeader = "X-Requested-With"
	csrfValue  = "use-to-vps"

	maxFailures   = 5
	failureWindow = time.Minute
)

type Auth struct {
	tokenHash    [32]byte
	key          []byte
	secureCookie bool
	public       map[string]bool

	mu       sync.Mutex
	failures map[string]*attempt
}

type attempt struct {
	count   int
	resetAt time.Time
}

// New membuat Auth. publicPaths adalah path /api/... yang tidak memakai
// sesi (misalnya webhook yang diverifikasi dengan HMAC sendiri).
func New(adminToken string, secureCookie bool, publicPaths ...string) (*Auth, error) {
	if len(adminToken) < MinTokenLength {
		return nil, errors.New("ADMIN_TOKEN minimal 32 karakter (buat dengan: openssl rand -hex 32)")
	}

	keyMaterial := sha256.Sum256([]byte("use-to-vps/session/v1:" + adminToken))

	a := &Auth{
		tokenHash:    sha256.Sum256([]byte(adminToken)),
		key:          keyMaterial[:],
		secureCookie: secureCookie,
		public:       map[string]bool{"/api/login": true},
		failures:     map[string]*attempt{},
	}

	for _, path := range publicPaths {
		a.public[path] = true
	}

	return a, nil
}

// Middleware: semua path /api/ wajib punya sesi valid, kecuali path publik.
// Request yang mengubah data juga wajib membawa header CSRF.
func (a *Auth) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}

		isWebhook := a.public[r.URL.Path] && r.URL.Path != "/api/login"
		if isWebhook {
			next.ServeHTTP(w, r)
			return
		}

		if !isSafeMethod(r.Method) && r.Header.Get(csrfHeader) != csrfValue {
			writeJSONError(w, http.StatusForbidden, "header X-Requested-With tidak ada")
			return
		}

		if r.URL.Path != "/api/login" && !a.validSession(r) {
			writeJSONError(w, http.StatusUnauthorized, "belum login")
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (a *Auth) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method tidak diizinkan")
		return
	}

	ip := clientIP(r)
	if a.blocked(ip) {
		w.Header().Set("Retry-After", strconv.Itoa(int(failureWindow.Seconds())))
		writeJSONError(w, http.StatusTooManyRequests, "terlalu banyak percobaan, coba lagi sebentar lagi")
		return
	}

	var body struct {
		Token string `json:"token"`
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "permintaan tidak valid")
		return
	}

	given := sha256.Sum256([]byte(body.Token))
	if subtle.ConstantTimeCompare(given[:], a.tokenHash[:]) != 1 {
		a.recordFailure(ip)
		writeJSONError(w, http.StatusUnauthorized, "token salah")
		return
	}

	a.clearFailures(ip)

	expires := time.Now().Add(sessionTTL)
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    a.sign(expires.Unix()),
		Path:     "/",
		Expires:  expires,
		MaxAge:   int(sessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   a.secureCookie,
		SameSite: http.SameSiteLaxMode,
	})

	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": true})
}

func (a *Auth) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method tidak diizinkan")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   a.secureCookie,
		SameSite: http.SameSiteLaxMode,
	})

	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": false})
}

func (a *Auth) validSession(r *http.Request) bool {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return false
	}

	expiry, signature, ok := strings.Cut(cookie.Value, ".")
	if !ok {
		return false
	}

	expiresAt, err := strconv.ParseInt(expiry, 10, 64)
	if err != nil || time.Now().Unix() >= expiresAt {
		return false
	}

	expected := a.sign(expiresAt)
	_, expectedSignature, _ := strings.Cut(expected, ".")

	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}

func (a *Auth) sign(expiresAt int64) string {
	expiry := strconv.FormatInt(expiresAt, 10)

	mac := hmac.New(sha256.New, a.key)
	mac.Write([]byte(expiry))

	return expiry + "." + hex.EncodeToString(mac.Sum(nil))
}

func (a *Auth) blocked(ip string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	entry, ok := a.failures[ip]
	if !ok {
		return false
	}

	if time.Now().After(entry.resetAt) {
		delete(a.failures, ip)
		return false
	}

	return entry.count >= maxFailures
}

func (a *Auth) recordFailure(ip string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	now := time.Now()

	if len(a.failures) > 1000 {
		for key, entry := range a.failures {
			if now.After(entry.resetAt) {
				delete(a.failures, key)
			}
		}
	}

	entry, ok := a.failures[ip]
	if !ok || now.After(entry.resetAt) {
		entry = &attempt{resetAt: now.Add(failureWindow)}
		a.failures[ip] = entry
	}

	entry.count++
}

func (a *Auth) clearFailures(ip string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	delete(a.failures, ip)
}

// clientIP memakai alamat koneksi langsung. Header X-Forwarded-For sengaja
// tidak dipercaya; di belakang reverse proxy semua klien terlihat sebagai
// satu IP sehingga batas percobaan berlaku bersama.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return host
}

func isSafeMethod(method string) bool {
	return method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
