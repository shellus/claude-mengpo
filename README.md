# Claude 孟婆汤 · claude-mengpo

换个账号，手里的项目接着做。

清理 Claude Code 本地账号数据、历史配置和日志，或卸载 Claude Desktop 并检查残留。默认只预览，添加 `--yes` 才会写入。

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

## 重置 Claude Code

先保存工作，关闭其他客户端和后台任务。使用系统钥匙串时先运行 `claude-mengpo logout --yes`，由客户端退出。下面的重置只处理文件，客户端已卸载也可使用。

```sh
./claude-mengpo reset
./claude-mengpo reset --yes
./claude-mengpo verify reset
```

- 清理默认用户目录及配置目录中的 `.claude.json`、`.claude.json.backup` 和配置目录下 `backups/.claude.json.backup.*` 里的账号列表、登录信息、引导状态和缓存字段。保留其余字段，包括项目和 MCP 配置。
- 仅移除 `.credentials.json` 的 Claude OAuth 项，其他服务凭据保留。删除整个 `cache`、`debug`、`telemetry`，以及守护进程日志、登录状态、策略签名时间和统计缓存。保留 settings.json、技能、项目、对话和文件历史。
- 设置 `CLAUDE_CONFIG_DIR` 后，仅处理该目录内的数据。重置不修改设备标识或系统钥匙串。默认配置目录为 `~/.claude`。
- 预检发现损坏的 JSON 会中止。每个配置文件单独替换，整个操作无法回滚。复查仅覆盖上述范围。

## 桌面版

**以下操作会永久删除桌面版数据，包括 Cowork 本地任务和文件。先导出需要的内容并关闭桌面版。** 独立 Claude Code 不在卸载范围内。

```sh
./claude-mengpo uninstall        # 预览卸载和数据清理
./claude-mengpo uninstall --yes  # 执行
./claude-mengpo desktop --yes    # 若已卸载，只清理残留
./claude-mengpo verify desktop   # 复查
```

| 平台 | 支持范围 |
| --- | --- |
| Windows | 当前用户 Claude Appx、Cowork 服务检查、Claude-Data、Claude-3p、漫游配置、用户日志、空的 claude 协议注册项和 Cowork 服务日志。旧版安装器需先自行卸载。 |
| macOS | Applications 目录中包标识匹配的 Claude.app，用户目录下的 Claude 应用支持文件、日志、缓存和偏好文件。 |
| Linux | 先用原包管理器卸载，desktop 只清理 ~/.config/Claude 和 ~/.cache/Claude。 |

重置或卸载执行后自动复查，失败会列出路径并返回非零退出码。Windows 系统日志可能需要管理员权限。程序不会主动提权、结束进程或清空回收站。

## 轻量清理和换号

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

轻量清理不改凭据。登录和退出由 PATH 中的 `claude` 完成，请先确认 `claude auth --help` 可用。工具不处理浏览器和远端数据。独立社区项目，与 Anthropic 无隶属关系。

## 失败时怎么办

- 退出失败会停止后续步骤。已退出但清理或登录失败时，可执行 `claude auth login` 恢复登录，已删除的缓存不会回滚。
- 检测到常见 API 密钥、代理端点或云提供商环境变量时，换号会停止。请先核对当前终端及 Claude Code 的认证设置。
- 客户端运行后可能重建缓存。要单独验证清理效果，请在重新启动客户端前运行 `clean --yes` 和 `verify`。

[开发与验证](AGENTS.md) · [MIT License](LICENSE)
