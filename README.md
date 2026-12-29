# Claude 孟婆汤 · claude-mengpo

换个账号，手里的项目接着做。

一个小型的 Claude Code 命令行工具。先列出要清理的缓存，确认后调用 Claude Code 退出当前账号、清理缓存，再打开登录流程。无需把密码或令牌交给孟婆汤。

## 快速开始

从 [Releases](https://github.com/shellus/claude-mengpo/releases/latest) 下载与你的系统和 CPU 匹配的压缩包，按 SHA256SUMS 校验后解压。Windows 选 windows，macOS 选 darwin，Linux 选 linux。Intel 和 AMD 64 位选 amd64，Apple 芯片选 arm64。

先保存工作并关闭其他 Claude Code 会话。在解压目录运行以下命令，Windows PowerShell 请将 `./claude-mengpo` 写成 `.\claude-mengpo.exe`。

```sh
./claude-mengpo switch          # 先看计划，不修改文件
./claude-mengpo switch --yes    # 退出、清缓存、登录
./claude-mengpo status          # 核对当前账号
```

也可使用 Go 1.25 或更高版本安装。

```sh
go install github.com/shellus/claude-mengpo@latest
```

## 需要清什么，由你决定

| 命令 | 作用 |
| --- | --- |
| `scan` | 显示配置路径、匹配的文件和总字节数 |
| `clean` | 仅预览缓存清单，添加 `--yes` 删除 |
| `logout` | 仅预览退出操作，添加 `--yes` 执行 |
| `switch` | 仅预览换号计划，添加 `--yes` 执行 |
| `verify` | 有匹配缓存时返回非零状态，不检查账号 |
| `status` | 调用 `claude auth status --text`，输出可能包含邮箱 |
| `version` | 显示构建版本 |

缓存根目录为 `~/.claude/cache`。指定 `CLAUDE_CONFIG_DIR` 时使用该绝对目录下的 `cache`。仅删除以下普通文件，删除后不进回收站。

- `changelog.md`
- `my-closed-issues.json`
- `model-catalog/*.json`，仅该层

工具不直接修改凭据、项目、历史会话、技能或设备标识。登录和退出由 PATH 中的 `claude` 完成，请先确认 `claude auth --help` 可用。仅支持 Claude Code，不处理桌面版、浏览器或远端数据，也不能消除服务端账号关联。独立社区项目，与 Anthropic 无隶属关系。

## 失败时怎么办

- 退出失败会停止后续步骤。已退出但清理或登录失败时，可执行 `claude auth login` 恢复登录，已删除的缓存不会回滚。
- 检测到常见 API 密钥、代理端点或云提供商环境变量时，换号会停止。请先核对当前终端及 Claude Code 的认证设置。
- 客户端运行后可能重建缓存。要单独验证清理效果，请在重新启动客户端前运行 `clean --yes` 和 `verify`。

[开发与验证](AGENTS.md) · [MIT License](LICENSE)
