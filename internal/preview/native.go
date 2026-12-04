package preview

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// NativeRoute is issued only to the desktop host. WebKit loads URL as a
// first-party page. The connection for that hostname goes through a private,
// fixed-destination relay so local DNS names retain the loopback dial check.
type NativeRoute struct {
	URL   string `json:"url"`
	Port  string `json:"port"`
	Token string `json:"token"`
}

func (s *Server) OpenNative(session, target string) (NativeRoute, error) {
	u, err := Allowed(target)
	if err != nil {
		return NativeRoute{}, err
	}
	origin := canonicalOrigin(u)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return NativeRoute{}, errors.New("preview: closed")
	}
	key := previewKey{session, origin.String()}
	p := s.native[key]
	if p == nil {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return NativeRoute{}, err
		}
		ctx, cancel := context.WithCancel(context.Background())
		p = &proxy{addr: ln.Addr().String(), listener: ln, token: rand.Text(), cancel: cancel}
		p.srv = &http.Server{Handler: nativeRelay(origin, p.token), ReadHeaderTimeout: 10 * time.Second,
			BaseContext: func(net.Listener) context.Context { return ctx }}
		s.native[key] = p
		go func() { _ = p.srv.Serve(ln) }()
	}
	_, port, _ := net.SplitHostPort(p.addr)
	return NativeRoute{u.String(), port, p.token}, nil
}

// CONNECT carries the original HTTP or TLS exchange, including the browser's
// cookies and the actual Host. The client cannot choose a different endpoint.
func nativeRelay(origin *url.URL, token string) http.Handler {
	port := origin.Port()
	if port == "" {
		if origin.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	target := net.JoinHostPort(origin.Hostname(), port)
	auth := "Basic " + base64.StdEncoding.EncodeToString([]byte("lola:"+token))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Proxy-Authorization")), []byte(auth)) != 1 {
			w.Header().Set("Proxy-Authenticate", `Basic realm="Lola Preview"`)
			w.WriteHeader(http.StatusProxyAuthRequired)
			return
		}
		if r.Method != http.MethodConnect || !strings.EqualFold(r.Host, target) {
			http.Error(w, "unavailable", http.StatusForbidden)
			return
		}
		up, err := upstreamTransport.DialContext(r.Context(), "tcp", target)
		if err != nil {
			http.Error(w, "dev server unavailable", http.StatusBadGateway)
			return
		}
		defer up.Close()
		client, buf, err := http.NewResponseController(w).Hijack()
		if err != nil {
			return
		}
		defer client.Close()
		stop := context.AfterFunc(r.Context(), func() { client.Close(); up.Close() })
		defer stop()
		if _, err := buf.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
			return
		}
		if buf.Flush() != nil {
			return
		}
		done := make(chan struct{})
		go func() {
			defer close(done)
			_, _ = io.Copy(up, buf.Reader)
			if tcp, ok := up.(*net.TCPConn); ok {
				_ = tcp.CloseWrite()
			}
		}()
		_, _ = io.Copy(client, up)
		client.Close()
		up.Close()
		<-done
	})
}

// NativeActive binds credential release to the same live session and server
// generation as the WebKit store. Looking up a retired lease never recreates it.
func (s *Server) NativeActive(session, target, token string) bool {
	u, err := Allowed(target)
	if err != nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.native[previewKey{session, canonicalOrigin(u).String()}]
	return p != nil && subtle.ConstantTimeCompare([]byte(p.token), []byte(token)) == 1
}
