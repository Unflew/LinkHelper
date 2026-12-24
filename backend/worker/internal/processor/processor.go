package processor

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	xhtml "golang.org/x/net/html"
)

var blocked = func() []netip.Prefix {
	var result []netip.Prefix
	for _, s := range []string{"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16", "172.16.0.0/12", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "192.168.0.0/16", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "224.0.0.0/4", "240.0.0.0/4", "2001:db8::/32", "2001::/23", "2002::/16", "3fff::/20"} {
		result = append(result, netip.MustParsePrefix(s))
	}
	return result
}()

func publicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsValid() || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
		return false
	}
	if ip.Is6() && !netip.MustParsePrefix("2000::/3").Contains(ip) {
		return false
	}
	for _, p := range blocked {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}
func safeURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return errors.New("invalid URL")
	}
	return nil
}
func dialPublic(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil || len(ips) == 0 {
		return nil, fmt.Errorf("DNS lookup failed: %w", err)
	}
	for _, ip := range ips {
		if !publicIP(ip) {
			return nil, errors.New("non-public address")
		}
	}
	var last error
	for _, ip := range ips {
		conn, err := (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err != nil {
			last = err
			continue
		}
		remote, err := netip.ParseAddrPort(conn.RemoteAddr().String())
		if err != nil || remote.Addr().Unmap() != ip.Unmap() || !publicIP(remote.Addr()) {
			conn.Close()
			return nil, errors.New("unexpected peer")
		}
		return conn, nil
	}
	return nil, last
}
func Fetch(ctx context.Context, raw string) (string, string, error) {
	if err := safeURL(raw); err != nil {
		return "", "", err
	}
	transport := &http.Transport{Proxy: nil, DialContext: dialPublic, TLSHandshakeTimeout: 10 * time.Second, ResponseHeaderTimeout: 15 * time.Second, DisableKeepAlives: true}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 30 * time.Second, CheckRedirect: checkRedirect}
	return fetchWithClient(ctx, raw, client)
}
func checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 5 {
		return errors.New("too many redirects")
	}
	return safeURL(req.URL.String())
}
func fetchWithClient(ctx context.Context, raw string, client *http.Client) (string, string, error) {
	if err := safeURL(raw); err != nil {
		return "", "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", "LinkHelper/1.0")
	res, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", "", fmt.Errorf("HTTP %d", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 5*1024*1024+1))
	if err != nil {
		return "", "", err
	}
	if len(data) > 5*1024*1024 {
		return "", "", errors.New("page too large")
	}
	return extract(strings.NewReader(string(data)))
}
func extract(input io.Reader) (string, string, error) {
	root, err := xhtml.Parse(input)
	if err != nil {
		return "", "", err
	}
	var article, mainNode, body, h1, pageTitle *xhtml.Node
	var find func(*xhtml.Node)
	find = func(n *xhtml.Node) {
		if n.Type == xhtml.ElementNode {
			switch n.Data {
			case "article":
				if article == nil {
					article = n
				}
			case "main":
				if mainNode == nil {
					mainNode = n
				}
			case "body":
				body = n
			case "h1":
				if h1 == nil {
					h1 = n
				}
			case "title":
				if pageTitle == nil {
					pageTitle = n
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			find(c)
		}
	}
	find(root)
	var text func(*xhtml.Node) string
	text = func(n *xhtml.Node) string {
		if n == nil {
			return ""
		}
		if n.Type == xhtml.TextNode {
			return n.Data
		}
		var b strings.Builder
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			b.WriteString(text(c))
		}
		return b.String()
	}
	title := strings.TrimSpace(text(h1))
	if title == "" {
		title = strings.TrimSpace(text(pageTitle))
	}
	target := article
	if target == nil {
		target = mainNode
	}
	if target == nil {
		target = body
	}
	if target == nil {
		return title, "", errors.New("no body")
	}
	allowed := map[string]bool{"p": true, "h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true, "ul": true, "ol": true, "li": true, "blockquote": true, "pre": true, "code": true, "strong": true, "em": true, "b": true, "i": true, "br": true}
	discard := map[string]bool{"script": true, "style": true, "nav": true, "header": true, "footer": true, "aside": true, "iframe": true, "svg": true, "math": true, "form": true, "template": true, "noscript": true}
	var out strings.Builder
	var render func(*xhtml.Node)
	render = func(n *xhtml.Node) {
		if n.Type == xhtml.TextNode {
			out.WriteString(html.EscapeString(n.Data))
			return
		}
		if n.Type != xhtml.ElementNode {
			return
		}
		if discard[n.Data] {
			return
		}
		if allowed[n.Data] {
			out.WriteString("<" + n.Data + ">")
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			render(c)
		}
		if allowed[n.Data] && n.Data != "br" {
			out.WriteString("</" + n.Data + ">")
		}
	}
	render(target)
	content := out.String()
	if strings.TrimSpace(text(target)) == "" {
		return title, "", errors.New("empty article")
	}
	return title, content, nil
}
