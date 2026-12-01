package terminal

// fork: tests of the panel command filter of the web terminal.

import "testing"

func TestIsPanelCLICommand(t *testing.T) {
	blocked := []string{
		"1pctl",
		"1pctl user-info",
		"root@panel-server:~# 1pctl reset mfa",
		"sudo 1pctl update password",
		"/usr/local/bin/1pctl user-info",
		"cd /tmp; 1pctl status",
		"echo $(1pctl user-info)",
		"echo `1pctl user-info`",
		"bash -c \"1panel-core user-info\"",
		"true && 1panel-agent",
		"systemctl restart 1panel-core",
	}
	for _, line := range blocked {
		if !IsPanelCLICommand(line) {
			t.Errorf("not blocked: %q", line)
		}
	}
	allowed := []string{
		"",
		"ls /opt/1panel",
		"root@panel-server:/opt/1panel# ls",
		"cat notes-1pctl.txt",
		"vim 1pctl.md",
		"docker logs 1Panel-redis-cli-tools",
		"echo 21pctl",
	}
	for _, line := range allowed {
		if IsPanelCLICommand(line) {
			t.Errorf("blocked: %q", line)
		}
	}
}

func TestBlocksPanelCLI(t *testing.T) {
	cases := []struct {
		name string
		kind string
		msg  WsMsg
		data string
		want bool
	}{
		{"enter on a panel command", "local", WsMsg{Line: "# 1pctl user-info"}, "\r", true},
		{"enter on another command", "local", WsMsg{Line: "# ls"}, "\r", false},
		{"ssh host", "ssh", WsMsg{Line: "$ 1pctl status"}, "\r", true},
		{"typing", "local", WsMsg{}, "l", false},
		{"quick command", "local", WsMsg{}, "1pctl user-info\n", true},
		{"pasted lines", "local", WsMsg{}, "ls\r1pctl status\r", true},
		{"bracketed paste", "local", WsMsg{}, "\x1b[200~1pctl status\r\x1b[201~", true},
		{"paste without line break", "local", WsMsg{}, "1pctl status", false},
		{"harmless paste", "local", WsMsg{}, "ls\rpwd\r", false},
		{"editor", "local", WsMsg{Alt: true, Line: "1pctl status"}, "\r", false},
		{"container", "container", WsMsg{Line: "# 1pctl"}, "\r", false},
	}
	for _, item := range cases {
		if got := blocksPanelCLI(item.kind, item.msg, []byte(item.data)); got != item.want {
			t.Errorf("%s: got %v, want %v", item.name, got, item.want)
		}
	}
}
