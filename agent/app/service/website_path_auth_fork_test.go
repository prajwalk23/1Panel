package service

import (
	"strings"
	"testing"

	"github.com/1Panel-dev/1Panel/agent/utils/nginx"
)

// Every fork site includes the shared error pages snippet. Path authentication
// must accept it, or protected sites can no longer be migrated or edited.
func TestForkPathAuthAcceptsErrorPagesInclude(t *testing.T) {
	config, err := parsePathAuthConfig([]byte("server {\n    listen 80;\n" +
		"    include " + errorPagesInclude() + ";\n" +
		"    location ~ [^/]\\.php(/|$) {\n        fastcgi_pass 127.0.0.1:9000;\n    }\n" +
		"    include /www/sites/demo/path_auth/*.conf;\n}\n"))
	if err != nil {
		t.Fatal(err)
	}
	server, err := singlePathAuthServer(config)
	if err != nil {
		t.Fatal(err)
	}
	changed, err := ensurePathAuthInclude(server, "demo")
	if err != nil || !changed {
		t.Fatalf("ensurePathAuthInclude = %v, %v", changed, err)
	}
	dumped := nginx.DumpConfig(config, nginx.IndentedStyle)
	if strings.Index(dumped, "path_auth/*.conf") > strings.Index(dumped, "location ~ [^/]") {
		t.Fatalf("path auth include must come before the PHP handler:\n%s", dumped)
	}
	if err := checkPathAuthSiteInclude("demo", "/usr/share/nginx/html/error/other.conf"); err == nil {
		t.Fatal("expected an unknown include to stay rejected")
	}
}
