package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type report struct {
	out      io.Writer
	apply    bool
	count    int
	failures []error
}

func (r *report) check(err error) {
	if err != nil {
		r.failures = append(r.failures, err)
		fmt.Fprintln(r.out, "失败", err)
	}
}

func (r *report) item(path string, fn func() error) {
	r.count++
	fmt.Fprintf(r.out, "  %q\n", path)
	if r.apply {
		r.check(fn())
	}
}

func (r *report) remove(dir, name string, tree bool) {
	root, err := openDir(dir)
	if err != nil {
		r.check(err)
		return
	}
	if root == nil {
		return
	}
	defer root.Close()
	info, err := root.Lstat(name)
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		r.check(err)
		return
	}
	path := filepath.Join(dir, name)
	if info.Mode()&os.ModeSymlink != 0 || (tree && !info.IsDir()) || (!tree && !info.Mode().IsRegular()) {
		r.check(fmt.Errorf("跳过链接或类型异常的路径 %q", path))
		return
	}
	r.item(path, func() error {
		if tree {
			return root.RemoveAll(name)
		}
		return root.Remove(name)
	})
}

func openDir(dir string) (*os.Root, error) {
	if !filepath.IsAbs(dir) || filepath.Dir(dir) == dir {
		return nil, fmt.Errorf("无效目录 %q", dir)
	}
	info, err := os.Lstat(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("拒绝非目录或链接 %q", dir)
	}
	return os.OpenRoot(dir)
}

// Preserve unrelated JSON fields, including numeric values larger than 2^53.
func resetJSON(data []byte, credentials bool) ([]byte, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if fields == nil {
		return nil, errors.New("需要 JSON 对象")
	}
	before := len(fields)
	if credentials {
		delete(fields, "claudeAiOauth")
	} else {
		for _, key := range strings.Fields("oauthAccount knownAccounts firstStartTime claudeCodeFirstTokenDate hasAvailableSubscription hasCompletedOnboarding clientDataCacheSlots groveConfigCache passesEligibilityCache trainingConsentSettledAt additionalModelOptionsCache additionalModelOptionsAnsweredAt additionalModelCostsCache modelAccessCache orgModelDefaultCache autoCompactWindowsCache privacyCheckupCache apiCreditLinkStatusCache feedbackSurveyState autoDefaultNoticeOnAccount") {
			delete(fields, key)
		}
		for key := range fields {
			if strings.HasPrefix(key, "cached") {
				delete(fields, key)
			}
		}
	}
	if len(fields) == before {
		return nil, nil
	}
	if credentials && len(fields) == 0 {
		return []byte{}, nil
	}
	return json.MarshalIndent(fields, "", "  ")
}

func (r *report) config(dir, name string) {
	path := filepath.Join(dir, name)
	root, err := openDir(dir)
	if err != nil {
		r.check(err)
		return
	}
	if root == nil {
		return
	}
	defer root.Close()
	info, err := root.Lstat(name)
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		r.check(err)
		return
	}
	if !info.Mode().IsRegular() {
		r.check(fmt.Errorf("异常配置路径 %q", path))
		return
	}
	data, err := root.ReadFile(name)
	if err != nil {
		r.check(err)
		return
	}
	next, err := resetJSON(data, name == ".credentials.json")
	if err != nil {
		r.check(fmt.Errorf("%s 格式异常，保留原文件", path))
		return
	}
	if next == nil {
		return
	}
	r.item(path, func() error {
		now, err := root.ReadFile(name)
		if err != nil {
			return err
		}
		if !bytes.Equal(now, data) {
			return fmt.Errorf("%s 已变化", path)
		}
		if len(next) == 0 {
			return root.Remove(name)
		}
		temp := fmt.Sprintf(".mengpo-%d.tmp", os.Getpid())
		f, err := root.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		defer root.Remove(temp)
		_, err = f.Write(next)
		if err == nil {
			err = f.Sync()
		}
		closeErr := f.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		return root.Rename(temp, name)
	})
}

func (r *report) code(dir string, defaultDir bool) {
	root, err := openDir(dir)
	if err != nil {
		r.check(err)
		return
	}
	if defaultDir {
		r.config(filepath.Dir(dir), ".claude.json")
		r.config(filepath.Dir(dir), ".claude.json.backup")
	}
	if root == nil {
		return
	}
	defer root.Close()
	if r.apply && !defaultDir && filepath.Base(dir) != ".claude" {
		if _, e := root.Lstat(".claude.json"); e != nil {
			if _, e = root.Lstat(".credentials.json"); e != nil {
				r.check(errors.New("自定义目录缺少 Claude 配置，拒绝重置"))
				return
			}
		}
	}
	for _, n := range []string{".claude.json", ".claude.json.backup", ".credentials.json"} {
		r.config(dir, n)
	}
	backups := filepath.Join(dir, "backups")
	b, e := openDir(backups)
	r.check(e)
	if b != nil {
		defer b.Close()
		list, e := os.ReadDir(backups)
		r.check(e)
		for _, f := range list {
			if strings.HasPrefix(f.Name(), ".claude.json.backup.") {
				r.config(backups, f.Name())
			}
		}
	}
	for _, n := range []string{"cache", "debug", "telemetry"} {
		r.remove(dir, n, true)
	}
	for _, n := range strings.Fields("daemon-auth-cooldown daemon-auth-status.json daemon.log remote-settings.json.signature-iat.json policy-limits.json.signature-iat.json stats-cache.json") {
		r.remove(dir, n, false)
	}
}

func execute(out io.Writer, apply, verify bool, scan func(*report)) error {
	before := &report{out: out}
	scan(before)
	fmt.Fprintf(out, "待处理 %d 项，检查失败 %d 项\n", before.count, len(before.failures))
	if len(before.failures) > 0 {
		return errors.Join(before.failures...)
	}
	if verify && before.count > 0 {
		return errors.New("仍有残留")
	}
	if !apply || before.count == 0 {
		return nil
	}
	work := &report{out: out, apply: true}
	fmt.Fprintln(out, "执行清理")
	scan(work)
	after := &report{out: out}
	scan(after)
	fmt.Fprintf(out, "执行前 %d 项，剩余 %d 项，失败 %d 项\n", before.count, after.count, len(work.failures)+len(after.failures))
	if after.count > 0 {
		after.check(errors.New("仍有残留"))
	}
	return errors.Join(append(work.failures, after.failures...)...)
}

func (r *report) empty(dir string) {
	entries, e := os.ReadDir(dir)
	if e == nil && len(entries) == 0 {
		r.item(dir, func() error { return os.Remove(dir) })
	}
}
