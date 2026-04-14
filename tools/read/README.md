# Read tool

构建 Go 版 `Read` 工具：

```bash
mkdir -p /tmp/gocache /tmp/gomodcache
(cd depend-on/read && \
  GOCACHE=/tmp/gocache GOMODCACHE=/tmp/gomodcache \
  go build -o ../../tools/read/read ./cmd/read)
```

构建完成后，`agent.sh` 会优先使用 `tools/read/read`；否则回退到内置的 `gawk` 实现。
