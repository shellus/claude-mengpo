#!/usr/bin/env python3
"""Claude 孟婆汤 · 清理 Claude Code 和 Claude Desktop 的本地数据。"""

from __future__ import annotations

import argparse
import json
import os
import plistlib
import shutil
import stat
import subprocess
import sys
import tempfile
from collections.abc import Callable
from dataclasses import dataclass
from pathlib import Path

VERSION = "0.3.0"
FIELDS = {
    "oauthAccount",
    "knownAccounts",
    "firstStartTime",
    "claudeCodeFirstTokenDate",
    "hasAvailableSubscription",
    "hasCompletedOnboarding",
    "clientDataCacheSlots",
    "groveConfigCache",
    "passesEligibilityCache",
    "trainingConsentSettledAt",
    "additionalModelOptionsCache",
    "additionalModelOptionsAnsweredAt",
    "additionalModelCostsCache",
    "modelAccessCache",
    "orgModelDefaultCache",
    "autoCompactWindowsCache",
    "privacyCheckupCache",
    "apiCreditLinkStatusCache",
    "feedbackSurveyState",
    "autoDefaultNoticeOnAccount",
}
PROVIDERS = [
    "ANTHROPIC_API_KEY",
    "ANTHROPIC_AUTH_TOKEN",
    "CLAUDE_CODE_OAUTH_TOKEN",
    "ANTHROPIC_BASE_URL",
    "CLAUDE_CODE_USE_BEDROCK",
    "CLAUDE_CODE_USE_VERTEX",
    "CLAUDE_CODE_USE_FOUNDRY",
]


def directory(path):
    if not path.is_absolute() or path.parent == path or ".." in path.parts:
        raise ValueError(f"无效目录 {path}")
    return path


def inspect(path, tree=False):
    """Reject redirects, including Windows junctions, before touching a target."""
    directory(path)
    for part in [*reversed(path.parents), path]:
        if part.parent == part:
            continue
        try:
            info = part.lstat()
        except FileNotFoundError:
            return None
        if (
            stat.S_ISLNK(info.st_mode)
            or getattr(info, "st_file_attributes", 0)
            & stat.FILE_ATTRIBUTE_REPARSE_POINT
        ):
            raise ValueError(f"拒绝链接或重解析点 {part}")
        expected = stat.S_ISDIR if tree or part != path else stat.S_ISREG
        if not expected(info.st_mode):
            raise ValueError(f"路径类型不符 {part}")
    return info


@dataclass
class Step:
    label: str
    run: Callable
    size: int = 0
    required: bool = False


def check_same(path, before, tree):
    now = inspect(path, tree)
    if now and not os.path.samestat(before, now):
        raise ValueError(f"目标已改变 {path}")
    return now


def remove(plan, path, tree=False, required=False):
    info = inspect(path, tree)
    if not info:
        return

    def delete():
        if check_same(path, info, tree):
            if tree:
                shutil.rmtree(path)
            else:
                path.unlink()

    plan.append(Step(f"删除 {path}", delete, 0 if tree else info.st_size, required))


def reject_duplicates(pairs):
    obj = dict(pairs)
    if len(obj) != len(pairs):
        raise ValueError("重复字段")
    return obj


def config(plan, path):
    info = inspect(path)
    if not info:
        return
    data = path.read_bytes()
    try:
        obj = json.loads(data, object_pairs_hook=reject_duplicates)
        if not isinstance(obj, dict):
            raise TypeError()
    except (ValueError, TypeError):
        raise ValueError(f"配置格式异常，保留原文件 {path}") from None
    credentials = path.name == ".credentials.json"
    keys = (
        {"claudeAiOauth"}
        if credentials
        else FIELDS | {k for k in obj if k.startswith("cached")}
    )
    if not keys.intersection(obj):
        return
    for key in keys:
        obj.pop(key, None)
    if credentials and not obj:
        updated = None
    else:
        updated = json.dumps(obj, indent=2, allow_nan=False).encode() + b"\n"

    def save():
        if not check_same(path, info, False) or path.read_bytes() != data:
            raise ValueError(f"配置已变化 {path}")
        if updated is None:
            path.unlink()
            return
        name = None
        try:
            with tempfile.NamedTemporaryFile(
                dir=path.parent, prefix=".mengpo-", delete=False
            ) as temp:
                name = Path(temp.name)
                temp.write(updated)
                temp.flush()
                os.fsync(temp.fileno())
            os.replace(temp.name, path)
        finally:
            if name is not None:
                name.unlink(missing_ok=True)

    plan.append(Step(f"{'删除' if updated is None else '更新'} {path}", save))


def code_plan(reset):
    custom = os.getenv("CLAUDE_CONFIG_DIR")
    base = directory(Path(custom) if custom else Path.home() / ".claude")
    print("配置目录", base)
    plan = []
    cache = base / "cache"
    if not reset:
        for name in ("changelog.md", "my-closed-issues.json"):
            remove(plan, cache / name)
        catalog = cache / "model-catalog"
        if inspect(catalog, True):
            for path in sorted(catalog.iterdir()):
                if path.name.endswith(".json"):
                    remove(plan, path)
        return plan

    if not custom:
        for name in (".claude.json", ".claude.json.backup"):
            config(plan, base.parent / name)
    if not inspect(base, True):
        return plan
    for name in (".claude.json", ".claude.json.backup", ".credentials.json"):
        config(plan, base / name)
    backups = base / "backups"
    if inspect(backups, True):
        for path in sorted(backups.iterdir()):
            if path.name.startswith(".claude.json.backup."):
                config(plan, path)
    for name in ("cache", "debug", "telemetry"):
        remove(plan, base / name, tree=True)
    for name in (
        "daemon-auth-cooldown",
        "daemon-auth-status.json",
        "daemon.log",
        "remote-settings.json.signature-iat.json",
        "policy-limits.json.signature-iat.json",
        "stats-cache.json",
    ):
        remove(plan, base / name)
    if (
        custom
        and plan
        and base.name != ".claude"
        and not any(
            inspect(base / name) for name in (".claude.json", ".credentials.json")
        )
    ):
        raise ValueError("自定义目录缺少 Claude 配置，拒绝重置")
    return plan


def ps(script):
    exe = (
        directory(Path(os.environ["SystemRoot"]))
        / "System32/WindowsPowerShell/v1.0/powershell.exe"
    )
    prefix = "$ErrorActionPreference='Stop'; [Console]::OutputEncoding=[Text.Encoding]::UTF8; "
    proc = subprocess.run(
        [
            str(exe),
            "-NoProfile",
            "-NonInteractive",
            "-Command",
            prefix + script + "; exit 0",
        ],
        check=False,
        capture_output=True,
        encoding="utf-8",
        errors="replace",
    )
    if proc.returncode:
        raise ValueError(proc.stderr.strip() or "PowerShell 执行失败")
    return proc.stdout.strip()


APP = "$app=Get-AppxPackage -Name Claude | Where-Object PackageFamilyName -eq 'Claude_pzs8sxrjxfjjc'; "
SERVICE = (
    "if(Get-Service -Name CoworkVMService -ErrorAction SilentlyContinue){'service'}"
)
PROTOCOL = (
    r"$k=Get-Item -LiteralPath 'HKCU:\Software\Classes\claude' -ErrorAction SilentlyContinue; "
    "if($k -and $k.SubKeyCount -eq 0 -and $k.GetValue('') -eq 'URL:claude')"
)


def uninstall_windows():
    ps(APP + "if($app){$app | Remove-AppxPackage}")
    if ps(APP + "if($app){'installed'}") or ps(SERVICE):
        raise ValueError("桌面版或 Cowork 服务仍存在，停止清理")


def prune(path):
    if inspect(path, True) and not any(path.iterdir()):
        path.rmdir()


def windows_plan(plan, uninstall):
    if ps(
        r"if(Get-Process -Name Claude -ErrorAction SilentlyContinue | Where-Object "
        r"{ $_.Path -like '*WindowsApps*' -or $_.Path -like '*Programs\Claude*' }){'running'}"
    ):
        raise ValueError("请先关闭 Claude Desktop")
    if ps(APP + "if($app){'installed'}"):
        if not uninstall:
            raise ValueError("Claude Desktop 仍已安装，请使用 uninstall")
        plan.append(
            Step("卸载 Claude Desktop (Appx)", uninstall_windows, required=True)
        )
    elif ps(SERVICE):
        raise ValueError("Cowork 服务仍存在，停止清理")
    if ps(PROTOCOL + "{'found'}"):
        plan.append(
            Step(
                "删除 Claude 协议注册项",
                lambda: ps(PROTOCOL + "{Remove-Item -LiteralPath $k.PSPath}"),
            )
        )
    local = directory(Path(os.environ["LOCALAPPDATA"]))
    roaming = directory(Path(os.environ["APPDATA"]))
    system = directory(Path(os.environ["ProgramData"])) / "Claude"
    for path in (
        local / "Claude-Data",
        local / "Claude-3p",
        roaming / "Claude",
        local / "Claude/logs",
    ):
        remove(plan, path, tree=True)
    remove(plan, system / "Logs/cowork-service.log")
    for path in (local / "Claude", system / "Logs", system):
        if inspect(path, True) and (
            not any(path.iterdir())
            or any(step.label.startswith(f"删除 {path}{os.sep}") for step in plan)
        ):
            plan.append(Step(f"若为空则删除 {path}", lambda p=path: prune(p)))


def mac_app_dirs(home):
    return Path("/Applications"), home / "Applications"


def desktop_plan(uninstall):
    print("桌面版清理将永久删除 Cowork 本地任务和文件。")
    plan = []
    home = directory(Path.home())
    if sys.platform == "win32":
        windows_plan(plan, uninstall)
    elif sys.platform == "darwin":
        bundle = "com.anthropic.claudefordesktop"
        for apps in mac_app_dirs(home):
            app = apps / "Claude.app"
            if inspect(app, True):
                if not uninstall:
                    raise ValueError("Claude Desktop 仍已安装，请使用 uninstall")
                meta = app / "Contents/Info.plist"
                if (
                    not inspect(meta)
                    or plistlib.loads(meta.read_bytes()).get("CFBundleIdentifier")
                    != bundle
                ):
                    raise ValueError(f"应用标识不匹配 {app}")
                remove(plan, app, tree=True, required=True)
        lib = home / "Library"
        for folder in ("Application Support", "Logs", "Caches"):
            remove(plan, lib / folder / "Claude", tree=True)
        remove(plan, lib / "Preferences" / (bundle + ".plist"))
    elif sys.platform.startswith("linux"):
        if uninstall:
            raise ValueError("Linux 请先用原包管理器卸载，再使用 desktop")
        for folder in (".config", ".cache"):
            remove(plan, home / folder / "Claude", tree=True)
    else:
        raise ValueError("不支持的平台")
    return plan


def auth(action):
    exe = shutil.which("claude")
    if not exe:
        raise ValueError("找不到 claude 命令")
    args = [exe, "auth", action]
    if action == "status":
        args.append("--text")
    subprocess.run(args, check=True)


COMMANDS = {
    "scan": "预览轻量缓存清单",
    "clean": "清理轻量缓存",
    "reset": "清理本地账号记录、备份中的登录信息、缓存与日志",
    "desktop": "清理桌面版残留，含 Cowork 文件",
    "uninstall": "卸载桌面版并清理数据，含 Cowork 文件",
    "verify": "复查缓存，或指定 reset、desktop",
    "logout": "调用 Claude Code 退出登录",
    "switch": "退出登录、轻量清理、启动登录",
    "status": "显示 Claude Code 登录状态",
    "version": "显示版本",
}


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    parser.add_argument("--version", action="version", version=VERSION)
    commands = parser.add_subparsers(dest="action", metavar="命令")
    for name, description in COMMANDS.items():
        cmd = commands.add_parser(
            name, help=description, description=description, allow_abbrev=False
        )
        if name == "verify":
            cmd.add_argument("scope", nargs="?", choices=["reset", "desktop"])
        elif name not in ("version", "status", "scan"):
            cmd.add_argument("--yes", action="store_true", help="执行修改，默认只预览")
    commands.add_parser("help", help="显示帮助")
    args = parser.parse_args(argv)
    action = args.action
    apply = getattr(args, "yes", False)
    if not action or action == "help":
        parser.print_help()
        return 0
    if action == "version":
        print(VERSION)
        return 0
    if action in ("logout", "status"):
        if apply or action == "status":
            auth(action)
        else:
            print("预览 · claude auth logout")
        return 0
    if action == "switch":
        for key in PROVIDERS:
            if os.getenv(key):
                raise ValueError(f"请先检查环境配置 {key}")
        print("退出登录 → 轻量清理 → 启动登录")

    def scan():
        scope = args.scope if action == "verify" else action
        if scope in ("desktop", "uninstall"):
            return desktop_plan(scope == "uninstall")
        return code_plan(scope == "reset")

    plan = scan()
    for step in plan:
        print(" ", step.label)
    print(f"待处理 {len(plan)} 项")
    if action in ("scan", "clean", "switch"):
        print(f"共 {sum(step.size for step in plan)} 字节")
    if not apply:
        if hasattr(args, "yes"):
            print("仅预览，添加 --yes 才执行。")
        return int(action == "verify" and bool(plan))
    if action == "switch":
        auth("logout")
    failures = 0
    for step in plan:
        try:
            step.run()
        except (OSError, ValueError) as exc:
            failures += 1
            print(f"失败 · {step.label} · {exc}", file=sys.stderr)
            if step.required:
                break
    left = scan()
    for step in left:
        print("残留", step.label)
    print(f"执行前 {len(plan)} 项，剩余 {len(left)} 项，失败 {failures} 项")
    if left or failures:
        return 1
    if action == "switch":
        auth("login")
    return 0


if __name__ == "__main__":
    if sys.platform == "win32":
        for stream in (sys.stdout, sys.stderr):
            stream.reconfigure(encoding="utf-8")
    try:
        sys.exit(main())
    except (
        ValueError,
        OSError,
        KeyError,
        subprocess.CalledProcessError,
        plistlib.InvalidFileException,
    ) as error:
        sys.exit(f"失败 · {error}")
