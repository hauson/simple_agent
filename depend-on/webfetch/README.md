# webfetch (Go)

Golang 版本的 `WebFetch`：拉取 URL → (HTML→Markdown) → 可选用 LLM 按 prompt 提取信息。

## Build

```bash
cd webfetch
go build -o webfetch ./cmd/webfetch
```

## Usage

```bash
export OPENAI_LLM_URL='https://your-endpoint/chat/completions'
export OPENAI_LLM_TOKEN='your-token'

只抓取并输出 Markdown（不走 LLM）：
```

```bash
./webfetch -url "https://example.com" -raw
```

抓取并用 LLM 处理（LLM 配置已从 `agent.sh` 写死在代码里）：

```bash
./webfetch -url "https://example.com" -prompt "总结要点" -output result
```

输出完整 JSON（字段对齐 `tools.raw.json` 里 `WebFetch` 的 output schema）：

```bash
./webfetch -url "https://example.com" -prompt "提取标题" -output json
```

## 说明

- 本工具不读取任何 LLM 环境变量；Azure OpenAI 的 `URL/TOKEN/MODEL` 直接硬编码在 `webfetch/internal/llm/fixed_azure.go`（与 `agent.sh` 一致）。
- 运行过程中不会写入任何文件（无缓存、无二进制落盘）。输出只写 `stdout`。
