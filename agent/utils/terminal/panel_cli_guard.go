package terminal

// fork: keeps 1Panel commands out of the web terminal. This prevents accidental and casual use
// only: a root shell can always get around it.

import (
	"regexp"
	"strings"
)

// WebTerminalEnv marks shells of the web terminal. 1panel-core refuses its commands when it is
// set; it must match webTerminalEnv in core/cmd/server/cmd/root.go. The LC_ prefix makes the
// default sshd configuration of most distributions accept it.
const WebTerminalEnv = "LC_PANEL_WEB_TERMINAL"

// A command name counts as a whole word or as the last part of a path.
var panelCLIPattern = regexp.MustCompile("(^|[\\s;&|()$'\"`/])(1pctl|1panel-core|1panel-agent)($|[\\s;&|()<>'\"`])")

var bracketedPasteMarkers = strings.NewReplacer("\x1b[200~", "", "\x1b[201~", "")

// IsPanelCLICommand reports whether a command line names a 1Panel program.
func IsPanelCLICommand(line string) bool {
	return panelCLIPattern.MatchString(line)
}

// payloadRunsPanelCLI checks input that carries its own line breaks, such as pasted text and
// quick or batch commands. Typed lines are checked when Enter is pressed.
func payloadRunsPanelCLI(data []byte) bool {
	text := bracketedPasteMarkers.Replace(string(data))
	if len(text) < 2 || !strings.ContainsAny(text, "\r\n") {
		return false
	}
	for _, line := range strings.FieldsFunc(text, func(r rune) bool { return r == '\r' || r == '\n' }) {
		if IsPanelCLICommand(line) {
			return true
		}
	}
	return false
}

// blocksPanelCLI decides whether a terminal input message must not reach the shell.
func blocksPanelCLI(kind string, msg WsMsg, data []byte) bool {
	// Container shells have no panel programs, and full screen programs such as editors
	// do not run what is typed.
	if kind == "container" || msg.Alt {
		return false
	}
	if isEnterInput(data) {
		return IsPanelCLICommand(msg.Line)
	}
	return payloadRunsPanelCLI(data)
}
