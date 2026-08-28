# Security notes

Each variant URL contains a random, 32-byte capability token. PineCanary stores only its SHA-256 hash and uses constant-time comparison. It prints plaintext only when a variant is created or rotated. Never paste an ingest URL into logs, tickets, traces, or shell history.

The application does not log request paths containing tokens. That alone cannot protect a token if a reverse proxy records its raw URI. Configure proxy logging to redact or omit ingest requests, for example:

```nginx
location ~ ^/v1/ingest/ {
  access_log off;
  proxy_pass http://127.0.0.1:8080;
}
```

Token-in-path is necessary for ordinary TradingView webhooks, which cannot provide arbitrary authorization headers. It is a credential, not the only possible protection layer; place the service behind TLS and a controlled reverse proxy. Client certificates and a verified source-IP policy are optional defense in depth, not implemented in this milestone.
