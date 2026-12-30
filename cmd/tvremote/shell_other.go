//go:build !darwin && !windows

package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

// runShell on Linux (dev only — not a shipping target): block until the user
// stops the process. When launched from the desktop entry (which sets
// TINYPLAY_OPEN_BROWSER=1), also open the local intro/QR page in the default
// browser. The page is deliberately loopback-only (it exposes the pairing QR
// and consent controls), so build the URL with 127.0.0.1 rather than the LAN
// address passed to the phone.
func runShell(localURL string, httpSrv *http.Server) {
	_ = httpSrv
	if os.Getenv("TINYPLAY_OPEN_BROWSER") == "1" {
		go openDesktopPageInBrowser(localURL)
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}

func openDesktopPageInBrowser(localURL string) {
	desktopURL, err := loopbackDesktopURL(localURL)
	if err != nil {
		log.Printf("cannot derive desktop URL: %v", err)
		return
	}
	// The HTTP goroutine is started just before runShell; wait briefly so the
	// browser's first request does not race the listener.
	addr := desktopURL.Host
	for i := 0; i < 50; i++ {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err == nil {
			conn.Close()
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err := exec.Command("xdg-open", desktopURL.String()).Start(); err != nil {
		log.Printf("failed to open %s in browser: %v", desktopURL, err)
		return
	}
	log.Printf("opened desktop page in browser: %s", desktopURL)
}

func loopbackDesktopURL(localURL string) (*url.URL, error) {
	u, err := url.Parse(localURL)
	if err != nil {
		return nil, err
	}
	if u.Port() == "" {
		return nil, fmt.Errorf("missing port in %q", localURL)
	}
	u.Scheme = "http"
	u.Host = net.JoinHostPort("127.0.0.1", u.Port())
	u.Path = "/desktop"
	u.RawQuery = ""
	u.Fragment = ""
	return u, nil
}
