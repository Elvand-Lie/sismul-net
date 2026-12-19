// Command sismulnet is the SismulNet control plane: the authenticated web
// application and one reconciler per WireGuard node.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"
	_ "time/tzdata"
)

// formatHandshake keeps WireGuard's zero timestamp distinct from a real observation.
func formatHandshake(timestamp int64) string {
	if timestamp == 0 {
		return "never seen"
	}
	return displayTime(time.Unix(timestamp, 0))
}

// displayZone is the users' time zone (Indonesia, WIB). time/tzdata is embedded so
// the server's own zone (UTC on the Tokyo VM) does not matter.
var displayZone = func() *time.Location {
	if loc, err := time.LoadLocation("Asia/Jakarta"); err == nil {
		return loc
	}
	return time.FixedZone("WIB", 7*3600)
}()

func displayTime(t time.Time) string {
	return t.In(displayZone).Format("2006-01-02 15:04:05") + " WIB"
}

func main() {
	configPath := flag.String("config", os.Getenv("SISMULNET_CONFIG"), "external application configuration file")
	endpoint := flag.String("refresh-endpoint", "", "operator-reviewed IPv4 node endpoint; preview unless -apply-endpoint")
	nodeID := flag.String("node", "local-1", "node to update during endpoint recovery")
	applyEndpoint := flag.Bool("apply-endpoint", false, "persist the reviewed endpoint in PostgreSQL and external app config")
	adminEmail := flag.String("create-admin", "", "create or claim the first admin account (password read from stdin)")
	adminName := flag.String("admin-name", "Administrator", "display name for -create-admin")
	resetEmail := flag.String("reset-password", "", "set a new password for an existing account (read from stdin)")
	flag.Parse()
	if *configPath == "" && environmentDatabaseURL() != "" {
		// Hosted mode (Vercel): configuration comes from the environment, never stdin.
		config, err := environmentConfig()
		if err == nil {
			err = runApplication(config, true)
		}
		if err != nil {
			log.Fatal(err)
		}
		return
	}
	if *configPath == "" {
		fmt.Fprintln(os.Stderr, "usage: sismulnet -config <external application.json> [-create-admin EMAIL | -reset-password EMAIL | -refresh-endpoint HOST:51820]")
		os.Exit(2)
	}
	var err error
	switch {
	case *adminEmail != "":
		err = createAdmin(*configPath, *adminEmail, *adminName)
	case *resetEmail != "":
		err = resetPassword(*configPath, *resetEmail)
	case *endpoint != "" || *applyEndpoint:
		err = refreshEndpoint(*configPath, *nodeID, *endpoint, *applyEndpoint)
	default:
		var config ApplicationConfig
		if config, err = loadConfig(*configPath); err == nil {
			err = runApplication(config, false)
		}
	}
	if err != nil {
		log.Fatal(err)
	}
}
