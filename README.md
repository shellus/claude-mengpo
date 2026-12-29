# Claude 孟婆汤

**清理 Claude Code 和 Claude Desktop 留在电脑上的数据。** 支持 Windows、macOS 和 Linux。整个工具只有一个 Python 脚本，使用 Python 3.10 或更高版本，无需安装第三方库。

退出 Claude Code 后，历史配置备份里可能还留着账号记录。卸载 Claude Desktop 后，应用数据和日志也可能还在。孟婆汤会列出这些文件，按你选择的范围清理，再报告哪些项目没清掉。

## Claude Code 会清理什么

**只清缓存**时，孟婆汤删除更新日志缓存 `changelog.md`、已关闭议题缓存 `my-closed-issues.json` 和模型目录 `model-catalog/` 第一层的 JSON 文件。登录状态、调试日志和其他缓存都保留。

**重置本地数据**时，清理范围扩大到以下内容。

| 类别 | 清理内容 | 处理方式 |
| --- | --- | --- |
| 账号记录 | 当前登录账号、历史账号列表、订阅状态、首次使用时间和引导状态 | 从配置及其历史备份中删除对应字段 |
| 登录凭据 | `.credentials.json` 中的 `claudeAiOauth` | 保留其他凭据，清理后为空才删除文件 |
| 客户端状态 | 模型访问权限缓存、组织默认模型缓存、额度状态、隐私检查缓存和以 `cached` 开头的顶层字段 | 从配置及其历史备份中删除对应字段 |
| 缓存和日志 | `cache/`、`debug/`、`telemetry/` | 删除这三个目录及其中的全部内容 |
| 后台进程 | `daemon.log`、`daemon-auth-status.json`、`daemon-auth-cooldown` | 删除日志、认证状态和冷却记录 |
| 其他缓存 | `stats-cache.json`、远程设置和策略限制的签名时间记录 | 删除对应文件 |

默认检查用户主目录和 `~/.claude/` 下的 `.claude.json`、`.claude.json.backup`，以及 `~/.claude/backups/.claude.json.backup.*`。指定 `CLAUDE_CONFIG_DIR` 后，只处理指定目录内的数据。

**保留的内容**包括项目文件、历史对话、文件修改历史、Skills、`CLAUDE.md`、`settings.json` 和 MCP 配置。重置只处理本地文件，不清空系统钥匙串、浏览器或云端数据。

## Claude Desktop 卸载与残留清理

桌面版可以单独清理。已经卸载应用的电脑也可以直接检查残留。独立安装的 Claude Code 不受影响。

> [!WARNING]
> **桌面版数据目录可能包含 Cowork 本地任务和文件。** 清理会永久删除这些内容，不经过回收站。请先导出需要保留的文件。

| 平台 | 应用卸载 | 清理范围 |
| --- | --- | --- |
| Windows | 当前用户的 Claude Appx 安装包 | `Claude-Data`、`Claude-3p`、漫游配置、桌面版日志、Cowork 服务日志和无子项的 Claude 协议注册项 |
| macOS | 系统或用户 Applications 目录中经标识核对的 `Claude.app` | 用户资源库中的 Claude 应用数据、日志、缓存和偏好文件 |
| Linux | 由原包管理器卸载 | `~/.config/Claude` 和 `~/.cache/Claude` |

Windows 上如果 Cowork 服务仍在，孟婆汤会停止清理桌面版数据。系统日志权限不足时会报告失败路径。

## 怎么知道清干净了

默认只预览。执行本地重置、桌面版卸载或残留清理后，孟婆汤会重新扫描所选范围，列出处理前的项目数、剩余项和失败项。复查仍有残留时，命令返回非零退出码。重新启动客户端后，部分缓存可能再次生成。

[下载 Python 脚本](https://github.com/shellus/claude-mengpo/releases/latest/download/claude_mengpo.py) · [安装与命令参考](https://github.com/shellus/claude-mengpo/blob/main/USAGE.md)
