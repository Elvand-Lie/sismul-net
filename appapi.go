package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Elvand-Lie/sismul-net/internal/store"
)

// The Android app signs in through the normal login form (it keeps the session
// cookie) and then uses these two JSON endpoints. Both sit behind requireSession
// and checkCSRF: the app sends the token from /api/app/session as X-CSRF-Token.

type appRegion struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	State     string   `json:"state"`
	Accepting bool     `json:"accepting"`
	Simulated bool     `json:"simulated"`
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
}

func (a *webApp) appSession(c *gin.Context) {
	s := a.session(c)
	regions, err := a.regions(c)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "unavailable"})
		return
	}
	list := []appRegion{}
	for _, r := range regions {
		item := appRegion{ID: r.Node.ID, Name: r.Node.Region, State: r.Status.State, Accepting: r.Node.Accepting, Simulated: r.Settings.Simulated}
		if r.Settings.Located {
			lat, lon := r.Settings.Latitude, r.Settings.Longitude
			item.Latitude, item.Longitude = &lat, &lon
		}
		list = append(list, item)
	}
	c.JSON(http.StatusOK, gin.H{"email": s.User.Email, "name": s.User.DisplayName, "csrf": s.CSRF, "regions": list})
}

func (a *webApp) appCreateDevice(c *gin.Context) {
	var body struct {
		Region string `json:"region"`
		Name   string `json:"name"`
		Kind   string `json:"kind"` // optional: "desktop" from the Windows app; default "phone"
	}
	if err := json.NewDecoder(c.Request.Body).Decode(&body); err != nil || a.drivers[body.Region] == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_region"})
		return
	}
	if body.Kind == "" {
		body.Kind = "phone"
	}
	s := a.session(c)
	tunnel := a.tunnel(body.Region, true)
	request := store.NewDevice{OwnerID: s.User.ID, Name: strings.TrimSpace(body.Name), Kind: body.Kind, NodeID: body.Region, FullTunnel: tunnel.Full}
	d, config, err := a.store.Create(c.Request.Context(), request, generator(tunnel))
	switch {
	case errors.Is(err, store.ErrInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_name"})
	case errors.Is(err, store.ErrClosed):
		c.JSON(http.StatusConflict, gin.H{"error": "region_closed"})
	case errors.Is(err, store.ErrFull):
		c.JSON(http.StatusConflict, gin.H{"error": "region_full"})
	case err != nil:
		log.Printf("app create device: %v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "unavailable"})
	default:
		a.wake(d.NodeID)
		c.JSON(http.StatusCreated, gin.H{"id": d.ID, "region": d.NodeID, "region_name": d.Region, "address": d.Address, "config": config})
	}
}
