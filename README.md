# matsfx-backend

The matSFX backend written in Go

## Dev

```bash
cp .env.example .env
docker compose up -d
go run ./cmd/matsfx
```

## Schema changes

Edit `ent/schema`, then generate the client and the next migration:

```bash
go generate ./ent
go run ./cmd/migrate <name>
```
