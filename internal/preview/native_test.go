package preview

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestNativePreviewRetainsTheOriginalOriginAndRetiresItsLease(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" || r.URL.Path != "/cp/blueprint" || r.Header.Get("Origin") != "http://"+r.Host ||
			r.Header.Get("Cookie") != "session=one" || r.Header.Get("Proxy-Authorization") != "" {
			t.Errorf("unexpected save request %s %s, headers %v", r.Method, r.URL, r.Header)
		}
		io.WriteString(w, "saved")
	}))
	defer up.Close()
	s := New()
	defer s.Close()
	open := func(session, path string) NativeRoute {
		t.Helper()
		r, err := s.OpenNative(session, up.URL+path)
		if err != nil || r.URL != up.URL+path {
			t.Fatalf("open %s: %v", path, err)
		}
		return r
	}
	page := open("one", "/cp/blueprint?site=de#fields")
	other := open("two", "/cp")
	if open("one", "/again").Token != page.Token || other.Token == page.Token {
		t.Fatal("wrong session storage scope")
	}
	endpoint := "127.0.0.1:" + page.Port
	client := &http.Client{Timeout: time.Second * 3}
	for _, tc := range []struct {
		token, target string
		status        int
	}{
		{other.Token, up.Listener.Addr().String(), 407},
		{page.Token, "127.0.0.1:1", 403},
	} {
		req, _ := http.NewRequest("CONNECT", "http://"+endpoint, nil)
		req.Host = tc.target
		req.SetBasicAuth("lola", tc.token)
		req.Header.Set("Proxy-Authorization", req.Header.Get("Authorization"))
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.status {
			t.Fatalf("got %d, want %d", resp.StatusCode, tc.status)
		}
	}
	conn, err := net.DialTimeout("tcp", endpoint, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(4 * time.Second))
	target, _ := url.Parse(up.URL)
	header, _ := http.NewRequest("CONNECT", up.URL, nil)
	header.SetBasicAuth("lola", page.Token)
	fmt.Fprintf(conn, "CONNECT %s HTTP/1.1\r\nHost: %s\r\nProxy-Authorization: %s\r\n\r\n", target.Host, target.Host, header.Header.Get("Authorization"))
	reader := bufio.NewReader(conn)
	resp, err := http.ReadResponse(reader, header)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("relay handshake: %v", err)
	}
	save, _ := http.NewRequest("PUT", up.URL+"/cp/blueprint", strings.NewReader("unchanged"))
	save.Header.Set("Origin", up.URL)
	save.Header.Set("Cookie", "session=one")
	if err = save.Write(conn); err != nil {
		t.Fatal(err)
	}
	resp, err = http.ReadResponse(reader, save)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil || string(body) != "saved" {
		t.Fatalf("save: %q, %v", body, err)
	}
	s.Retain(func(id, origin string) bool { return id == "two" })
	if s.NativeActive("one", up.URL, page.Token) || !s.NativeActive("two", up.URL, other.Token) {
		t.Fatal("wrong live lease after retirement")
	}
	if _, err = reader.ReadByte(); err != io.EOF {
		t.Fatalf("open relay after retirement: %v", err)
	}
	if open("one", "/again").Token == page.Token {
		t.Fatal("reused retired store")
	}
}
