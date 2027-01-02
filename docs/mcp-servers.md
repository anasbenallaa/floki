# Remote MCP Servers (Coolify & Infrastructure)

Floki's AI assistant can connect to multiple remote MCP servers — for example, one Coolify MCP endpoint per server you manage — so you can inspect apps, status, deployments, and logs or trigger actions directly from Floki chat.

## Adding a Coolify MCP Server

1. **Create a scoped API / MCP token in Coolify**
   - Open your Coolify instance (e.g. `https://ssrv.nexudev.com`).
   - Go to **Keys & Tokens → API tokens** and create a token with only the permissions you want Floki AI to have (read-only if you only want status/logs, or deploy/manage if you want Floki AI to run actions).
2. **Add the server in Floki**
   - Open **Settings → MCP servers** and click **Add MCP server**.
   - **Short name (slug)**: a short unique identifier such as `ssrv`, `prod-eu`, or `staging`. Floki AI uses this name to address the server unambiguously.
   - **MCP URL**: your Coolify MCP endpoint, e.g. `https://ssrv.nexudev.com/mcp`. Only `https://` URLs are allowed in production (`http://localhost` is allowed only in local development).
   - **Auth header**: leave as `Authorization` (Floki automatically prefixes `Bearer ` if not already present), or specify a custom header name if required.
   - **Bearer token**: paste your token. It is encrypted at rest with `crypt.Encrypted` and is write-only — it is never sent back to the browser after saving.
   - **Linked Vault server (optional)**: link this MCP connection to its matching SSH server in **Vault → Servers** so Floki AI has clear context.
   - **Description (optional)**: a short note like `Production Coolify EU-1`.
3. **Test the connection**
   - Click **Test** on the server card. Floki runs MCP `initialize` + `tools/list` (supporting Streamable HTTP JSON and SSE responses, with a legacy SSE fallback) and shows how many read and write tools were discovered.

## Using Many Servers in Floki AI Chat

To scale cleanly across many servers without flooding the model's context window, Floki AI uses three meta-tools:

- `mcp_list_servers` — lists your enabled MCP servers, descriptions, and linked Vault servers.
- `mcp_list_tools(server)` — lists the tools on a specific server (briefly cached in memory).
- `mcp_call(server, tool, arguments)` — invokes a tool on a named server.

In chat, name the server you mean (for example: *"Check running apps on ssrv"* or *"Redeploy api on prod-eu"*). If an unknown server name is passed, Floki returns an error listing your valid enabled server names so it never mixes servers up.

## Safety Model

- **Read vs. Write classification**: Every remote tool is classified before execution using MCP tool annotations (`destructiveHint`, `readOnlyHint`), tool name verbs, and descriptions. When unsure, Floki defaults to **write**.
- **Read-only calls** (listing servers/apps, checking status, reading logs) execute immediately.
- **Write / mutating calls** (deploy, redeploy, restart, start, stop, delete, env changes, command execution, etc.) **never** run automatically:
  - Floki creates a pending confirmation card showing the server, tool, access level, and sanitized arguments (secret-like argument keys are redacted).
  - Nothing runs until you click **Confirm** on the card (or reply `yes` / `confirm` / `ah` in chat as a text fallback on mobile).
  - Confirmations are **single-use** and **owner-scoped** — confirming twice or from another user account cannot re-run the action.
- **Audit log**: Every MCP read call, write proposal, confirmation, cancellation, and error is recorded in `mcp_audit_logs` (user, server, tool, read/write, status, duration, timestamp) without ever storing tokens or full secret arguments.
- **Transport limits**: Requests enforce timeouts (30s) and response size caps (2 MiB) and never log authorization headers.
