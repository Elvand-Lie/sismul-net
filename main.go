package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Elvand-Lie/sismul-net/internal/node"
)

// formatHandshake keeps WireGuard's zero timestamp distinct from a real observation.
func formatHandshake(timestamp int64) string {
	if timestamp == 0 {
		return "never seen"
	}
	return time.Unix(timestamp, 0).UTC().Format(time.RFC3339)
}

var dashboard = template.Must(template.New("home").Funcs(template.FuncMap{
	"handshakeTime": formatHandshake,
}).Parse(`<!doctype html><html><head><title>SismulNet</title></head><body>
<h1>SismulNet</h1><p>Node: {{.Name}} | Region: {{.Region}}</p><p>Status: <strong>{{.State}}</strong></p><p>{{.Detail}}</p>
<p>Checked: {{.CheckedAt}}</p>
{{if .Observed}}
<p>WireGuard interface wg0 up: {{.InterfaceUp}} | Service active: {{.ServiceActive}}</p>
<p>Peer count: {{.PeerCount}} | Latest handshake: {{handshakeTime .LatestHandshake}}</p>
<p>Public key: {{.PublicKey}} | UDP port: {{.ListenPort}}</p>
<table border="1"><tr><th>Peer public key</th><th>Activity</th><th>Latest handshake (UTC)</th><th>Received bytes</th><th>Sent bytes</th></tr>
{{range .Peers}}<tr><td>{{.PublicKey}}</td><td>{{.Activity}}</td><td>{{handshakeTime .LatestHandshake}}</td><td>{{.ReceiveBytes}}</td><td>{{.TransmitBytes}}</td></tr>{{else}}<tr><td colspan="5">No observed peers</td></tr>{{end}}</table>
{{else}}<p>Interface status, peer count and latest handshake: not observed.</p>{{end}}
<p><a href="/">Refresh status</a> | <a href="/api/node">JSON status</a> | <a href="/devices/new">Add Device</a></p>
<p>Generate a configuration with scripts/windows/New-Client.ps1, then provision its public key on the Ubuntu node. This local demo does not store devices.</p></body></html>`))

// handler serves observed node status and the existing device preview form.
func handler(driver node.NodeDriver) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if err := dashboard.Execute(w, driver.Status(r.Context())); err != nil {
			log.Print(err)
		}
	})
	mux.HandleFunc("GET /api/node", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if err := json.NewEncoder(w).Encode(driver.Status(r.Context())); err != nil {
			log.Printf("write node status: %v", err)
		}
	})
	mux.HandleFunc("GET /devices/new", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<h1>Add Device</h1><p>This form previews a device only. Use the configuration generator to create a real WireGuard peer.</p><form method="POST" action="/devices/new"><input name="name" placeholder="Device name" required maxlength="100"><select name="region"><option value="local-1">Self-hosted Ubuntu</option></select><button>Preview Device</button></form>`)
	})
	mux.HandleFunc("POST /devices/new", previewDevice)
	return mux
}

// previewDevice validates the form without creating or applying a WireGuard peer.
func previewDevice(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid device form", http.StatusBadRequest)
		return
	}
	name := r.FormValue("name")
	region := r.FormValue("region")
	if name == "" || len(name) > 100 || region != "local-1" {
		http.Error(w, "Invalid device", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "Device: %s, Region: %s\nPreview only; no peer has been provisioned.\n", name, region)
}

func main() {
	configPath := flag.String("config", os.Getenv("SISMULNET_CONFIG"), "external application configuration file")
	endpoint := flag.String("refresh-endpoint", "", "operator-reviewed IPv4 node endpoint; preview unless -apply-endpoint")
	nodeID := flag.String("node", "local-1", "node to update during endpoint recovery")
	applyEndpoint := flag.Bool("apply-endpoint", false, "persist the reviewed endpoint in PostgreSQL and external app config")
	adminEmail := flag.String("create-admin", "", "create or claim the first admin account (password read from stdin)")
	adminName := flag.String("admin-name", "Administrator", "display name for -create-admin")
	flag.Parse()
	if *adminEmail != "" {
		if err := createAdmin(*configPath, *adminEmail, *adminName); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *endpoint != "" || *applyEndpoint {
		if err := refreshEndpoint(*configPath, *nodeID, *endpoint, *applyEndpoint); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *configPath != "" {
		if err := runApplication(*configPath); err != nil {
			log.Fatal(err)
		}
		return
	}
	driver := node.SSHDriver{
		Target:     os.Getenv("SISMULNET_SSH_TARGET"),
		ConfigFile: os.Getenv("SISMULNET_SSH_CONFIG"),
		Name:       os.Getenv("SISMULNET_NODE_NAME"),
		Region:     os.Getenv("SISMULNET_NODE_REGION"),
	}
	server := &http.Server{
		// This demo has no authentication; keep it on the Windows loopback interface.
		Addr:              "127.0.0.1:8080",
		Handler:           handler(driver),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Print("Server running at http://127.0.0.1:8080")
	log.Fatal(server.ListenAndServe())
}
