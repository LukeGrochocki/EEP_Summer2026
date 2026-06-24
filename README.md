# EEP — Experimental Enterprise Git Host

This repo contains an initial scaffold for a self-hosted Git hosting platform.

Quickstart (requires Postgres):

1. Copy `.env.example` to `.env` and update `DATABASE_URL`.
2. Run Postgres locally (or via Docker).
3. Build and run:

```bash
go build ./cmd/server
./server
```

The server will run on `:8080` by default and run DB migrations from `./migrations`.
