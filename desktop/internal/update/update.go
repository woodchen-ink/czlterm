// Package update 检查并安装新版本。
//
// 版本来源是 CZL Connect「发布下载」: CI 按 tag 在 GitHub 发布安装包, Connect 发布源 czlterm
// 按别名对外分发, 版本清单 latest.json 带各安装包的大小与 SHA-256。
// 下载后必须校验大小与哈希才会运行安装包 —— 自更新是以用户权限执行一个从网上拉下来的程序,
// 没有校验就等于给中间人留了一个任意代码执行的口子。
package update

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/woodchen-ink/czlterm/desktop/internal/paths"
)

// Slug 是 CZL Connect 发布源的下载标识。
const Slug = "czlterm"

const connectBase = "https://connect.czl.net"

// 对外页面: 下载页按访客系统给出安装包, 更新日志页列出全部正式版。
const (
	DownloadPage  = connectBase + "/download/" + Slug
	ChangelogPage = connectBase + "/changelog/" + Slug
)

// manifestURL 是最新正式版的版本清单; 测试里替换成本地服务。
var manifestURL = connectBase + "/dl/" + Slug + "/latest.json"

// ChecksumAlias 是哈希清单的别名, 格式同 sha256sum 输出; 只在清单缺 sha256 字段时使用。
const ChecksumAlias = "SHA256SUMS"

// ErrNoRelease 表示还没有可用的正式版。
var ErrNoRelease = errors.New("no published release")

// Release 是一个可用版本。
type Release struct {
	Version     string    `json:"version"`
	Notes       string    `json:"notes"`
	URL         string    `json:"url"`
	PublishedAt time.Time `json:"publishedAt"`
	// AssetName / AssetURL 是本平台的安装包, 为空表示该版本没有本平台的包。
	AssetName string `json:"assetName"`
	AssetURL  string `json:"assetUrl"`
	AssetSize int64  `json:"assetSize"`
	sha256    string
	sumsURL   string
}

var client = &http.Client{Timeout: 30 * time.Second}

type manifestAsset struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
	URL    string `json:"url"`
}

// Latest 查询最新的正式发布。
func Latest(ctx context.Context) (*Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, manifestURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "czlterm-updater")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("check release: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, manifestError(resp)
	}

	var body struct {
		Tag         string                   `json:"tag"`
		Notes       string                   `json:"notes"`
		Prerelease  bool                     `json:"prerelease"`
		PublishedAt time.Time                `json:"publishedAt"`
		Aliases     map[string]manifestAsset `json:"aliases"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&body); err != nil {
		return nil, fmt.Errorf("decode release: %w", err)
	}
	if body.Prerelease || body.Tag == "" {
		return nil, ErrNoRelease
	}

	r := &Release{Version: body.Tag, Notes: body.Notes, URL: ChangelogPage, PublishedAt: body.PublishedAt}
	if a, ok := body.Aliases[platformAlias()]; ok && a.URL != "" {
		r.AssetName, r.AssetURL, r.AssetSize, r.sha256 = a.Name, a.URL, a.Size, strings.ToLower(a.SHA256)
	}
	if a, ok := body.Aliases[ChecksumAlias]; ok {
		r.sumsURL = a.URL
	}
	return r, nil
}

// manifestError 按 Connect 的错误体 {"error": "..."} 区分「还没有正式版」与其它失败。
func manifestError(resp *http.Response) error {
	var e struct {
		Error string `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&e)
	if resp.StatusCode == http.StatusNotFound && e.Error == "release_not_found" {
		return ErrNoRelease
	}
	if e.Error != "" {
		return fmt.Errorf("check release: HTTP %d %s", resp.StatusCode, e.Error)
	}
	return fmt.Errorf("check release: HTTP %d", resp.StatusCode)
}

// platformAlias 是本平台安装包在发布源里的别名, 与 Connect 后台的别名配置一致。
func platformAlias() string {
	switch runtime.GOOS {
	case "windows":
		// CI 只构建 amd64 安装包, 别名 windows 指向 czlterm-amd64-installer.exe。
		if runtime.GOARCH == "amd64" {
			return "windows"
		}
	case "darwin":
		// macOS 用 .app 的 zip 包原地替换; 别名 macos 的 DMG 只给首次安装的用户下载。
		return "macos_update"
	}
	return ""
}

// Newer 报告 latest 是否比 current 新。current 为 dev 等非版本号时不提示更新。
func Newer(latest, current string) bool {
	l, ok1 := parse(latest)
	c, ok2 := parse(current)
	if !ok1 || !ok2 {
		return false
	}
	for i := range 3 {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

func parse(v string) ([3]int, bool) {
	var out [3]int
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// Download 下载本平台的安装包到临时目录并校验 SHA-256, 返回文件路径。
// progress 以已下载字节数回调, 可为 nil。
func Download(ctx context.Context, r *Release, progress func(done, total int64)) (string, error) {
	if r.AssetURL == "" {
		return "", errors.New("this release has no installer for this platform")
	}
	// 清单的 sha256 是 GitHub 为附件算的摘要; 早期附件没有时退回 SHA256SUMS。两者都没有就不装。
	want := r.sha256
	if len(want) != 64 {
		if r.sumsURL == "" {
			return "", errors.New("release has no checksum; refusing to install an unverified file")
		}
		var err error
		if want, err = expectedSum(ctx, r.sumsURL, r.AssetName); err != nil {
			return "", err
		}
	}

	// 下载到安装根目录的 cache/updates, 不散落到系统临时目录。每次清空重来, 不留旧安装包。
	base, err := paths.Cache("updates")
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "download")
	_ = os.RemoveAll(dir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, r.AssetName)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.AssetURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "czlterm-updater")
	dl := &http.Client{} // 大文件不设总超时, 由 ctx 控制取消
	resp, err := dl.Do(req)
	if err != nil {
		return "", fmt.Errorf("download: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download: HTTP %d", resp.StatusCode)
	}

	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	counter := &countingWriter{total: resp.ContentLength, progress: progress}
	_, err = io.Copy(io.MultiWriter(f, hash, counter), resp.Body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.RemoveAll(dir)
		return "", fmt.Errorf("download: %w", err)
	}

	if r.AssetSize > 0 && counter.done != r.AssetSize {
		os.RemoveAll(dir)
		return "", fmt.Errorf("size mismatch for %s", r.AssetName)
	}
	if got := hex.EncodeToString(hash.Sum(nil)); !strings.EqualFold(got, want) {
		os.RemoveAll(dir)
		return "", fmt.Errorf("checksum mismatch for %s", r.AssetName)
	}
	return path, nil
}

func expectedSum(ctx context.Context, url, name string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "czlterm-updater")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("download checksums: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download checksums: HTTP %d", resp.StatusCode)
	}
	sc := bufio.NewScanner(io.LimitReader(resp.Body, 1<<20))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == name && len(fields[0]) == 64 {
			return fields[0], nil
		}
	}
	return "", fmt.Errorf("no checksum listed for %s", name)
}

type countingWriter struct {
	done, total int64
	progress    func(done, total int64)
	last        time.Time
}

func (c *countingWriter) Write(p []byte) (int, error) {
	c.done += int64(len(p))
	if c.progress != nil && (time.Since(c.last) > 200*time.Millisecond || c.done == c.total) {
		c.last = time.Now()
		c.progress(c.done, c.total)
	}
	return len(p), nil
}
