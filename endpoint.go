package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"time"

	"github.com/Elvand-Lie/sismul-net/internal/node"
	"github.com/Elvand-Lie/sismul-net/internal/store"
)

// refreshEndpoint repairs public metadata only, after the original tunnel is restored.
// It never edits a client configuration, key, route, or WireGuard interface.
func refreshEndpoint(path, nodeID, endpoint string, apply bool) error {
	host, port, err := net.SplitHostPort(endpoint)
	ip, parseErr := netip.ParseAddr(host)
	if err != nil || parseErr != nil || !ip.Is4() || !ip.IsGlobalUnicast() || port != "51820" {
		return errors.New("recovery requires the observed IPv4 address followed by :51820")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return errors.New("cannot read external application config")
	}
	var config ApplicationConfig
	if json.Unmarshal(raw, &config) != nil {
		return errors.New("invalid application config")
	}
	index := -1
	for i, n := range config.Nodes {
		if n.ID == nodeID {
			if index != -1 {
				return errors.New("duplicate node identifier")
			}
			index = i
		}
	}
	if index == -1 {
		return errors.New("node not found in external configuration")
	}
	n := config.Nodes[index]
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	observed := (node.SSHDriver{Target: n.StatusTarget, ConfigFile: n.StatusConfig}).Status(ctx)
	if !observed.Observed || observed.State != "operational" || observed.PublicKey != n.PublicKey {
		return errors.New("restore the original tunnel and verify the pinned status identity first")
	}
	s, err := store.Open(ctx, config.DatabaseURL)
	if err != nil {
		return err
	}
	defer s.DB.Close()
	fmt.Printf("Node %s: config endpoint %s; proposed endpoint %s; server identity verified\n", nodeID, n.Endpoint, endpoint)
	if !apply {
		fmt.Println("Preview only. After review, use -apply-endpoint. No keys or network settings will change.")
		return nil
	}
	if err = s.UpdateEndpoint(ctx, n.ID, n.PublicKey, n.Endpoint, endpoint); err != nil {
		return err
	}
	latest, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(raw, latest) {
		return errors.New("database endpoint updated; external config changed concurrently; inspect and rerun")
	}
	// SQL is committed first. If file replacement fails, rerunning accepts the already
	// updated SQL endpoint and completes the file repair without resetting anything.
	var document map[string]json.RawMessage
	if json.Unmarshal(raw, &document) != nil {
		return errors.New("database endpoint updated; rerun to repair external configuration")
	}
	var nodes []map[string]json.RawMessage
	if json.Unmarshal(document["nodes"], &nodes) != nil {
		return errors.New("database endpoint updated; rerun to repair external configuration")
	}
	nodes[index]["endpoint"], _ = json.Marshal(endpoint)
	document["nodes"], _ = json.Marshal(nodes)
	encoded, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return errors.New("database endpoint updated; cannot encode external configuration")
	}
	if err = replaceConfig(path, encoded); err != nil {
		return errors.New("database endpoint updated; rerun to repair external configuration; original file preserved")
	}
	fmt.Println("Database and external app endpoint updated. Existing client configs still require their endpoint-only repair.")
	return nil
}

// replaceConfig inherits the protected external directory's ACL on Windows.
func replaceConfig(path string, contents []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".endpoint-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(contents)
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}
