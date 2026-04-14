# skill (Go)

Golang 版本的 `Skill`：从本地 `skills/` 目录加载 `SKILL.md`，按 Claude Code 的规则做 `$ARGUMENTS` 参数替换，然后输出结果（可选 JSON）。

## Build

```bash
cd skill
go build -o skill ./cmd/skill
```

## Usage

列出可用技能：

```bash
./skill -list
./skill -list -output json
```

执行/展开一个技能（把 args 替换进 `$ARGUMENTS` / `$0` / `$ARGUMENTS[0]` 等占位符）：

```bash
./skill -skill pdf-to-word -args "in.pdf out.docx"
./skill pdf-to-word "in.pdf out.docx"
./skill -skill pdf-to-word -args "in.pdf out.docx" -output json
```

指定 skills 根目录（默认会尝试 `./skills`，不存在则尝试 `../skills`；也可用环境变量 `IAGENT_SKILLS_DIR`）：

```bash
./skill -skills-dir ../skills -list
```

