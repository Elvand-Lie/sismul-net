// db-init creates dedicated databases without changing PostgreSQL authentication.
package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/Elvand-Lie/sismul-net/internal/node"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	if err := initialize(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func initialize() error {
	output := flag.String("output", "", "external application JSON file (protect its directory first)")
	endpoint := flag.String("endpoint", "", "actual node host:51820")
	flag.Parse()
	if *output == "" || *endpoint == "" {
		return fmt.Errorf("output and actual endpoint are required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	adminDSN := os.Getenv("SISMULNET_ADMIN_DSN")
	if adminDSN == "" {
		adminDSN = "postgres://postgres@127.0.0.1:5432/postgres?sslmode=disable"
	}
	db, err := sql.Open("pgx", adminDSN)
	if err != nil {
		return fmt.Errorf("invalid admin connection")
	}
	defer db.Close()
	if db.PingContext(ctx) != nil {
		return fmt.Errorf("admin database connection failed; use an external credential source")
	}
	var roleExists bool
	if err = db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname='sismulnet_app')`).Scan(&roleExists); err != nil {
		return fmt.Errorf("cannot inspect application role")
	}
	existing, readErr := os.ReadFile(*output)
	if readErr == nil {
		if !roleExists {
			return fmt.Errorf("configuration exists without its role; inspect before recovery")
		}
		var value map[string]any
		if json.Unmarshal(existing, &value) != nil {
			return fmt.Errorf("existing configuration is invalid; preserved")
		}
		for _, name := range []string{"sismulnet", "sismulnet_test"} {
			var owner string
			if err = db.QueryRowContext(ctx, `SELECT pg_get_userbyid(datdba) FROM pg_database WHERE datname=$1`, name).Scan(&owner); err != nil || owner != "sismulnet_app" {
				return fmt.Errorf("existing database ownership/incomplete bootstrap requires review")
			}
		}
		fmt.Println("Existing configuration, role and databases preserved.")
		return nil
	}
	if !os.IsNotExist(readErr) || roleExists {
		return fmt.Errorf("existing role/configuration requires manual review")
	}
	for _, name := range []string{"sismulnet", "sismulnet_test"} {
		var exists bool
		if err = db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname=$1)`, name).Scan(&exists); err != nil || exists {
			return fmt.Errorf("database already exists or cannot be inspected; no changes made")
		}
	}
	random := make([]byte, 32)
	if _, err = rand.Read(random); err != nil {
		return err
	}
	password := hex.EncodeToString(random)
	var statement string
	// DDL cannot bind PASSWORD directly; PostgreSQL quotes the bound value with %L.
	if err = db.QueryRowContext(ctx, `SELECT format('CREATE ROLE sismulnet_app LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION PASSWORD %L',$1::text)`, password).Scan(&statement); err != nil {
		return fmt.Errorf("cannot prepare application role")
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	sshConfig := filepath.Join(cache, "SismulNet", "ssh", "config")
	status := (node.SSHDriver{Target: "sismul-local-status", ConfigFile: sshConfig}).Status(ctx)
	if status.State != "operational" {
		return fmt.Errorf("verified node is not reachable; no database changes made")
	}
	dsn := (&url.URL{Scheme: "postgres", User: url.UserPassword("sismulnet_app", password), Host: "127.0.0.1:5432", Path: "/sismulnet", RawQuery: "sslmode=disable"}).String()
	config := map[string]any{"database_url": dsn, "listen": "127.0.0.1:8081", "nodes": []any{map[string]any{"id": "local-1", "region": "Local WSL2 prototype", "endpoint": *endpoint, "public_key": status.PublicKey, "status_target": "sismul-local-status", "status_config": sshConfig, "management_target": "", "management_config": ""}}}
	encoded, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.OpenFile(*output, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("cannot create protected external configuration")
	}
	_, err = file.Write(encoded)
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		return fmt.Errorf("cannot save configuration; no database changes made")
	}
	if _, err = db.ExecContext(ctx, statement); err != nil {
		return fmt.Errorf("role creation failed; external configuration retained for recovery")
	}
	for _, name := range []string{"sismulnet", "sismulnet_test"} {
		// Both identifiers are fixed constants, never request input.
		if _, err = db.ExecContext(ctx, `CREATE DATABASE `+name+` OWNER sismulnet_app`); err != nil {
			return fmt.Errorf("database creation failed; preserve external configuration and inspect")
		}
	}
	fmt.Println("Created dedicated application/test databases and least-privilege role. Credentials saved only in external configuration.")
	return nil
}
