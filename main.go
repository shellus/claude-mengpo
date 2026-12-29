package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var providerKeys = []string{"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "CLAUDE_CODE_OAUTH_TOKEN", "ANTHROPIC_BASE_URL", "CLAUDE_CODE_USE_BEDROCK", "CLAUDE_CODE_USE_VERTEX", "CLAUDE_CODE_USE_FOUNDRY"}
var version = "dev"

const usage = `Claude 孟婆汤 · Claude Code 账号切换与缓存清理
  claude-mengpo reset [--yes]    重置 Code 本地账号、备份和缓存日志
  claude-mengpo desktop [--yes]  清理桌面版残留（含 Cowork 文件）
  claude-mengpo uninstall [--yes] 卸载桌面版并清理数据（含 Cowork 文件）
  claude-mengpo verify reset|desktop  复查残留
  claude-mengpo scan             预览可清理的缓存
  claude-mengpo clean [--yes]    清理缓存
  claude-mengpo switch [--yes]   退出、清理缓存、重新登录
  claude-mengpo logout [--yes]   退出当前账号
  claude-mengpo verify           检查缓存是否清空
  claude-mengpo status           显示 Claude Code 登录状态
  claude-mengpo version          显示版本
所有修改命令默认只预览，添加 --yes 才执行。`

func main() {
	if err := run(os.Args[1:], os.Stdout, auth); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func auth(action string) error {
	args := []string{"auth", action}
	if action == "status" {
		args = append(args, "--text")
	}
	cmd := exec.Command("claude", args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("claude auth %s 失败 (%w)", action, err)
	}
	return nil
}

func run(args []string, out io.Writer, call func(string) error) error {
	if len(args) == 0 {
		fmt.Fprintln(out, usage)
		return nil
	}
	action := args[0]
	verifyScope := action == "verify" && len(args) == 2 && (args[1] == "reset" || args[1] == "desktop")
	if verifyScope {
		action = args[1]
	}
	extended := action == "reset" || action == "desktop" || action == "uninstall"
	apply := len(args) == 2 && args[1] == "--yes"
	if !verifyScope && len(args) > 1 && (!apply || (!extended && action != "clean" && action != "switch" && action != "logout")) {
		return errors.New(usage)
	}
	switch action {
	case "help", "--help", "-h":
		fmt.Fprintln(out, usage)
		return nil
	case "version", "--version":
		fmt.Fprintln(out, version)
		return nil
	case "status":
		return call("status")
	case "logout":
		if apply {
			return call("logout")
		}
		fmt.Fprintln(out, "预览 · claude auth logout")
		return nil
	case "desktop", "uninstall":
		return execute(out, apply, verifyScope, func(r *report) { desktop(r, action == "uninstall") })
	case "reset", "scan", "verify", "clean", "switch":
	default:
		return errors.New(usage)
	}
	if action == "switch" {
		for _, key := range providerKeys {
			if os.Getenv(key) != "" {
				return fmt.Errorf("检测到 %s，无法确认登录方式，请先检查环境配置", key)
			}
		}
		fmt.Fprintln(out, "计划 · 退出当前账号 → 清理缓存 → 登录另一个账号")
	}
	dir := os.Getenv("CLAUDE_CONFIG_DIR")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		dir = filepath.Join(home, ".claude")
	}
	if !filepath.IsAbs(dir) || filepath.Dir(filepath.Clean(dir)) == filepath.Clean(dir) {
		return errors.New("请指定非根目录的绝对配置路径")
	}
	fmt.Fprintln(out, "配置目录", dir)
	if action == "reset" {
		return execute(out, apply, verifyScope, func(r *report) { r.code(filepath.Clean(dir), os.Getenv("CLAUDE_CONFIG_DIR") == "") })
	}
	cache, files, size, err := plan(dir)
	if err != nil {
		return err
	}
	if cache != nil {
		defer cache.Close()
	}
	fmt.Fprintf(out, "缓存清单 · %d 个文件，共 %d 字节\n", len(files), size)
	for _, f := range files {
		fmt.Fprintf(out, "  %q\n", f.name)
	}
	if action == "verify" && len(files) > 0 {
		return errors.New("仍有可清理缓存")
	}
	if !apply {
		if action == "switch" || action == "clean" {
			fmt.Fprintln(out, "仅预览。确认后加 --yes 执行。")
		}
		return nil
	}
	if action == "switch" {
		if err := call("logout"); err != nil {
			return err
		}
	}
	for _, f := range files {
		info, err := cache.Lstat(f.name)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !os.SameFile(info, f.info) {
			return fmt.Errorf("文件已变化，停止清理 %q", f.name)
		}
		if err = cache.Remove(f.name); err != nil {
			return err
		}
	}
	fmt.Fprintln(out, "已处理清单中的缓存。")
	if action == "switch" {
		return call("login")
	}
	return nil
}

type entry struct {
	name string
	info os.FileInfo
}

func plan(dir string) (*os.Root, []entry, int64, error) {
	path := filepath.Join(dir, "cache")
	for _, p := range []string{dir, path, filepath.Join(path, "model-catalog")} {
		info, err := os.Lstat(p)
		if errors.Is(err, os.ErrNotExist) {
			break
		}
		if err != nil {
			return nil, nil, 0, err
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return nil, nil, 0, fmt.Errorf("拒绝链接或非目录 %q", p)
		}
	}
	root, err := os.OpenRoot(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil, 0, nil
	}
	if err != nil {
		return nil, nil, 0, err
	}
	names := []string{"changelog.md", "my-closed-issues.json"}
	listing, err := os.ReadDir(filepath.Join(path, "model-catalog"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		root.Close()
		return nil, nil, 0, err
	}
	for _, item := range listing {
		if strings.HasSuffix(item.Name(), ".json") {
			names = append(names, filepath.Join("model-catalog", item.Name()))
		}
	}
	var files []entry
	var size int64
	for _, name := range names {
		info, err := root.Lstat(name)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			root.Close()
			return nil, nil, 0, err
		}
		if info.Mode().IsRegular() {
			files = append(files, entry{name, info})
			size += info.Size()
		}
	}
	return root, files, size, nil
}
