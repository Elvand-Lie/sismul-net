package main

import (
	"bufio"
	"context"
	"crypto/ecdh"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"github.com/Elvand-Lie/sismul-net/internal/node"
	"github.com/Elvand-Lie/sismul-net/internal/reconcile"
	"github.com/Elvand-Lie/sismul-net/internal/store"
	"github.com/Elvand-Lie/sismul-net/internal/wireguard"
)

// ApplicationConfig lives outside the repository because DatabaseURL is a credential.
type ApplicationConfig struct {
	DatabaseURL string       `json:"database_url"`
	Listen      string       `json:"listen"`
	Nodes       []NodeConfig `json:"nodes"`
	// SecureCookies must be true when a TLS proxy (Caddy) serves the dashboard.
	SecureCookies bool `json:"secure_cookies,omitempty"`
	// AllowedHosts are Host headers accepted besides 127.0.0.1 and localhost.
	AllowedHosts []string `json:"allowed_hosts,omitempty"`
	// TrustedProxies may set X-Forwarded-For; empty means use the TCP peer address.
	TrustedProxies        []string `json:"trusted_proxies,omitempty"`
	ActivityWindowSeconds int      `json:"activity_window_seconds,omitempty"`
	// ReconcileIntervalSeconds is each worker's periodic check (one SSH status call
	// per node). Default 3 for the local demo; remote VPS nodes use 30-60 as proposed.
	ReconcileIntervalSeconds int `json:"reconcile_interval_seconds,omitempty"`
	// TrustedPlatform names a header set by the hosting platform with the client IP.
	TrustedPlatform string `json:"-"`
}
type NodeConfig struct {
	ID        string `json:"id"`
	Region    string `json:"region"`
	Endpoint  string `json:"endpoint"`
	PublicKey string `json:"public_key"`
	Subnet    string `json:"subnet,omitempty"` // default 10.8.1.0/24
	Driver    string `json:"driver,omitempty"` // "ssh" (default) or "fake" for simulation
	// Egress means the node forwards and NATs client traffic to the Internet, so
	// full-tunnel configurations are offered. Only set it after enabling it on the node.
	Egress bool     `json:"egress,omitempty"`
	DNS    []string `json:"dns,omitempty"` // full-tunnel resolvers; default 1.1.1.1, 1.0.0.1
	MTU    int      `json:"mtu,omitempty"` // client MTU; default 1380
	// Latitude and Longitude place the node on the dashboard map (display only).
	Latitude         *float64 `json:"latitude,omitempty"`
	Longitude        *float64 `json:"longitude,omitempty"`
	StatusTarget     string   `json:"status_target"`
	StatusConfig     string   `json:"status_config"`
	ManagementTarget string   `json:"management_target"`
	ManagementConfig string   `json:"management_config"`
}

// loadConfig never echoes file contents, because the file holds the database password.
func loadConfig(path string) (ApplicationConfig, error) {
	var config ApplicationConfig
	file, err := os.Open(path)
	if err != nil {
		return config, errors.New("cannot open application configuration")
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if decoder.Decode(&config) != nil {
		return config, errors.New("invalid application configuration")
	}
	for i := range config.Nodes {
		if config.Nodes[i].Subnet == "" {
			config.Nodes[i].Subnet = wireguard.DefaultSubnet.String()
		}
	}
	return config, nil
}

// environmentDatabaseURL returns the PostgreSQL URL supplied by a hosting platform
// (Vercel with the Neon integration sets DATABASE_URL and POSTGRES_URL).
func environmentDatabaseURL() string {
	if url := os.Getenv("DATABASE_URL"); url != "" {
		return url
	}
	return os.Getenv("POSTGRES_URL")
}

// environmentConfig builds the hosted demonstration: three simulated regions on the
// FakeDriver, so no real node or SSH credential is reachable from the cloud.
func environmentConfig() (ApplicationConfig, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	config := ApplicationConfig{
		DatabaseURL:   environmentDatabaseURL(),
		Listen:        ":" + port,
		SecureCookies: true,
		// Vercel's edge overwrites X-Real-IP with the connecting client's address, so
		// it cannot be spoofed; X-Forwarded-For is not trusted from anyone.
		TrustedPlatform: "X-Real-IP",
	}
	for _, name := range []string{"VERCEL_URL", "VERCEL_BRANCH_URL", "VERCEL_PROJECT_PRODUCTION_URL"} {
		if host := os.Getenv(name); host != "" {
			config.AllowedHosts = append(config.AllowedHosts, host)
		}
	}
	config.AllowedHosts = append(config.AllowedHosts, "sismul-net.vercel.app")
	for _, host := range strings.Split(os.Getenv("SISMULNET_ALLOWED_HOSTS"), ",") {
		if host = strings.TrimSpace(host); host != "" {
			config.AllowedHosts = append(config.AllowedHosts, host)
		}
	}
	if value := os.Getenv("SISMULNET_ACTIVITY_WINDOW_SECONDS"); value != "" {
		seconds, err := strconv.Atoi(value)
		if err != nil || seconds <= 0 {
			return config, errors.New("SISMULNET_ACTIVITY_WINDOW_SECONDS must be a positive integer")
		}
		config.ActivityWindowSeconds = seconds
	}
	regions := []struct {
		id, region, subnet string
		lat, lon           float64
	}{
		{"sg-1", "Singapore", "10.8.1.0/24", 1.35, 103.82},
		{"fra-1", "Frankfurt", "10.8.2.0/24", 50.11, 8.68},
		{"iad-1", "Virginia", "10.8.3.0/24", 38.95, -77.45},
	}
	for _, r := range regions {
		config.Nodes = append(config.Nodes, NodeConfig{
			ID: r.id, Region: r.region, Subnet: r.subnet, Driver: "fake", Egress: true,
			Endpoint:  r.id + ".sismulnet.invalid:51820",
			PublicKey: simulatedPublicKey(r.id),
			Latitude:  &r.lat, Longitude: &r.lon,
		})
	}
	return config, nil
}

// simulatedPublicKey derives a stable, valid WireGuard public key for a simulated
// node. It must not change between cold starts, because EnsureNode compares it with
// the stored node. No one holds the private key, so generated tunnels never connect.
func simulatedPublicKey(id string) string {
	seed := sha256.Sum256([]byte("sismulnet simulated node " + id))
	key, err := ecdh.X25519().NewPrivateKey(seed[:])
	if err != nil {
		panic(err) // any 32-byte input is a valid X25519 private key
	}
	return base64.StdEncoding.EncodeToString(key.PublicKey().Bytes())
}

// bootstrapAdminFromEnvironment creates the first admin on a hosted deployment, where
// no terminal is available. An existing account is left unchanged.
func bootstrapAdminFromEnvironment(ctx context.Context, database *store.Store) error {
	email, password := os.Getenv("SISMULNET_ADMIN_EMAIL"), os.Getenv("SISMULNET_ADMIN_PASSWORD")
	if email == "" || password == "" {
		return nil
	}
	name := os.Getenv("SISMULNET_ADMIN_NAME")
	if name == "" {
		name = "Administrator"
	}
	user, err := database.BootstrapAdmin(ctx, email, name, password)
	switch {
	case errors.Is(err, store.ErrDuplicateEmail):
		return nil
	case errors.Is(err, store.ErrAccount):
		return errors.New("SISMULNET_ADMIN_EMAIL or SISMULNET_ADMIN_PASSWORD (10-72 bytes) is invalid")
	case err != nil:
		return err
	}
	log.Printf("admin account created from environment: %s (user %d)", user.Email, user.ID)
	return nil
}

// openDatabase connects and applies pending migrations before anything else runs.
func openDatabase(ctx context.Context, config ApplicationConfig) (*store.Store, error) {
	database, err := store.Open(ctx, config.DatabaseURL)
	if err != nil {
		return nil, err
	}
	if err = database.Migrate(ctx); err != nil {
		database.DB.Close()
		log.Printf("migration: %v", err)
		return nil, errors.New("database migration failed; no destructive recovery attempted")
	}
	return database, nil
}

// runApplication starts the authenticated control plane and one reconciler per node.
// hosted is true only for the environment configuration, where the platform's TLS
// proxy is the sole route to the listener, so binding all interfaces is expected.
func runApplication(config ApplicationConfig, hosted bool) error {
	host, _, err := net.SplitHostPort(config.Listen)
	if err != nil || (host != "127.0.0.1" && !hosted) || len(config.Nodes) == 0 {
		// Remote users reach the app through a TLS reverse proxy, never directly.
		return errors.New("device application must bind to 127.0.0.1 and configure a node")
	}
	if config.ActivityWindowSeconds > 0 {
		store.ActivityWindow = time.Duration(config.ActivityWindowSeconds) * time.Second
	}
	if config.ReconcileIntervalSeconds > 0 {
		// Two intervals, so a peer seen on the last cycle never flickers to stale.
		store.ObservationWindow = max(store.ObservationWindow, 2*time.Duration(config.ReconcileIntervalSeconds)*time.Second)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	startup, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	database, err := openDatabase(startup, config)
	if err != nil {
		return err
	}
	defer database.DB.Close()
	if err = bootstrapAdminFromEnvironment(startup, database); err != nil {
		return err
	}
	drivers := map[string]node.NodeDriver{}
	workers := map[string]*reconcile.Worker{}
	settings := map[string]regionSettings{}
	for _, n := range config.Nodes {
		if n.ID == "" || drivers[n.ID] != nil {
			return errors.New("duplicate or empty node identifier")
		}
		subnet, err := netip.ParsePrefix(n.Subnet)
		if err != nil || !wireguard.ValidSubnet(subnet) {
			return fmt.Errorf("node %s: subnet must be a 10.8.x.0/24 network", n.ID)
		}
		if err = database.EnsureNode(startup, store.Node{ID: n.ID, Region: n.Region, Endpoint: n.Endpoint, PublicKey: n.PublicKey, Subnet: subnet.String()}); err != nil {
			return err
		}
		var d node.NodeDriver
		switch n.Driver {
		case "", "ssh":
			d = node.SSHDriver{Target: n.StatusTarget, ConfigFile: n.StatusConfig, Name: n.ID, Region: n.Region, ManagementTarget: n.ManagementTarget, ManagementConfigFile: n.ManagementConfig, Subnet: subnet}
		case "fake":
			// Simulation for development and UI demonstrations; never a real node.
			d = node.NewFakeDriver(n.ID, n.Region, n.PublicKey)
			log.Printf("node %s uses the simulated FakeDriver", n.ID)
		default:
			return fmt.Errorf("node %s: unknown driver", n.ID)
		}
		if err = (wireguard.Tunnel{DNS: n.DNS, MTU: n.MTU}).Validate(); err != nil {
			return fmt.Errorf("node %s: %v", n.ID, err)
		}
		region := regionSettings{Simulated: n.Driver == "fake", Egress: n.Egress, DNS: n.DNS, MTU: n.MTU}
		if (n.Latitude == nil) != (n.Longitude == nil) {
			return fmt.Errorf("node %s: set both latitude and longitude, or neither", n.ID)
		}
		if n.Latitude != nil {
			if !(*n.Latitude >= -90 && *n.Latitude <= 90 && *n.Longitude >= -180 && *n.Longitude <= 180) { // also rejects NaN
				return fmt.Errorf("node %s: latitude or longitude out of range", n.ID)
			}
			region.Located, region.Latitude, region.Longitude = true, *n.Latitude, *n.Longitude
		}
		settings[n.ID] = region
		drivers[n.ID] = d
		worker := reconcile.New(database, n.ID, d)
		worker.Interval = time.Duration(config.ReconcileIntervalSeconds) * time.Second
		workers[n.ID] = worker
	}
	records, err := database.Nodes(startup)
	if err != nil {
		return err
	}
	for _, record := range records {
		if drivers[record.ID] == nil {
			return errors.New("enabled database node has no configured driver")
		}
	}
	app, err := newWebApplication(database, drivers, workers, webOptions{
		SecureCookies:   config.SecureCookies,
		AllowedHosts:    config.AllowedHosts,
		TrustedProxies:  config.TrustedProxies,
		TrustedPlatform: config.TrustedPlatform,
		Regions:         settings,
	})
	if err != nil {
		return err
	}
	for _, worker := range workers {
		go worker.Run(ctx)
	}
	server := &http.Server{Addr: config.Listen, Handler: app, ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(shutdown)
	}()
	log.Printf("SismulNet control plane at http://%s", config.Listen)
	err = server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// createAdmin gives the first operator a login. The password is read from the
// terminal without echo (or one line of stdin) and never appears in arguments.
func createAdmin(path, email, name string) error {
	config, err := loadConfig(path)
	if err != nil {
		return err
	}
	password, err := readPassword()
	if err != nil {
		return err
	}
	if !store.ValidPassword(password) {
		return errors.New("password must be 10 to 72 bytes")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	database, err := openDatabase(ctx, config)
	if err != nil {
		return err
	}
	defer database.DB.Close()
	user, err := database.BootstrapAdmin(ctx, email, name, password)
	if err != nil {
		return err
	}
	fmt.Printf("Admin account ready: %s (user %d)\n", user.Email, user.ID)
	return nil
}

// resetPassword sets a new password for an existing account from the command line,
// for example when the only administrator has lost theirs. It ends all sessions.
func resetPassword(path, email string) error {
	config, err := loadConfig(path)
	if err != nil {
		return err
	}
	password, err := readPassword()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	database, err := openDatabase(ctx, config)
	if err != nil {
		return err
	}
	defer database.DB.Close()
	if err = database.ResetPassword(ctx, email, password); err != nil {
		return err
	}
	fmt.Printf("Password reset for %s; all of its sessions were ended.\n", email)
	return nil
}

func readPassword() (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && line == "" {
			return "", errors.New("provide the admin password on stdin")
		}
		// PowerShell can prefix piped text with a UTF-8 byte order mark.
		return strings.TrimPrefix(strings.TrimRight(line, "\r\n"), string(rune(0xFEFF))), nil
	}
	fmt.Fprint(os.Stderr, "Admin password (10-72 characters): ")
	first, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	fmt.Fprint(os.Stderr, "Repeat password: ")
	second, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	if string(first) != string(second) {
		return "", errors.New("passwords do not match")
	}
	return string(first), nil
}
