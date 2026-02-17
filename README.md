# snago

Capture any HTTP request hitting your server, save it to disk, inspect it, and replay it whenever you want. Zero external runtime dependencies — just a single Go binary.

## Install

```bash
go install github.com/nikooo777/snago@latest
```

Or build from source:

```bash
git clone https://github.com/nikooo777/snago.git
cd snago
make build
```

## Usage

### Capture requests

```bash
snago serve [-addr :8080] [-dir ./dumps] [-verbose]
```

Point your webhooks, API calls, or anything else at snago and it will save every request to a `.gob` file.

```
$ snago serve
2026/02/17 INFO snago listening addr=:8080 dir=./dumps
POST /webhooks/github headers=5 body=66b → 1771366415797329694_38aab851.gob
GET  /api/health      headers=2 body=0b  → 1771366415801479108_bd746ac6.gob
```

Use `-verbose` to print full request details (headers + body) as they come in.

### Inspect a captured request

```bash
snago inspect <file.gob>
```

```
$ snago inspect dumps/1771366415797329694_38aab851.gob
POST https://example.com/webhooks/github
Captured: 2026-02-17 23:15:56

Content-Type: application/json
X-GitHub-Event: push

{"ref":"refs/heads/main","commits":[{"message":"initial commit"}]}
```

### Replay a captured request

```bash
snago replay [-target URL] <file.gob>
```

By default it replays to the original host. Use `-target` to send it somewhere else:

```bash
# Replay to original destination
snago replay dumps/1771366415797329694_38aab851.gob

# Replay to a different host
snago replay -target http://localhost:9090 dumps/1771366415797329694_38aab851.gob
```

Query strings, headers, and body are all preserved.

## License

MIT
