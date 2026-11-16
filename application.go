package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Elvand-Lie/sismul-net/internal/node"
	"github.com/Elvand-Lie/sismul-net/internal/reconcile"
	"github.com/Elvand-Lie/sismul-net/internal/store"
)

// ApplicationConfig lives outside the repository because DatabaseURL is a credential.
type ApplicationConfig struct {
	DatabaseURL string       `json:"database_url"`
	Listen      string       `json:"listen"`
	Nodes       []NodeConfig `json:"nodes"`
}
type NodeConfig struct {
	ID               string `json:"id"`
	Region           string `json:"region"`
	Endpoint         string `json:"endpoint"`
	PublicKey        string `json:"public_key"`
	StatusTarget     string `json:"status_target"`
	StatusConfig     string `json:"status_config"`
	ManagementTarget string `json:"management_target"`
	ManagementConfig string `json:"management_config"`
}

// runApplication keeps the legacy monitor available when no database config is supplied.
func runApplication(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return errors.New("cannot open application configuration")
	}
	defer file.Close()
	var config ApplicationConfig
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if decoder.Decode(&config) != nil {
		return errors.New("invalid application configuration")
	}
	host, _, err := net.SplitHostPort(config.Listen)
	if err != nil || host != "127.0.0.1" || len(config.Nodes) == 0 {
		return errors.New("device application must bind to 127.0.0.1 and configure a node")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	startup, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	database, err := store.Open(startup, config.DatabaseURL)
	if err != nil {
		return err
	}
	defer database.DB.Close()
	if err = database.Migrate(startup); err != nil {
		return errors.New("database migration failed; no destructive recovery attempted")
	}
	drivers := map[string]node.NodeDriver{}
	workers := map[string]*reconcile.Worker{}
	for _, n := range config.Nodes {
		if n.ID == "" || drivers[n.ID] != nil {
			return errors.New("duplicate or empty node identifier")
		}
		if err = database.EnsureNode(startup, store.Node{ID: n.ID, Region: n.Region, Endpoint: n.Endpoint, PublicKey: n.PublicKey}); err != nil {
			return err
		}
		d := node.SSHDriver{Target: n.StatusTarget, ConfigFile: n.StatusConfig, Name: n.ID, Region: n.Region, ManagementTarget: n.ManagementTarget, ManagementConfigFile: n.ManagementConfig}
		drivers[n.ID] = d
		workers[n.ID] = reconcile.New(database, n.ID, d)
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
	app := newDeviceApplication(database, drivers, workers)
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
	err = server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
