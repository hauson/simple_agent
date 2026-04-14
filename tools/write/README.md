# write (Go)

Golang 版本的 `Write` 工具：参考 `claude-code` 的 `FileWriteTool` 关键行为，实现“覆盖写入文件”。

对齐的关键点：

- 覆盖已有文件时，要求该文件在本会话中被 `Read` 过（并且不是 partial view）；否则报错
- 覆盖已有文件时，如果文件自上次读取后被修改过（mtime 变大），会要求重新 `Read`
- 写入后会更新 read-state（允许连续多次写入）
- 保持已有文件的可执行位（mode）与 UTF-16LE BOM 编码（如检测到）

## Build

在本仓库根目录执行：

```bash
mkdir -p /tmp/gocache /tmp/gomodcache
(cd depend-on/write && \
  GOCACHE=/tmp/gocache GOMODCACHE=/tmp/gomodcache \
  go build -o ../../tools/write/write ./cmd/write)
```

## Usage

从 stdin 读 `tools.json` 形态的 JSON（推荐）：

```bash
printf '%s' '{"file_path":"/abs/path/file.txt","content":"hello\\n"}' | ./tools/write/write -input json
```

指定 read-state（通常由 `agent.sh` 自动设置 `IAGENT_READ_STATE_FILE`）：

```bash
printf '%s' '{"file_path":"/abs/path/file.txt","content":"hello\\n"}' | ./tools/write/write -input json -read-state /tmp/iagent-read-state.json
```

