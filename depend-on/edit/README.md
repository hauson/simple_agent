# edit (Go)

Golang 版本的 `Edit` 工具：参考 `claude-code` 的 `FileEditTool` 逻辑，对文件执行 **精确字符串替换**（非正则）。

特性（对齐 claude-code 的关键行为）：

- 支持 curly quotes（“ ” ‘ ’）↔ straight quotes（" '）的匹配，并尽量保持文件原有引号风格
- `replace_all=false` 时要求匹配唯一；否则报错
- `new_string==""` 的删除场景：若 `old_string` 后面紧跟换行，会一并删除换行（避免留下空行）
- 非 `.md/.mdx` 文件会对 `new_string` 每行做 trailing whitespace 去除（保持与 claude-code 一致）

## Build

在本仓库根目录执行：

```bash
mkdir -p /tmp/gocache /tmp/gomodcache
GOCACHE=/tmp/gocache GOMODCACHE=/tmp/gomodcache \
  go build -o tools/edit/edit ./depend-on/edit/cmd/edit
```

## Usage

直接用 flags：

```bash
./tools/edit/edit -file-path /abs/path/file.txt -old-string "foo" -new-string "bar"
./tools/edit/edit -file-path /abs/path/file.txt -old-string "foo" -new-string "bar" -replace-all
```

从 stdin 读 `tools.json` 形态的 JSON（更适合包含换行的大字符串）：

```bash
printf '%s' '{"file_path":"/abs/path/file.txt","old_string":"foo","new_string":"bar","replace_all":false}' \
  | ./tools/edit/edit -input json
```

