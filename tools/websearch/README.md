# websearch (Go)

Golang 版本的 `WebSearch`：调用 Azure OpenAI Chat Completions（参数硬编码自 `agent.sh`），让模型返回结构化 JSON 的搜索结果。

## Build

```bash
cd websearch
go build -o websearch ./cmd/websearch
```

## 配置

无需任何环境变量：Azure OpenAI 的 `URL/TOKEN/MODEL` 直接硬编码在 `websearch/internal/llm/fixed_azure.go`（与 `agent.sh` 一致）。

## Usage

输出人类可读文本（默认）：

```bash
./websearch -query "react documentation 2026"
```

输出结构化 JSON（字段对齐 claude-code 的输出：`query/results/durationSeconds`）：

```bash
./websearch -query "react documentation 2026" -output json
```

域名过滤（repeatable）：

```bash
./websearch -query "golang http client" -allowed-domain go.dev
./websearch -query "golang http client" -blocked-domain reddit.com
```

控制返回数量：

```bash
./websearch -query "golang http client" -max-results 5
```
