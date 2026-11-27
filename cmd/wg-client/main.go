package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/netip"
	"os"

	"github.com/Elvand-Lie/sismul-net/internal/wireguard"
)

func main() {
	endpoint := flag.String("endpoint", "", "reachable Ubuntu node host:51820")
	server := flag.String("server-key", "", "server PUBLIC key")
	address := flag.String("address", "10.8.1.2", "unique client IP")
	subnet := flag.String("subnet", wireguard.DefaultSubnet.String(), "node tunnel subnet (/24)")
	full := flag.Bool("full", false, "route all IPv4 traffic through the Ubuntu node")
	asJSON := flag.Bool("json", false, "emit config and public key as JSON (contains private key)")
	flag.Parse()
	prefix, err := netip.ParsePrefix(*subnet)
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid -subnet")
		os.Exit(1)
	}
	config, public, err := wireguard.Generate(*endpoint, *server, prefix, *address, wireguard.Tunnel{Full: *full})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *asJSON {
		if err := json.NewEncoder(os.Stdout).Encode(map[string]string{"config": config, "public_key": public}); err != nil {
			fmt.Fprintln(os.Stderr, "write client configuration:", err)
			os.Exit(1)
		}
		return
	}
	if _, err := fmt.Fprint(os.Stdout, config); err != nil {
		fmt.Fprintln(os.Stderr, "write client configuration:", err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "Client PUBLIC key:", public)
}
