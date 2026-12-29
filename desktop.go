package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func powershell(script string) (string, error) {
	exe := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	if !filepath.IsAbs(exe) {
		return "", errors.New("无法定位 PowerShell")
	}
	data, err := exec.Command(exe, "-NoProfile", "-NonInteractive", "-Command", "$ErrorActionPreference='Stop'; [Console]::OutputEncoding=[Text.Encoding]::UTF8; "+script+"; exit 0").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("PowerShell %w %s", err, data)
	}
	return strings.TrimSpace(string(data)), nil
}

const appQuery = "$app=Get-AppxPackage -Name Claude | Where-Object PackageFamilyName -eq 'Claude_pzs8sxrjxfjjc'; "
const protocolQuery = "$k=Get-Item -LiteralPath 'HKCU:\\Software\\Classes\\claude' -ErrorAction SilentlyContinue; if($k -and $k.SubKeyCount -eq 0 -and $k.GetValue('') -eq 'URL:claude')"

func windowsDesktop(r *report, uninstall bool, ps func(string) (string, error)) {
	busy, err := ps("if(Get-Process -Name Claude -ErrorAction SilentlyContinue | Where-Object { $_.Path -like '*WindowsApps*' -or $_.Path -like '*Programs\\Claude*' }){'running'}")
	if err != nil {
		r.check(err)
		return
	}
	if busy != "" {
		r.check(errors.New("请先关闭 Claude 桌面版"))
		return
	}
	installed, err := ps(appQuery + "if($app){'installed'}")
	if err != nil {
		r.check(err)
		return
	}
	if installed != "" {
		if !uninstall {
			r.check(errors.New("Claude Desktop 仍已安装，请使用 uninstall"))
			return
		}
		r.item("Claude Desktop (Appx)", func() error {
			_, err := ps(appQuery + "if($app){$app | Remove-AppxPackage}; " + appQuery + "if($app){throw 'uninstall failed'}")
			return err
		})
		if len(r.failures) > 0 {
			return
		}
	}
	if installed == "" || r.apply {
		state, err := ps("if(Get-Service -Name CoworkVMService -ErrorAction SilentlyContinue){'service'}")
		if err != nil {
			r.check(err)
			return
		}
		if state != "" {
			r.check(errors.New("CoworkVMService 仍存在，停止清理"))
			return
		}
	}
	protocol, err := ps(protocolQuery + "{'found'}")
	if err != nil {
		r.check(err)
		return
	}
	if protocol != "" {
		r.item("HKCU/Software/Classes/claude", func() error {
			_, e := ps(protocolQuery + "{Remove-Item -LiteralPath $k.PSPath}")
			return e
		})
	}
	local := os.Getenv("LOCALAPPDATA")
	roaming := os.Getenv("APPDATA")
	if !filepath.IsAbs(local) || !filepath.IsAbs(roaming) {
		r.check(errors.New("缺少 AppData 目录"))
		return
	}
	for _, n := range []string{"Claude-Data", "Claude-3p"} {
		r.remove(local, n, true)
	}
	r.remove(roaming, "Claude", true)
	logs := filepath.Join(local, "Claude")
	r.remove(logs, "logs", true)
	r.empty(logs)
	program := os.Getenv("ProgramData")
	if filepath.IsAbs(program) {
		base := filepath.Join(program, "Claude")
		root, e := openDir(base)
		r.check(e)
		if root != nil {
			root.Close()
			r.remove(filepath.Join(base, "Logs"), "cowork-service.log", false)
			r.empty(filepath.Join(base, "Logs"))
			r.empty(base)
		}
	}
}

func desktop(r *report, uninstall bool) {
	fmt.Fprintln(r.out, "桌面版数据包含 Cowork 文件和本地任务，删除后无法恢复。")
	home, e := os.UserHomeDir()
	if e != nil {
		r.check(e)
		return
	}
	switch runtime.GOOS {
	case "windows":
		windowsDesktop(r, uninstall, powershell)
	case "darwin":
		for _, dir := range []string{"/Applications", filepath.Join(home, "Applications")} {
			app := filepath.Join(dir, "Claude.app")
			if _, err := os.Lstat(app); os.IsNotExist(err) {
				continue
			}
			id, err := exec.Command("/usr/libexec/PlistBuddy", "-c", "Print :CFBundleIdentifier", filepath.Join(app, "Contents/Info.plist")).Output()
			if err != nil || strings.TrimSpace(string(id)) != "com.anthropic.claudefordesktop" {
				r.check(fmt.Errorf("无法确认应用 %q", app))
				return
			}
			if !uninstall {
				r.check(errors.New("桌面版仍已安装，请使用 uninstall"))
				return
			}
			r.remove(dir, "Claude.app", true)
			if len(r.failures) > 0 {
				return
			}
		}
		for _, d := range []string{"Application Support", "Logs", "Caches"} {
			r.remove(filepath.Join(home, "Library", d), "Claude", true)
		}
		r.remove(filepath.Join(home, "Library", "Preferences"), "com.anthropic.claudefordesktop.plist", false)
	case "linux":
		if uninstall {
			r.check(errors.New("Linux 请先通过原包管理器卸载，再使用 desktop"))
			return
		}
		r.remove(filepath.Join(home, ".config"), "Claude", true)
		r.remove(filepath.Join(home, ".cache"), "Claude", true)
	default:
		r.check(errors.New("不支持的平台"))
	}
}
