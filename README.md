# hex-contact

Minimal Go service that handles a contact form and sends an email via SMTP. Standard library only.

> The previous Python (FastAPI) implementation is archived under the `python-final` tag.

## Features

- `POST /api/v1/contact` (alias `POST /api/contact`): validates the form and sends an email
- `GET /health`: health check
- Rate limiting: 5 requests per minute per client IP, with `X-Forwarded-For` support behind trusted proxies
- Honeypot field to silently reject bot submissions
- Stable error codes for client-side translation
- CORS, request size limit, HTTP and SMTP timeouts, graceful shutdown

## Environment variables

Copy `.env.example` to `.env` and fill in the values. Variables already set in the environment take precedence over `.env`.

| Variable | Required | Default | Description |
|---|---|---|---|
| `HOST` | No | all interfaces | Listen address, e.g. `127.0.0.1` behind a local reverse proxy |
| `PORT` | No | `3000` | Listen port |
| `TRUSTED_PROXIES` | No | none | JSON array of proxy IPs or CIDR ranges allowed to set `X-Forwarded-For` |
| `CORS_ORIGINS` | No | `["*"]` | JSON array of allowed origins |
| `SMTP_HOST` | Yes | | SMTP server hostname |
| `SMTP_PORT` | Yes | | SMTP server port (STARTTLS required, usually `587`) |
| `SMTP_USERNAME` | Yes | | SMTP login username |
| `SMTP_PASSWORD` | Yes | | SMTP login password |
| `MAIL_FROM` | No | `SMTP_USERNAME` | Sender address |
| `MAIL_TO_CONTACT` | Yes | | Recipient address |

## Development

```bash
make run     # go run ./cmd/api
make test    # go test ./...
make vet
```

## Deployment

Build a static binary for the target architecture:

```bash
make build-linux                 # bin/api-linux-amd64
make build-linux GOARCH=arm64    # bin/api-linux-arm64
```

Copy the binary as `api` next to a `.env` file (`chmod 600 .env`) and run it as a systemd service. The `.env` file is read from the working directory.

```ini
[Unit]
Description=Hex-Tech contact API
After=network-online.target
Wants=network-online.target

[Service]
User=www-user
WorkingDirectory=/var/www/contact.example.com
ExecStart=/var/www/contact.example.com/api
Restart=on-failure
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
PrivateTmp=true

[Install]
WantedBy=multi-user.target
```

Put Nginx or Caddy in front to handle TLS, with `HOST=127.0.0.1` and `TRUSTED_PROXIES=["127.0.0.1"]`. With Nginx:

```nginx
location / {
    proxy_pass http://127.0.0.1:3000;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
}
```

To update, replace the binary and run `sudo systemctl restart hex-contact`.

## API

### POST /api/v1/contact

```json
{
  "firstName": "Jean",
  "lastName": "Dupont",
  "email": "jean@example.com",
  "company": "Acme",
  "message": "Hello!",
  "website": ""
}
```

`firstName`, `lastName` and `email` are required. `company` (max 150 characters) and `message` (max 2000) are optional. `website` is a honeypot: keep it as a hidden, empty field. When it is filled, the API replies with a success but sends nothing.

Success (`200`):

```json
{ "status": "sent" }
```

Errors return a stable `code` and an English message:

```json
{ "code": "first_name_required", "error": "firstName is required" }
```

| Status | Codes |
|---|---|
| `413` | `body_too_large` |
| `422` | `invalid_body`, `first_name_required`, `first_name_invalid`, `first_name_too_long`, `last_name_required`, `last_name_invalid`, `last_name_too_long`, `email_invalid`, `company_too_long`, `message_too_long` |
| `429` | `too_many_requests` (with a `Retry-After` header) |
| `500` | `send_failed` |

### GET /health

```json
{ "status": "ok" }
```
