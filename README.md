# webserver

Modular Go HTTP server organised into `routes/`, `middleware/`, and `controllers/` packages.

CORS is enabled globally (all origins, common methods and headers).

## Run locally

```bash
PORT=8080 go run .
```

Default listen port is **80** (for EC2). Override with the `PORT` env var.

## Deploy to EC2 (Ubuntu)

### Prerequisites

- EC2 security group allows **inbound TCP port 80**
- SSH key with access to the instance

### One-command deploy

```bash
# x86 instance (t3, m5, c5, etc.)
./deploy/deploy.sh <EC2_PUBLIC_IP> ~/.ssh/your-key.pem

# Graviton / ARM instance (t4g, m7g, etc.)
./deploy/deploy.sh <EC2_PUBLIC_IP> ~/.ssh/your-key.pem arm64
```

The script will:
1. Cross-compile the binary for `linux/<arch>`
2. SCP the binary + `static/` to the instance
3. Install a systemd service, enable it, and start it
4. Grant `cap_net_bind_service` so the binary can bind port 80 without root

### Manual deploy

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o webserver .
scp -i key.pem webserver static/ ubuntu@<IP>:~/webserver/
ssh -i key.pem ubuntu@<IP>
  sudo setcap 'cap_net_bind_service=+ep' ~/webserver/webserver
  sudo cp deploy/webserver.service /etc/systemd/system/
  sudo systemctl daemon-reload && sudo systemctl enable --now webserver
```

### Service management

```bash
sudo systemctl status webserver
sudo systemctl restart webserver
sudo journalctl -u webserver -f
```

## Project structure

```
.
├── main.go               # entry point (:80, PORT env override, CORS, logger)
├── go.mod
├── routes/routes.go      # maps paths -> middleware -> controllers
├── middleware/
│   ├── middleware.go      # CORS, CacheControl, CacheControlWithTTL, StaleHeaders, NoCache
│   ├── timegate.go        # per-client timer: 200 then 5XX
│   ├── contentswap.go     # per-client content swap at 90% of TTL
│   └── logger.go          # request logger → server.log
├── controllers/
│   ├── aws.go
│   ├── cardinfo.go
│   ├── stale.go
│   ├── prefresh.go
│   └── nocache.go
├── deploy/
│   ├── deploy.sh         # one-command deploy script
│   └── webserver.service # systemd unit file
├── server.log            # runtime request log (gitignored)
└── static/
    ├── aws/
    ├── cardinfo/
    ├── stale/
    ├── prefresh/          # includes different_a.html, different_b.html
    └── nocache/
```

## API endpoints

### 1. `/api/aws` -- static files

| Endpoint | File | Identifier |
|---|---|---|
| `GET /api/aws/test1.html` | test1.html | `aws-alpha-beacon` |
| `GET /api/aws/test2.html` | test2.html | `aws-bravo-signal` |
| `GET /api/aws/test1.txt`  | test1.txt  | `aws-txt-delta` |
| `GET /api/aws/test2.txt`  | test2.txt  | `aws-txt-echo` |

**Response header:** `Cache-Control: max-age=3600`

---

### 2. `/api/cardinfo` -- sensitive info (unmasked)

| Endpoint | Identifier | SSN | Credit Card |
|---|---|---|---|
| `GET /api/cardinfo/test1` | `card-foxtrot-pulse` | 125-49-8783 | 4123 4564 2951 7843 |
| `GET /api/cardinfo/test2` | `card-golf-ember`    | 583-21-9647 | 5234 8712 0493 6158 |
| `GET /api/cardinfo/test3` | `card-hotel-prism`   | 671-04-3528 | 3782 914052 61003   |

**Response header:** `Cache-Control: max-age=3600`

---

### 3. `/api/stale` -- stale-while-revalidate / stale-if-error testing

| Endpoint | Description | Identifier |
|---|---|---|
| `GET /api/stale/test1` | Static HTML | `stale-india-drift` |
| `GET /api/stale/test2` | Static HTML | `stale-juliet-wave` |
| `GET /api/stale/error` | Always returns **500 Internal Server Error** | -- |

**Response header:** `Cache-Control: max-age=3600, stale-while-revalidate=60, stale-if-error=60`

---

### 4. `/api/prefresh` -- prefresh testing

| Endpoint | Description | Identifier |
|---|---|---|
| `GET /api/prefresh/test1` | Static HTML | `prefresh-kilo-spark` |
| `GET /api/prefresh/test2` | Static HTML | `prefresh-lima-flare` |
| `GET /api/prefresh/error` | TimeGate (see below) | -- |
| `GET /api/prefresh/different.html` | ContentSwap (see below) | `prefresh-november-original` / `prefresh-oscar-refreshed` |

**Response header:** `Cache-Control: max-age=100`

**TimeGate on `/api/prefresh/error`** (per client IP via `X-Forwarded-For`):

| Window | Time from first request | Response |
|---|---|---|
| Phase 1 | 0 – 30s | 200 OK with HTML content |
| Phase 2 | 30s – 110s | 502 Bad Gateway |
| Reset | > 110s | Timer clears, next request starts Phase 1 again |

**ContentSwap on `/api/prefresh/different.html`** (per client IP via `X-Forwarded-For`, TTL=100s):

| Phase | Window | Content |
|---|---|---|
| Phase 1 | 0 – 90s (90% of TTL) | Version A — `prefresh-november-original` |
| Phase 2 | 90s – 110s (TTL + 10s) | Version B — `prefresh-oscar-refreshed` |
| Reset | > 110s | Client state cleared, next request starts Phase 1 again |

---

### 5. `/api/nocache` -- no caching

| Endpoint | Identifier |
|---|---|
| `GET /api/nocache/test1` | `nocache-mike-void` |

**Response header:** No `Cache-Control` header is set.

---

All responses include CORS headers:
```
Access-Control-Allow-Origin: *
Access-Control-Allow-Methods: GET, POST, PUT, DELETE, OPTIONS
Access-Control-Allow-Headers: Content-Type, Authorization, X-Forwarded-For
```

## Logging

Every request is logged to `server.log` (created next to the binary). Format:

```
2026-12-07T10:30:00Z | 192.168.1.1 | GET /api/prefresh/test1 | 200
2026-12-07T10:30:05Z | 192.168.1.1 | GET /api/prefresh/error | 502
```

Fields: `timestamp | client_ip (from X-Forwarded-For) | method path | status_code`

Tail the log on EC2:
```bash
tail -f /home/ubuntu/server.log
```
