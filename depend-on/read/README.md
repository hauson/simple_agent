# read (Go)

Golang 版本的 `Read` 工具：参考 `claude-code` 的 `FileReadTool` 行为，实现 **按行读取** + **cat -n 风格行号** 的输出。

对齐 `tools.json` 的关键点：

- `file_path` 必须是绝对路径
- 默认从文件开头读取最多 2000 行
- 可通过 `offset`（起始行号，1 开始）和 `limit`（行数）做范围读取
- 输出为 `cat -n` 风格：`%6d\t<line>`（右对齐 6 位 + TAB）
- 单行超过 2000 字符会被截断，并追加 `…`

## Build

在本仓库根目录执行：

```bash
mkdir -p /tmp/gocache /tmp/gomodcache
(cd depend-on/read && \
  GOCACHE=/tmp/gocache GOMODCACHE=/tmp/gomodcache \
  go build -o ../../tools/read/read ./cmd/read)
```

## Usage

flags 模式：

```bash
./tools/read/read -file-path /abs/path/file.txt
./tools/read/read -file-path /abs/path/file.txt -offset 120 -limit 50
```

stdin JSON 模式（与 `tools.json` 参数形态一致）：

```bash
printf '%s' '{"file_path":"/abs/path/file.txt","offset":120,"limit":50}' \
  | ./tools/read/read -input json
```
