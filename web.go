package main

import (
	"crypto/subtle"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Elvand-Lie/sismul-net/internal/node"
	"github.com/Elvand-Lie/sismul-net/internal/reconcile"
	"github.com/Elvand-Lie/sismul-net/internal/store"
)

// Templates and static assets are embedded so the control plane ships as one binary.
//
//go:embed templates/*.html
var templateFiles embed.FS

//go:embed static
var staticFiles embed.FS

const sessionCookie = "sismulnet_session"

// webApp is the control plane UI. Handlers only write desired state to PostgreSQL
// and wake reconcilers; they never call a NodeDriver mutation themselves.
type webApp struct {
	store         *store.Store
	drivers       map[string]node.NodeDriver
	workers       map[string]*reconcile.Worker
	settings      map[string]regionSettings
	pages         map[string]*template.Template
	limiter       *loginLimiter
	secureCookies bool
	allowedHosts  map[string]bool
}

type webOptions struct {
	SecureCookies  bool
	AllowedHosts   []string
	TrustedProxies []string
	// TrustedPlatform is a client-IP header set by the hosting platform, e.g. X-Real-IP.
	TrustedPlatform string
	Regions         map[string]regionSettings
}

// regionSettings are per-node options from the external configuration.
type regionSettings struct {
	Simulated bool     // FakeDriver: never a real node, always labelled in the UI
	Egress    bool     // node forwards client traffic to the Internet
	DNS       []string // full-tunnel resolvers
	MTU       int
	// Located is set when the configuration gives the node's coordinates for the map.
	Located             bool
	Latitude, Longitude float64
}

// view carries everything a page or fragment may render.
type view struct {
	Title     string
	Active    string
	Session   *store.Session
	CSRF      string
	Error     string
	Notice    string
	Form      map[string]string
	Kinds     []string
	Regions   []regionView
	Topology  topologyView
	Map       regionMap
	Filter    deviceFilter
	Page      devicePage
	Devices   []store.Device
	Device    store.Device
	History   []store.Event
	Steps     []lifecycleStep
	Config    string
	QRCode    template.URL
	Users     []store.User
	Audit     []store.AuditEntry
	Drift     []driftView
	Removals  []store.DriftRemoval
	Transfer  transferChart
	Stats     dashboardStats
	Simulated bool
}

var pageNames = []string{"login", "dashboard", "device_new", "device_created", "device_detail", "admin", "users", "audit", "account", "about", "error"}

func newWebApplication(s *store.Store, drivers map[string]node.NodeDriver, workers map[string]*reconcile.Worker, opts webOptions) (http.Handler, error) {
	a := &webApp{
		store: s, drivers: drivers, workers: workers, settings: opts.Regions,
		pages: map[string]*template.Template{}, limiter: newLoginLimiter(),
		secureCookies: opts.SecureCookies,
		allowedHosts:  map[string]bool{"127.0.0.1": true, "localhost": true},
	}
	if a.settings == nil {
		a.settings = map[string]regionSettings{}
	}
	for _, h := range opts.AllowedHosts {
		a.allowedHosts[strings.ToLower(h)] = true
	}
	for _, name := range append(pageNames, "fragments") {
		files := []string{"templates/layout.html", "templates/partials.html"}
		if name != "fragments" {
			files = append(files, "templates/"+name+".html")
		}
		t, err := template.New(name).Funcs(templateFuncs).ParseFS(templateFiles, files...)
		if err != nil {
			return nil, fmt.Errorf("template %s: %w", name, err)
		}
		a.pages[name] = t
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	if err := r.SetTrustedProxies(opts.TrustedProxies); err != nil {
		return nil, errors.New("invalid trusted_proxies")
	}
	r.TrustedPlatform = opts.TrustedPlatform
	r.Use(a.securityHeaders)
	static, _ := fs.Sub(staticFiles, "static")
	r.GET("/static/*file", func(c *gin.Context) {
		if strings.HasSuffix(c.Param("file"), "/") { // no directory listings
			c.Status(http.StatusNotFound)
			return
		}
		c.Header("Cache-Control", "public, max-age=3600")
		c.FileFromFS(c.Param("file"), http.FS(static))
	})
	r.GET("/healthz", a.health)
	r.GET("/about", a.optionalSession, a.about)
	r.GET("/login", a.optionalSession, a.loginForm)
	r.POST("/login", a.login)

	auth := r.Group("/", a.requireSession, a.checkCSRF)
	auth.GET("/", a.dashboard)
	auth.GET("/devices", func(c *gin.Context) { c.Redirect(http.StatusSeeOther, "/") })
	auth.GET("/devices/table", a.deviceTable)
	auth.GET("/devices/new", a.newDevice)
	auth.POST("/devices", a.createDevice)
	auth.GET("/devices/:id", a.deviceDetail)
	auth.GET("/devices/:id/status", a.deviceStatus)
	auth.POST("/devices/:id/revoke", a.revokeDevice)
	auth.POST("/devices/:id/regenerate", a.regenerateDevice)
	auth.GET("/account", a.account)
	auth.POST("/account/password", a.changePassword)
	auth.POST("/logout", a.logout)

	admin := auth.Group("/admin", a.requireAdmin)
	admin.GET("", a.adminDashboard)
	admin.GET("/users", a.users)
	admin.POST("/users", a.createUser)
	admin.POST("/users/:id/active", a.setUserActive)
	admin.GET("/audit", a.auditLog)
	admin.POST("/nodes/:id/drift", a.requestDriftRemoval)
	admin.POST("/nodes/:id/test", a.testNode)
	admin.POST("/nodes/:id/resync", a.resyncNode)
	admin.POST("/nodes/:id/accepting", a.setNodeAccepting)
	auth.GET("/api/nodes", a.requireAdmin, a.apiNodes)
	auth.GET("/api/app/session", a.appSession)
	auth.POST("/api/app/devices", a.appCreateDevice)

	r.NoRoute(a.optionalSession, func(c *gin.Context) {
		a.renderError(c, http.StatusNotFound, "Halaman tidak ditemukan.")
	})
	// Rejects cross-site state changes using Sec-Fetch-Site/Origin, including the
	// login form, which has no session-bound CSRF token yet.
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "Permintaan dari situs lain ditolak.", http.StatusForbidden)
	}))
	return protection.Handler(r), nil
}

// securityHeaders refuses unexpected Host headers (DNS rebinding) and disables
// caching, because pages can contain one-time configurations.
func (a *webApp) securityHeaders(c *gin.Context) {
	host := c.Request.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if !a.allowedHosts[strings.ToLower(host)] {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	h := c.Writer.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Pragma", "no-cache")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
	c.Next()
}

func (a *webApp) lookupSession(c *gin.Context) (*store.Session, error) {
	token, err := c.Cookie(sessionCookie)
	if err != nil || token == "" || len(token) > 64 {
		return nil, nil
	}
	s, err := a.store.SessionByToken(c.Request.Context(), []byte(token))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	c.Set("token", token)
	return &s, nil
}

func (a *webApp) optionalSession(c *gin.Context) {
	if s, err := a.lookupSession(c); err == nil && s != nil {
		c.Set("session", s)
	}
	c.Next()
}

// requireSession sends anonymous browsers to the login page. HTMX polling requests
// get an HX-Redirect so an expired session leaves the page cleanly.
func (a *webApp) requireSession(c *gin.Context) {
	s, err := a.lookupSession(c)
	if err != nil {
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	}
	if s == nil {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "signed_out"})
			return
		}
		if c.GetHeader("HX-Request") == "true" {
			c.Header("HX-Redirect", "/login")
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Redirect(http.StatusSeeOther, "/login")
		c.Abort()
		return
	}
	c.Set("session", s)
	c.Next()
}

func (a *webApp) requireAdmin(c *gin.Context) {
	if s := a.session(c); s == nil || !s.User.IsAdmin() {
		a.renderError(c, http.StatusForbidden, "Halaman ini memerlukan akses admin.")
		c.Abort()
		return
	}
	c.Next()
}

// checkCSRF requires the session token on every state change: a hidden form field
// for normal forms, or the X-CSRF-Token header that app.js adds to HTMX requests.
func (a *webApp) checkCSRF(c *gin.Context) {
	if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
		c.Next()
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
	token := c.GetHeader("X-CSRF-Token")
	if token == "" {
		token = c.PostForm("csrf")
	}
	s := a.session(c)
	if s == nil || subtle.ConstantTimeCompare([]byte(token), []byte(s.CSRF)) != 1 {
		a.renderError(c, http.StatusForbidden, "Token formulir tidak valid. Muat ulang halaman lalu coba lagi.")
		c.Abort()
		return
	}
	c.Next()
}

func (a *webApp) session(c *gin.Context) *store.Session {
	if v, ok := c.Get("session"); ok {
		return v.(*store.Session)
	}
	return nil
}

func (a *webApp) render(c *gin.Context, code int, page string, v view) {
	v.Session = a.session(c)
	if v.Session != nil {
		v.CSRF = v.Session.CSRF
	}
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Status(code)
	if err := a.pages[page].ExecuteTemplate(c.Writer, "layout", v); err != nil {
		log.Printf("render %s: %v", page, err)
	}
}

// fragment renders one partial for an HTMX swap.
func (a *webApp) fragment(c *gin.Context, name string, v view) {
	v.Session = a.session(c)
	if v.Session != nil {
		v.CSRF = v.Session.CSRF
	}
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Status(http.StatusOK)
	if err := a.pages["fragments"].ExecuteTemplate(c.Writer, name, v); err != nil {
		log.Printf("render fragment %s: %v", name, err)
	}
}

func (a *webApp) renderError(c *gin.Context, code int, message string) {
	a.render(c, code, "error", view{Title: fmt.Sprintf("Kesalahan %d", code), Error: message})
}

var templateFuncs = template.FuncMap{
	"label":         webLabel,
	"regionLabel":   regionLabel,
	"handshakeTime": func(timestamp int64) string { return webLabel(formatHandshake(timestamp)) },
	"shortKey": func(key string) string {
		if len(key) > 12 {
			return key[:12] + "…"
		}
		return key
	},
	"removalClass": func(state string) string {
		switch state {
		case "removed":
			return "text-bg-success"
		case "refused":
			return "text-bg-danger"
		}
		return "text-bg-warning"
	},
	"half":         func(n int) int { return n / 2 },
	"inc":          func(n int) int { return n + 1 },
	"dec":          func(n int) int { return n - 1 },
	"filterStates": func() []string { return filterStates },
	"chartHeight":  func(rows []transferRow) int { return len(rows)*44 + 4 },
	"barEnd":       func(width int) int { return 170 + width + 6 },
	"bytes":        formatBytes,
	"when": func(t time.Time) string {
		if t.IsZero() {
			return "-"
		}
		return t.Local().Format("2006-01-02 15:04:05")
	},
	"ago": func(unix int64) string {
		if unix == 0 {
			return "belum pernah"
		}
		return formatAge(time.Since(time.Unix(unix, 0)))
	},
	"stateClass": func(state string) string {
		switch state {
		case "active":
			return "text-bg-success"
		case "pending":
			return "text-bg-warning"
		case "revoking":
			return "text-bg-danger"
		}
		return "text-bg-secondary"
	},
	"activityClass": func(activity string) string {
		switch activity {
		case "active recently":
			return "sn-activity-live"
		case "inactive":
			return "sn-activity-idle"
		case "never seen", "peer removed":
			return "sn-activity-never"
		}
		return "sn-activity-unknown"
	},
	"health": func(state string) string {
		switch state {
		case "operational":
			return "ok"
		case "degraded":
			return "warn"
		case "unconfigured":
			return "off"
		}
		return "down"
	},
}

func formatBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

func formatAge(d time.Duration) string {
	switch {
	case d < 0:
		return "baru saja"
	case d < time.Minute:
		return fmt.Sprintf("%d detik lalu", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%d menit lalu", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%d jam lalu", int(d.Hours()))
	}
	return fmt.Sprintf("%d hari lalu", int(d.Hours()/24))
}
