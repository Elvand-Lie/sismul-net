// Command sismulnet is the SismulNet control plane: the authenticated web
// application and one reconciler per WireGuard node.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"
)

// formatHandshake keeps WireGuard's zero timestamp distinct from a real observation.
func formatHandshake(timestamp int64) string {
	if timestamp == 0 {
		return "never seen"
	}
	return time.Unix(timestamp, 0).UTC().Format(time.RFC3339)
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
		err = runApplication(*configPath)
	}
	if err != nil {
		log.Fatal(err)
	}
}
