//go:build windows

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

// tunnelName is the WireGuard tunnel this app owns. WireGuard for Windows names the
// service after the config file: WireGuardTunnel$sismulnet.
const tunnelName = "sismulnet"

// wireguard drives the official WireGuard for Windows: it installs our config as a
// tunnel service, removes it, and reads handshake and transfer counters with wg.exe.
type wireguard interface {
	Installed() bool
	Up(configPath string) error
	Down() error
	Running() bool
	// Stats returns the newest handshake (zero if none) and the bytes received and sent.
	Stats() (handshake time.Time, rx, tx int64, err error)
}

type wgWindows struct{ dir string }

func newWireGuard() *wgWindows {
	dir := filepath.Join(os.Getenv("ProgramFiles"), "WireGuard")
	return &wgWindows{dir: dir}
}

func (w *wgWindows) Installed() bool {
	_, err := os.Stat(filepath.Join(w.dir, "wireguard.exe"))
	return err == nil
}

func (w *wgWindows) run(name string, args ...string) ([]byte, error) {
	cmd := exec.Command(filepath.Join(w.dir, name), args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	if err != nil && out.Len() > 0 {
		err = fmt.Errorf("%s: %s", name, strings.TrimSpace(out.String()))
	}
	return out.Bytes(), err
}

func (w *wgWindows) Up(configPath string) error {
	if _, err := w.run("wireguard.exe", "/installtunnelservice", configPath); err != nil {
		return err
	}
	// The service starts asynchronously; wait until it reports running.
	for i := 0; i < 40; i++ {
		if w.Running() {
			return nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	return fmt.Errorf("layanan tunnel WireGuard tidak berjalan")
}

func (w *wgWindows) Down() error {
	if !w.exists() {
		return nil
	}
	_, err := w.run("wireguard.exe", "/uninstalltunnelservice", tunnelName)
	for i := 0; i < 40 && w.exists(); i++ {
		time.Sleep(250 * time.Millisecond)
	}
	return err
}

func (w *wgWindows) service() (*mgr.Mgr, *mgr.Service, error) {
	m, err := mgr.Connect()
	if err != nil {
		return nil, nil, err
	}
	s, err := m.OpenService("WireGuardTunnel$" + tunnelName)
	if err != nil {
		m.Disconnect()
		return nil, nil, err
	}
	return m, s, nil
}

func (w *wgWindows) exists() bool {
	m, s, err := w.service()
	if err != nil {
		return false
	}
	s.Close()
	m.Disconnect()
	return true
}

func (w *wgWindows) Running() bool {
	m, s, err := w.service()
	if err != nil {
		return false
	}
	defer m.Disconnect()
	defer s.Close()
	st, err := s.Query()
	return err == nil && st.State == svc.Running
}

func (w *wgWindows) Stats() (time.Time, int64, int64, error) {
	out, err := w.run("wg.exe", "show", tunnelName, "dump")
	if err != nil {
		return time.Time{}, 0, 0, err
	}
	return parseDump(out)
}

// parseDump reads `wg show <if> dump`: the first line is the interface, every other
// line a peer: key, psk, endpoint, allowed-ips, latest-handshake, rx, tx, keepalive.
func parseDump(out []byte) (time.Time, int64, int64, error) {
	var newest int64
	var rx, tx int64
	sc := bufio.NewScanner(bytes.NewReader(out))
	first := true
	for sc.Scan() {
		if first {
			first = false
			continue
		}
		f := strings.Split(sc.Text(), "\t")
		if len(f) < 7 {
			continue
		}
		hs, _ := strconv.ParseInt(f[4], 10, 64)
		r, _ := strconv.ParseInt(f[5], 10, 64)
		t, _ := strconv.ParseInt(f[6], 10, 64)
		if hs > newest {
			newest = hs
		}
		rx += r
		tx += t
	}
	if newest == 0 {
		return time.Time{}, rx, tx, nil
	}
	return time.Unix(newest, 0), rx, tx, nil
}
