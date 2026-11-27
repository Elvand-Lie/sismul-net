package main

import (
	"crypto/rand"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Elvand-Lie/sismul-net/internal/store"
)

// loginLimiter counts failed logins in process memory. V1 has a single control
// plane process, so no shared store (Redis) is needed for this.
type loginLimiter struct {
	mu       sync.Mutex
	failures map[string][]time.Time
}

const (
	loginWindow     = 15 * time.Minute
	perAccountLimit = 5  // failures per client IP and email
	perAddressLimit = 20 // failures per client IP across all emails
)

func newLoginLimiter() *loginLimiter {
	return &loginLimiter{failures: map[string][]time.Time{}}
}

func (l *loginLimiter) recent(key string, now time.Time) int {
	kept := l.failures[key][:0]
	for _, t := range l.failures[key] {
		if now.Sub(t) < loginWindow {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		delete(l.failures, key)
		return 0
	}
	l.failures[key] = kept
	return len(kept)
}

func (l *loginLimiter) allowed(ip, email string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	return l.recent(ip+"|"+email, now) < perAccountLimit && l.recent(ip, now) < perAddressLimit
}

func (l *loginLimiter) fail(ip, email string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if len(l.failures) > 10000 { // bound memory under a spray of distinct keys
		for key := range l.failures {
			l.recent(key, now)
		}
	}
	l.failures[ip+"|"+email] = append(l.failures[ip+"|"+email], now)
	l.failures[ip] = append(l.failures[ip], now)
}

func (l *loginLimiter) succeed(ip, email string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, ip+"|"+email)
}

func (a *webApp) loginForm(c *gin.Context) {
	if a.session(c) != nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}
	a.render(c, http.StatusOK, "login", view{Title: "Masuk"})
}

func (a *webApp) login(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
	email, _ := store.NormalizeEmail(c.PostForm("email"))
	password := c.PostForm("password")
	if len([]rune(email)) > 254 {
		email = string([]rune(email)[:254])
	}
	form := map[string]string{"email": email}
	ip := c.ClientIP()
	if !a.limiter.allowed(ip, email) {
		a.render(c, http.StatusTooManyRequests, "login", view{Title: "Masuk", Form: form, Error: "Terlalu banyak percobaan masuk yang gagal. Tunggu 15 menit, lalu coba lagi."})
		return
	}
	user, err := a.store.Authenticate(c.Request.Context(), email, password)
	if errors.Is(err, store.ErrCredentials) {
		a.limiter.fail(ip, email)
		if err := a.store.RecordEvent(c.Request.Context(), 0, "login_failed", email, ip); err != nil {
			log.Print("audit: cannot record failed login")
		}
		a.render(c, http.StatusUnauthorized, "login", view{Title: "Masuk", Form: form, Error: "Email atau kata sandi salah."})
		return
	}
	if err != nil {
		a.renderError(c, http.StatusServiceUnavailable, "Layanan masuk sedang tidak tersedia.")
		return
	}
	a.limiter.succeed(ip, email)
	// A new random token per login prevents session fixation. Only its hash is stored.
	token, csrf := rand.Text(), rand.Text()
	if err = a.store.CreateSession(c.Request.Context(), user.ID, []byte(token), csrf); err != nil {
		a.renderError(c, http.StatusServiceUnavailable, "Layanan masuk sedang tidak tersedia.")
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/", MaxAge: int(store.SessionLifetime / time.Second),
		HttpOnly: true, Secure: a.secureCookies, SameSite: http.SameSiteLaxMode,
	})
	c.Redirect(http.StatusSeeOther, "/")
}

func (a *webApp) logout(c *gin.Context) {
	s := a.session(c)
	if err := a.store.DeleteSession(c.Request.Context(), []byte(c.GetString("token")), s.User.ID); err != nil {
		log.Print("logout: cannot delete session")
	}
	http.SetCookie(c.Writer, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: a.secureCookies, SameSite: http.SameSiteLaxMode})
	c.Redirect(http.StatusSeeOther, "/login")
}

func (a *webApp) account(c *gin.Context) {
	a.render(c, http.StatusOK, "account", view{Title: "Akun", Active: "account"})
}

func (a *webApp) changePassword(c *gin.Context) {
	s := a.session(c)
	next := c.PostForm("new_password")
	v := view{Title: "Akun", Active: "account"}
	if next != c.PostForm("confirm_password") {
		v.Error = "Kata sandi baru dan ulangannya berbeda."
		a.render(c, http.StatusBadRequest, "account", v)
		return
	}
	err := a.store.ChangePassword(c.Request.Context(), s.User.ID, c.PostForm("current_password"), next, []byte(c.GetString("token")))
	switch {
	case errors.Is(err, store.ErrCredentials):
		v.Error = "Kata sandi saat ini salah."
		a.render(c, http.StatusBadRequest, "account", v)
	case errors.Is(err, store.ErrAccount):
		v.Error = "Kata sandi baru harus berisi 10 hingga 72 karakter."
		a.render(c, http.StatusBadRequest, "account", v)
	case err != nil:
		a.renderError(c, http.StatusServiceUnavailable, "Kata sandi gagal diubah.")
	default:
		v.Notice = "Kata sandi berhasil diubah. Sesi Anda di perangkat lain telah diakhiri."
		a.render(c, http.StatusOK, "account", v)
	}
}

func (a *webApp) about(c *gin.Context) {
	a.render(c, http.StatusOK, "about", view{Title: "Tentang", Active: "about"})
}
