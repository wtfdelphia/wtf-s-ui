package api

import "testing"

func TestRemoteProxyWhitelist(t *testing.T) {
	for _, action := range []string{"load", "save", "restartApp", "restartSb", "status", "settings", "rules", "dnsservers", "dnsrules"} {
		if !remoteProxyAllowed[action] {
			t.Errorf("%q must be proxyable", action)
		}
	}
	for _, action := range []string{
		"servers", "testServer", "login", "logout", "changePass",
		"tokens", "addToken", "deleteToken",
		"importdb", "getdb", "closeSessions", "sessions",
		"maintenance", "update", "checkUpdate", "someFutureAction",
	} {
		if remoteProxyAllowed[action] {
			t.Errorf("%q must stay local-only", action)
		}
	}
}
