# websearch (Go)

Golang 版本的 `WebSearch`：调用 Azure OpenAI Chat Completions（通过环境变量配置 URL/TOKEN），让模型返回结构化 JSON 的搜索结果。

## Build

```bash
cd websearch
go build -o websearch ./cmd/websearch
```

## 配置

通过环境变量提供 Azure OpenAI 的调用信息：

- `OPENAI_LLM_URL`: Azure Chat Completions URL（含 `api-version`）
- `OPENAI_LLM_TOKEN`: Bearer Token

## Usage

输出人类可读文本（默认）：

```bash
OPENAI_LLM_URL="..." OPENAI_LLM_TOKEN="..." ./websearch -query "react documentation 2026"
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
