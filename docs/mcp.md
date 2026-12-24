# AI tools over MCP

Floki has a [Model Context Protocol](https://modelcontextprotocol.io) server at `/mcp` (Streamable HTTP), so an AI tool can read your books and add transactions. It's built with [laravel-go-mcp](https://github.com/reusserdesign/laravel-go-mcp), a community port of Laravel MCP, and its tools are in `mcpservers/`.

## Turn it on

Set these variables where Floki runs (in Coolify: the application's environment variables), then redeploy:

| Variable | |
| --- | --- |
| `MCP_TOKEN` | Required. A secret of at least 32 characters, such as from `openssl rand -hex 32`. Without it, every request is refused. |
| `MCP_USER_EMAIL` | Whose books the token opens. It can stay empty while Floki has only one user. |

Whoever has the token can read that user's finances and add transactions, so keep it like a password. To revoke it, change `MCP_TOKEN` and redeploy. A browser session doesn't open `/mcp`, only the token does, and each IP address gets 60 requests a minute.

## Connect a client

Replace `floki.example.com` and `<token>`.

Claude Code:

```sh
claude mcp add --transport http floki https://floki.example.com/mcp --header "Authorization: Bearer <token>"
```

Cursor, in `~/.cursor/mcp.json`:

```json
{
  "mcpServers": {
    "floki": {
      "url": "https://floki.example.com/mcp",
      "headers": { "Authorization": "Bearer <token>" }
    }
  }
}
```

A client that only starts local servers, such as Claude Desktop's config file, can go through [mcp-remote](https://www.npmjs.com/package/mcp-remote):

```json
{
  "mcpServers": {
    "floki": {
      "command": "npx",
      "args": ["-y", "mcp-remote", "https://floki.example.com/mcp", "--header", "Authorization:${FLOKI_AUTH}"],
      "env": { "FLOKI_AUTH": "Bearer <token>" }
    }
  }
}
```

Connectors that only sign in with OAuth, such as the ones added from the claude.ai or ChatGPT websites, can't use a token yet.

## Tools

| Tool | What it does |
| --- | --- |
| `list-options` | Accounts, categories, currencies, today and the locked months |
| `list-transactions`, `get-transaction` | The LLC's transactions |
| `create-transaction` | Money in, money out or a transfer, with the rules of the form |
| `revenue-summary` | A year of the LLC (dollars) or of self-employed (dirhams) |
| `list-accounts` | The LLC's accounts and balances |
| `list-invoices`, `get-invoice` | Invoices and proformas, with a link to their page, where the PDF downloads |
| `list-clients` | The saved clients |
| `list-expenses` | The expense sheet of a year |

`create-transaction` is the only one that writes. No tool changes or deletes what's saved, or locks or unlocks a month, and a day in a locked month is refused. Amounts are in whole units (`25.50`), not cents. When the rates are left out, it takes the latest ones in the books, as the form does.

## The assistant's provider

The AI SDK of Laravel for Go is wired to DeepSeek for the chat that comes later. Nothing uses it yet, and Floki runs the same without it.

| Variable | |
| --- | --- |
| `DEEPSEEK_API_KEY` | The key. Empty means no assistant. |
| `DEEPSEEK_MODEL` | `deepseek-flash` by default. |
| `DEEPSEEK_BASE_URL` | `https://api.deepseek.com` by default. Any OpenAI-compatible API works. |
