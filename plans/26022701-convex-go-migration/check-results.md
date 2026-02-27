# Migration Check Results

## Focused migration checks

- `packages/control-backend`: `go test ./convex -count=1` -> pass
- `packages/control-backend`: `go test ./...` -> pass
- `apps/relay`: `go test ./...` -> pass
- `apps/agent-cli`: `go test ./...` -> pass

## CI-equivalent local checks

- `apps/agent-cli`: `go test ./... && go build ./...` -> pass
- `apps/relay`: `go test ./... && go build ./...` -> pass
- `packages/control-backend`: `go test ./... && go build ./...` -> pass
- `packages/test-fixtures`: `go test ./... && go build ./...` -> pass

## Smoke script note

- `./scripts/dev-smoke.sh` was executed.
- Go build smoke passed.
- Web smoke failed due missing workspace install (`next: command not found`, `node_modules` not present), which is environmental and unrelated to Convex Go migration changes.
