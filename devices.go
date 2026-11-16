package main

import (
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"html/template"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/Elvand-Lie/sismul-net/internal/node"
	"github.com/Elvand-Lie/sismul-net/internal/reconcile"
	"github.com/Elvand-Lie/sismul-net/internal/store"
	"github.com/Elvand-Lie/sismul-net/internal/wireguard"
)

type deviceApplication struct {
	store   *store.Store
	drivers map[string]node.NodeDriver
	workers map[string]*reconcile.Worker
	csrf    string
}
type deviceView struct {
	CSRF     string
	Devices  []store.Device
	Nodes    []store.Node
	Statuses []node.Status
	Device   store.Device
	Config   string
	History  []store.Event
	Refresh  bool
}

var devicePages = template.Must(template.New("devices").Funcs(template.FuncMap{"handshakeTime": formatHandshake}).Parse(`
{{define "head"}}<!doctype html><html><head><meta name="viewport" content="width=device-width,initial-scale=1"><title>SismulNet devices</title>
{{if .Refresh}}<meta http-equiv="refresh" content="3">{{end}}
<style>body{font:16px system-ui;max-width:1100px;margin:2rem auto;padding:0 1rem}nav,a,button{margin-right:.6rem}table{width:100%;border-collapse:collapse}td,th{padding:.65rem;text-align:left;border-bottom:1px solid #ccc}input,select,button{font:inherit;padding:.4rem}textarea{width:100%;height:19rem}code{overflow-wrap:anywhere}.scroll{overflow-x:auto}.error{color:#a11}</style></head><body>
<h1>SismulNet</h1><nav><a href="/">Devices and nodes</a><a href="/devices/new">Add device</a><a href="/api/node">Live node JSON</a></nav>
<p>Local operator demo. Authentication and multi-user authorization are not implemented.</p>{{end}}
{{define "list"}}{{template "head" .}}
<h2>Actual node observations</h2>{{range .Statuses}}<section><h3>{{.Name}} · {{.Region}}</h3><p>{{.State}} · {{.Detail}}</p>{{if .Observed}}<p>WireGuard interface wg0 up: {{.InterfaceUp}} · Peer count: {{.PeerCount}} · Latest handshake: {{handshakeTime .LatestHandshake}}</p>{{else}}<p>Interface status, peers and activity: not observed.</p>{{end}}<small>Checked {{.CheckedAt}}</small></section>{{end}}
<h2>Devices</h2><div class="scroll"><table><tr><th>Device</th><th>Region</th><th>Address</th><th>Provisioning</th><th>Activity</th><th>Last error</th></tr>
{{range .Devices}}<tr><td><a href="/devices/{{.ID}}">{{.Name}}</a></td><td>{{.Region}}</td><td>{{.Address}}</td><td>{{.State}}</td><td>{{.Activity}}</td><td class="error">{{.LastError}}</td></tr>{{else}}<tr><td colspan="6">No application-managed devices yet.</td></tr>{{end}}</table></div>
<h2>Drift (reported, never automatically deleted)</h2>{{range .Nodes}}<h3>{{.ID}}</h3>{{if .LastError}}<p class="error">{{.LastError}}; drift observation may be stale.</p>{{end}}<pre>{{.Drift}}</pre>{{end}}<p>The existing demonstration peer is reserved and remains unmanaged.</p></body></html>{{end}}
{{define "new"}}{{template "head" .}}<h2>Add device</h2><form method="POST" action="/devices">
<input type="hidden" name="csrf" value="{{.CSRF}}"><label>Name <input name="name" required maxlength="100"></label>
<label>Region <select name="region">{{range .Nodes}}<option value="{{.ID}}">{{.Region}}</option>{{end}}</select></label><button>Create device</button></form>
<p>The next response shows your private configuration once. Save it before leaving; if lost, revoke the device and create a replacement.</p></body></html>{{end}}
{{define "detail"}}{{template "head" .}}<h2>{{.Device.Name}}</h2><p>Region: {{.Device.Region}} · Address: {{.Device.Address}}/32</p>
<p>Provisioning: <strong>{{.Device.State}}</strong> · Activity: {{.Device.Activity}}</p><p>Latest observed handshake: {{handshakeTime .Device.LastHandshake}}</p>
<p class="error">{{.Device.LastError}} {{.Device.NodeError}}</p><p>Attempts: {{.Device.Attempts}} · Public key: <code>{{.Device.PublicKey}}</code></p>
{{if .Config}}<h3>Save this configuration now</h3><p>This is the one-time create response. The server does not store your private key. Do not resubmit this form response.</p>
<textarea id="client-config" readonly autocomplete="off" spellcheck="false" data-filename="sn-{{.Device.ID}}.conf">{{.Config}}</textarea><p><button id="download-config" type="button">Download configuration</button><a href="/devices/{{.Device.ID}}">I saved it — view current status</a></p><script src="/config-download.js" defer></script>
{{else}}<p>The configuration cannot be retrieved again. If it is lost, revoke this device and create a replacement.</p>{{end}}
{{if or (eq .Device.State "pending") (eq .Device.State "active")}}<form method="POST" action="/devices/{{.Device.ID}}/revoke"><input type="hidden" name="csrf" value="{{.CSRF}}"><button>Revoke device</button></form>{{end}}
<h3>Recorded lifecycle</h3><ul>{{range .History}}<li>{{.Event}} — {{.CreatedAt}}</li>{{end}}</ul><a href="/devices/{{.Device.ID}}">Refresh status</a></body></html>{{end}}
`))

func newDeviceApplication(s *store.Store, drivers map[string]node.NodeDriver, workers map[string]*reconcile.Worker) http.Handler {
	app := &deviceApplication{store: s, drivers: drivers, workers: workers, csrf: rand.Text()}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.list)
	mux.HandleFunc("GET /devices", app.list)
	mux.HandleFunc("GET /devices/new", app.newForm)
	mux.HandleFunc("POST /devices", app.create)
	mux.HandleFunc("POST /devices/new", app.create)
	mux.HandleFunc("GET /devices/{id}", app.detail)
	mux.HandleFunc("POST /devices/{id}/revoke", app.revoke)
	mux.HandleFunc("GET /api/node", func(w http.ResponseWriter, r *http.Request) {
		nodes, err := s.Nodes(r.Context())
		if err != nil || len(nodes) == 0 {
			http.Error(w, "Node unavailable", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		driver := drivers[nodes[0].ID]
		if driver == nil {
			http.Error(w, "Node driver not configured", 503)
			return
		}
		if err := json.NewEncoder(w).Encode(driver.Status(r.Context())); err != nil {
			log.Print("node response write failed")
		}
	})
	mux.HandleFunc("GET /config-download.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		w.Write([]byte(`document.getElementById('download-config').addEventListener('click',()=>{const t=document.getElementById('client-config');const u=URL.createObjectURL(new Blob([t.value],{type:'text/plain'}));const a=document.createElement('a');a.href=u;a.download=t.dataset.filename;a.click();setTimeout(()=>URL.revokeObjectURL(u),1000);});`))
	})
	protected := http.NewCrossOriginProtection().Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if host != "127.0.0.1" && strings.ToLower(host) != "localhost" {
			http.Error(w, "Local host required", 403)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		protected.ServeHTTP(w, r)
	})
}

func (a *deviceApplication) render(w http.ResponseWriter, page string, v deviceView) {
	v.CSRF = a.csrf
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := devicePages.ExecuteTemplate(w, page, v); err != nil {
		log.Print("device response write failed")
	}
}
func (a *deviceApplication) list(w http.ResponseWriter, r *http.Request) {
	devices, err := a.store.Devices(r.Context())
	if err != nil {
		http.Error(w, "Cannot read devices", 503)
		return
	}
	nodes, err := a.store.Nodes(r.Context())
	if err != nil {
		http.Error(w, "Cannot read nodes", 503)
		return
	}
	statuses := []node.Status{}
	for _, n := range nodes {
		if d := a.drivers[n.ID]; d != nil {
			statuses = append(statuses, d.Status(r.Context()))
		}
	}
	a.render(w, "list", deviceView{Devices: devices, Nodes: nodes, Statuses: statuses})
}
func (a *deviceApplication) newForm(w http.ResponseWriter, r *http.Request) {
	nodes, err := a.store.Nodes(r.Context())
	if err != nil {
		http.Error(w, "Cannot read regions", 503)
		return
	}
	a.render(w, "new", deviceView{Nodes: nodes})
}

// authorizeForm defends localhost state changes from cross-site requests too.
func (a *deviceApplication) authorizeForm(w http.ResponseWriter, r *http.Request) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if r.ParseForm() != nil {
		http.Error(w, "Invalid form", 400)
		return false
	}
	if subtle.ConstantTimeCompare([]byte(r.PostFormValue("csrf")), []byte(a.csrf)) != 1 {
		http.Error(w, "Invalid form token; reload the page", 403)
		return false
	}
	return true
}
func (a *deviceApplication) create(w http.ResponseWriter, r *http.Request) {
	if !a.authorizeForm(w, r) {
		return
	}
	if a.drivers[r.PostFormValue("region")] == nil {
		http.Error(w, "Invalid region", 400)
		return
	}
	d, config, err := a.store.Create(r.Context(), r.PostFormValue("name"), r.PostFormValue("region"), func(n store.Node, address string) (string, string, error) {
		return wireguard.Generate(n.Endpoint, n.PublicKey, address, false)
	})
	if err != nil {
		code := 503
		message := "Device could not be saved; no configuration was issued"
		if errors.Is(err, store.ErrInvalid) || errors.Is(err, store.ErrFull) {
			code = 400
			message = err.Error()
		}
		http.Error(w, message, code)
		return
	}
	// The config exists only in this response; subsequent GETs never reconstruct it.
	w.Header().Set("X-Sismulnet-Device-ID", strconv.FormatInt(d.ID, 10))
	a.render(w, "detail", deviceView{Device: d, Config: config})
	if worker := a.workers[d.NodeID]; worker != nil {
		worker.Wake()
	}
}
func (a *deviceApplication) detail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	d, err := a.store.Device(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Cannot read device", 503)
		return
	}
	history, err := a.store.History(r.Context(), id)
	if err != nil {
		http.Error(w, "Cannot read lifecycle", 503)
		return
	}
	a.render(w, "detail", deviceView{Device: d, History: history, Refresh: d.State == "pending" || d.State == "revoking"})
}
func (a *deviceApplication) revoke(w http.ResponseWriter, r *http.Request) {
	if !a.authorizeForm(w, r) {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	nodeID, state, err := a.store.Revoke(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Cannot request revocation", 503)
		return
	}
	d, err := a.store.Device(r.Context(), id)
	if err != nil {
		http.Error(w, "Revocation saved; refresh device list", 503)
		return
	}
	d.State = state // Confirmed transaction snapshot; the next refresh observes the worker.
	a.render(w, "detail", deviceView{Device: d, Refresh: state == "revoking"})
	if worker := a.workers[nodeID]; worker != nil {
		worker.Wake()
	}
}
