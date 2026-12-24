package actions

// MCPKeyPrefix tells a key of the MCP server apart from one of the WhatsApp API.
const MCPKeyPrefix = "flm_"

// NewMCPKey makes a key for the MCP server, with the start that names it in the list and the hash that is kept.
func NewMCPKey() (key, prefix, hash string) {
	key = MCPKeyPrefix + randomHex(24)

	return key, key[:12], HashAPIKey(key)
}
