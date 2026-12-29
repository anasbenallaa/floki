# Run Qwen3 locally with Ollama and use it in Floki

Floki's assistant can use a model you run yourself, such as Qwen3 on a MacBook, instead of DeepSeek.
Ollama runs the model, a Cloudflare tunnel makes it reachable from the Floki server, and a Cloudflare
Access service token keeps everyone else out.

The steps below use the example hostname `qwen.example.com`. Replace it with a hostname on a domain
you manage in Cloudflare.

## 1. Install Ollama and pull Qwen3

Install Ollama from <https://ollama.com/download> (or `brew install ollama`), then open the app once
so it runs in the background. In Terminal:

```sh
ollama pull qwen3:14b
ollama run qwen3:14b "Salam"   # quick check that the model answers
```

Qwen3 14B fits well in 32 GB of memory on an M2 Pro. If it feels slow, `qwen3:8b` is lighter.

### Keep the model loaded

By default Ollama unloads a model after 5 minutes, and the next question waits while it loads again.
Keep it in memory for longer:

```sh
launchctl setenv OLLAMA_KEEP_ALIVE 24h
```

Then quit and reopen the Ollama app. Use `-1` to keep it loaded until Ollama stops.

## 2. Expose Ollama with a named Cloudflare tunnel

Install cloudflared and sign in:

```sh
brew install cloudflared
cloudflared tunnel login
```

Create the tunnel and point a hostname at it:

```sh
cloudflared tunnel create floki-qwen
cloudflared tunnel route dns floki-qwen qwen.example.com
```

Create `~/.cloudflared/config.yml`:

```yaml
tunnel: floki-qwen
credentials-file: /Users/<you>/.cloudflared/<tunnel-id>.json

ingress:
  - hostname: qwen.example.com
    service: http://localhost:11434
  - service: http_status:404
```

Run it, and install it as a service so it starts with the Mac:

```sh
cloudflared tunnel run floki-qwen
sudo cloudflared service install
```

Ollama only answers requests whose host is local, and a tunnel sends the public hostname. If requests
fail with 403, start Ollama with `OLLAMA_ORIGINS` set, or set `OLLAMA_HOST=0.0.0.0` only if you also
keep the Access policy below. The simplest fix is to make cloudflared rewrite the host header:

```yaml
  - hostname: qwen.example.com
    service: http://localhost:11434
    originRequest:
      httpHostHeader: localhost:11434
```

## 3. Protect it with Cloudflare Access

Without this, anyone who finds the hostname can use your model.

1. In the Cloudflare dashboard, open **Zero Trust → Access → Applications → Add an application →
   Self-hosted**, and set the domain to `qwen.example.com`.
2. Add a policy with action **Service Auth**.
3. Open **Zero Trust → Access → Service Auth → Service Tokens → Create Service Token**. Copy the
   **Client ID** and **Client Secret**. The secret is shown only once.

Check from another machine:

```sh
curl https://qwen.example.com/v1/models \
  -H "CF-Access-Client-Id: <client id>" \
  -H "CF-Access-Client-Secret: <client secret>"
```

It should list `qwen3:14b`. Without the headers, Cloudflare should refuse the request.

## 4. Fill in Floki

Open **Settings → AI** in Floki:

- **Provider**: Ollama / OpenAI-compatible
- **Base URL**: `https://qwen.example.com/v1`
- **Model**: `qwen3:14b`
- **API key**: leave empty (Ollama doesn't need one)
- **Cloudflare Access Client ID / Client Secret**: the service token from step 3
- **Fallback to DeepSeek if unreachable**: on, so DeepSeek answers when the Mac is off or asleep.
  The chat shows a small note when the fallback was used.

Press **Test connection**, then **Save**. The secrets are stored encrypted and are never shown again;
you can replace or clear them later. Choose DeepSeek again to go back. With no saved settings, Floki
keeps using `DEEPSEEK_API_KEY` and `DEEPSEEK_MODEL` from the server environment.

Floki turns off Qwen3's thinking mode (`"think": false`, plus `/no_think`) and removes any
`<think>…</think>` text, so answers and tool calls stay clean.

## 5. Keep the Mac awake

If the Mac sleeps, the model can't answer, and Floki falls back to DeepSeek.

- Keep it plugged in, and in **System Settings → Energy** (or **Battery → Options**) turn on
  "Prevent automatic sleeping when the display is off" while on power.
- Or run `caffeinate` in a terminal, which keeps the Mac awake while it runs:

```sh
caffeinate -s
```

- `caffeinate -s ollama serve` also works if you start Ollama from Terminal instead of the app.
