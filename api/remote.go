package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/alireza0/s-ui/util/common"

	"github.com/gin-gonic/gin"
)

// remoteProxyAllowed is the whitelist of actions the central panel may
// proxy to a remote server's APIv2 (rules 4.4.2/D6). Everything not listed
// runs locally, so an action upstream adds later is safe by default instead
// of silently becoming remotely executable. Deliberately local-only:
// servers/testServer (the registry is a central-panel concept),
// login/logout/changePass/tokens/addToken/deleteToken (auth and token
// management), importdb/getdb (whole-database transfer),
// closeSessions/sessions (who is signed in to the remote),
// maintenance, and update/checkUpdate (not in the APIv2 route table; a
// remote must never be upgraded from the central panel). restartApp is
// explicitly allowed: restarting a managed node from the centre is a
// decided feature (D6).
var remoteProxyAllowed = map[string]bool{
	// reads
	"load": true, "inbounds": true, "outbounds": true, "endpoints": true,
	"services": true, "tls": true, "clients": true, "config": true,
	"users": true, "settings": true, "stats": true, "status": true,
	"rules": true, "dnsservers": true, "dnsrules": true,
	"onlines": true, "logs": true, "changes": true, "keypairs": true,
	// writes / operations
	"save": true, "restartApp": true, "restartSb": true,
	"resetTraffic": true, "linkConvert": true, "subConvert": true,
	"delChanges": true, "getCertPing": true, "checkOutbound": true,
}

// remoteMiddleware forwards a request to a remote server's APIv2 (token auth)
// when it carries an X-Remote-Server header, so the central panel can manage
// other s-ui instances with the same UI. Only whitelisted actions are proxied.
func (a *ApiService) remoteMiddleware(c *gin.Context) {
	serverId := c.GetHeader("X-Remote-Server")
	if serverId == "" {
		return
	}
	action := path.Base(c.Request.URL.Path)
	if !remoteProxyAllowed[action] {
		return
	}
	// The server registry is a central-panel concept, but its writes go through
	// the generic "save" action (object=servers lives in the body, invisible to
	// the action check above). Without this they'd be proxied to the remote and
	// never touch the local table -- the delete "succeeds" remotely (or 404s) yet
	// the entry stays. Peek the object and keep servers writes local.
	if action == "save" && peekFormValue(c, "object") == "servers" {
		return
	}
	a.proxyToRemote(c, serverId, action)
	c.Abort()
}

// peekFormValue reads one urlencoded form field without consuming the body for
// later handlers: it buffers the body, parses a copy, then restores the body so
// a genuinely proxied request still forwards its full payload.
func peekFormValue(c *gin.Context, key string) string {
	if c.Request.Body == nil {
		return ""
	}
	b, err := io.ReadAll(c.Request.Body)
	c.Request.Body = io.NopCloser(bytes.NewReader(b))
	if err != nil {
		return ""
	}
	vals, err := url.ParseQuery(string(b))
	if err != nil {
		return ""
	}
	return vals.Get(key)
}

func (a *ApiService) proxyToRemote(c *gin.Context, serverId string, action string) {
	server, err := a.ServerListService.GetById(serverId)
	if err != nil || server.Url == "" {
		jsonMsg(c, "", common.NewError("remote server not found"))
		return
	}

	base := server.Url
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	target := base + "apiv2/" + action
	if c.Request.URL.RawQuery != "" {
		target += "?" + c.Request.URL.RawQuery
	}

	var body io.Reader
	if c.Request.Method == http.MethodPost {
		b, _ := io.ReadAll(c.Request.Body)
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequest(c.Request.Method, target, body)
	if err != nil {
		jsonMsg(c, "", err)
		return
	}
	req.Header.Set("Token", server.Token)
	if ct := c.Request.Header.Get("Content-Type"); ct != "" {
		req.Header.Set("Content-Type", ct)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		jsonMsg(c, "", err)
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/json"
	}
	c.Data(resp.StatusCode, contentType, respBody)
}

// TestServer probes a registered remote server by calling its APIv2 status
// endpoint with the stored token, measuring round-trip latency. It returns
// {online, latency, error} so the UI can confirm the server link actually works.
func (a *ApiService) TestServer(c *gin.Context) {
	id := c.Query("id")
	server, err := a.ServerListService.GetById(id)
	if err != nil || server == nil || server.Url == "" {
		jsonObj(c, gin.H{"online": false, "error": "server not found"}, nil)
		return
	}

	base := server.Url
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}

	req, err := http.NewRequest(http.MethodGet, base+"apiv2/status", nil)
	if err != nil {
		jsonObj(c, gin.H{"online": false, "error": err.Error()}, nil)
		return
	}
	req.Header.Set("Token", server.Token)

	client := &http.Client{Timeout: 8 * time.Second}
	start := time.Now()
	resp, err := client.Do(req)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		jsonObj(c, gin.H{"online": false, "error": "unreachable"}, nil)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		jsonObj(c, gin.H{"online": false, "latency": latency, "error": "http " + strconv.Itoa(resp.StatusCode)}, nil)
		return
	}

	body, _ := io.ReadAll(resp.Body)
	var parsed struct {
		Success bool `json:"success"`
	}
	_ = json.Unmarshal(body, &parsed)
	if !parsed.Success {
		jsonObj(c, gin.H{"online": false, "latency": latency, "error": "bad token"}, nil)
		return
	}

	jsonObj(c, gin.H{"online": true, "latency": latency}, nil)
}
