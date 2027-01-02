package mcpclient

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

const (
	AccessRead  = "read"
	AccessWrite = "write"
)

var writeTokens = map[string]bool{
	"deploy": true, "redeploy": true, "restart": true, "start": true, "stop": true,
	"delete": true, "destroy": true, "remove": true, "rm": true, "purge": true,
	"create": true, "add": true, "new": true, "update": true, "edit": true,
	"patch": true, "put": true, "set": true, "write": true, "exec": true,
	"execute": true, "run": true, "command": true, "cmd": true, "shell": true,
	"ssh": true, "env": true, "envs": true, "secret": true, "secrets": true,
	"token": true, "key": true, "rotate": true, "revoke": true, "scale": true,
	"rollback": true, "cancel": true, "kill": true, "reboot": true, "shutdown": true,
	"migrate": true, "seed": true, "backup": true, "restore": true, "trigger": true,
	"sync": true, "install": true, "uninstall": true, "enable": true, "disable": true,
	"toggle": true, "pause": true, "resume": true, "flush": true, "clear": true,
	"reset": true, "prune": true, "build": true, "rebuild": true, "push": true,
	"pull": true, "clone": true, "modify": true, "change": true, "assign": true,
	"unassign": true, "link": true, "unlink": true, "attach": true, "detach": true,
	"import": true, "send": true, "post": true, "invoke": true, "apply": true,
	"approve": true, "reject": true, "rename": true, "move": true, "copy": true,
}

var readTokens = map[string]bool{
	"get": true, "list": true, "ls": true, "show": true, "describe": true,
	"inspect": true, "read": true, "fetch": true, "find": true, "search": true,
	"query": true, "check": true, "status": true, "health": true, "ping": true,
	"version": true, "info": true, "logs": true, "log": true, "tail": true,
	"metrics": true, "stats": true, "count": true, "view": true, "whoami": true,
	"me": true, "ps": true, "top": true, "diff": true, "validate": true, "preview": true,
}

var writeDescriptionWords = []string{
	"deploy", "redeploy", "restart", "start ", "stop ", "delete", "destroy",
	"remove", "create", "update", "modify", "execute", "run command", "run a command",
	"mutate", "change ", "set env", "environment variable", "write ", "kill", "reboot",
	"shutdown", "rollback", "scale ", "trigger", "revoke", "rotate", "prune", "purge",
}

// ClassifyTool returns AccessRead or AccessWrite. Defaults to AccessWrite when unsure.
func ClassifyTool(tool Tool) string {
	tokens := tokenize(tool.Name)

	// 1. Explicit MCP annotations that mark a tool as mutating or destructive always win.
	if tool.Annotations != nil {
		if tool.Annotations.DestructiveHint != nil && *tool.Annotations.DestructiveHint {
			return AccessWrite
		}
		if tool.Annotations.ReadOnlyHint != nil && !*tool.Annotations.ReadOnlyHint {
			return AccessWrite
		}
	}

	// 2. Any mutating token in the tool name requires confirmation.
	for _, tok := range tokens {
		if writeTokens[tok] {
			return AccessWrite
		}
	}

	// 3. Explicit readOnlyHint=true with no mutating name token is read-only.
	if tool.Annotations != nil && tool.Annotations.ReadOnlyHint != nil && *tool.Annotations.ReadOnlyHint {
		return AccessRead
	}

	// 4. Description mentioning mutating actions defaults to write.
	descLower := strings.ToLower(tool.Description)
	for _, w := range writeDescriptionWords {
		if strings.Contains(descLower, w) {
			return AccessWrite
		}
	}

	// 5. Clear read-only verb in name (and no write signals above) -> read.
	for _, tok := range tokens {
		if readTokens[tok] {
			return AccessRead
		}
	}

	// 6. Unsure -> require confirmation.
	return AccessWrite
}

func tokenize(name string) []string {
	var tokens []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			tokens = append(tokens, strings.ToLower(string(cur)))
			cur = cur[:0]
		}
	}
	runes := []rune(name)
	for i, r := range runes {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			flush()
			continue
		}
		if i > 0 && unicode.IsUpper(r) && unicode.IsLower(runes[i-1]) {
			flush()
		}
		cur = append(cur, r)
	}
	flush()
	return tokens
}

// SanitizeArguments formats tool arguments for confirmation cards without exposing secret values.
func SanitizeArguments(args map[string]any) string {
	if len(args) == 0 {
		return "(none)"
	}
	keys := make([]string, 0, len(args))
	for k := range args {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		if isSecretKey(k) {
			parts = append(parts, fmt.Sprintf("%s=[redacted]", k))
			continue
		}
		val := fmt.Sprintf("%v", args[k])
		if len(val) > 120 {
			val = val[:120] + "…"
		}
		parts = append(parts, fmt.Sprintf("%s=%s", k, val))
	}
	joined := strings.Join(parts, ", ")
	if len(joined) > 400 {
		return joined[:400] + "…"
	}
	return joined
}

func isSecretKey(key string) bool {
	lower := strings.ToLower(key)
	for _, word := range []string{"token", "secret", "password", "passwd", "api_key", "apikey", "private_key", "passphrase", "authorization", "credential"} {
		if strings.Contains(lower, word) {
			return true
		}
	}
	return false
}
