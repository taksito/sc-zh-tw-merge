// 自動更新版：從 GitHub Releases（auto-latest）比對、下載每天自動產生的語言包
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const autoBase = "https://github.com/taksito/sc-zh-tw-merge/releases/download/auto-latest/"

type autoFile struct {
	Zip    string `json:"zip"`
	Sha256 string `json:"sha256"`
	Lines  int    `json:"lines"`
	Game   string `json:"game"`
}

type autoInfo struct {
	Built string              `json:"built"`
	Files map[string]autoFile `json:"files"`
}

var httpClient = &http.Client{Timeout: 90 * time.Second}

func httpGet(url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "StarProject/"+version)
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("連不上 GitHub：%v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("下載失敗（HTTP %d）：%s", resp.StatusCode, url)
	}
	return io.ReadAll(resp.Body)
}

func fetchAutoInfo() (*autoInfo, error) {
	b, err := httpGet(autoBase + "version.json")
	if err != nil {
		return nil, err
	}
	var a autoInfo
	if err := json.Unmarshal(b, &a); err != nil {
		return nil, fmt.Errorf("版本資訊讀不懂：%v", err)
	}
	return &a, nil
}

// 遊戲資料夾是 PTU 就用 PTU 版，其他（LIVE、EPTU…）用正式版
func channelOf(live string) string {
	if strings.EqualFold(filepath.Base(live), "PTU") {
		return "ptu"
	}
	return "live"
}

func shaNoBom(b []byte) string {
	b = bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// 遊戲裡目前那份 global.ini 的雜湊；沒有就回傳空字串
func installedSha(live string) string {
	b, err := os.ReadFile(targetPath(live))
	if err != nil {
		return ""
	}
	return shaNoBom(b)
}

// 目前安裝的是哪一版：bi／pure，已是最新才認得出來
func installedKind(live string, a *autoInfo) string {
	cur := installedSha(live)
	if cur == "" {
		return ""
	}
	for _, kind := range []string{"bi", "pure"} {
		if f, ok := a.Files[channelOf(live)+"_"+kind]; ok && f.Sha256 == cur {
			return kind
		}
	}
	return ""
}

// 下載最新的自動更新版，存到暫存資料夾後讀成語言包
func downloadAutoPack(live, kind string, a *autoInfo, log func(string)) (*pack, error) {
	f, ok := a.Files[channelOf(live)+"_"+kind]
	if !ok || f.Zip == "" {
		return nil, fmt.Errorf("找不到 %s 的自動更新版", channelOf(live)+"_"+kind)
	}
	log("正在下載 " + f.Zip + "…")
	b, err := httpGet(autoBase + f.Zip)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(os.TempDir(), "sc-zhtw-auto")
	os.MkdirAll(dir, 0o755)
	path := filepath.Join(dir, f.Zip)
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return nil, err
	}
	p, err := loadPack(path)
	if err != nil {
		return nil, err
	}
	if f.Sha256 != "" && shaNoBom(p.Data) != f.Sha256 {
		return nil, fmt.Errorf("下載的檔案不完整（檢查碼不符），請稍後再試")
	}
	log(fmt.Sprintf("✔ 下載完成：%s，共 %d 條", p.Version, p.Lines))
	return p, nil
}

func kindName(kind string) string {
	if kind == "pure" {
		return "全繁中版"
	}
	return "雙語版"
}
