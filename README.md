# go-quorumledger

多副本法定人数记账：写入需收集副本确认，支持半提交可见性与副本间同步。

## Build / Test

```bash
go build ./...
go test ./... -count=1
```

## Daemon

```bash
go run ./cmd/quorumd -addr :8221
```

管理页：http://127.0.0.1:8221/
