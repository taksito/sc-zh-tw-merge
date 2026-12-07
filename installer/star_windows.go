//go:build windows

// 繁星計畫：新的視窗介面（WebView2）。電腦沒有 WebView2、或上次新介面沒能啟動時，自動改用傳統介面（gui_windows.go）。
package main

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
)

//go:embed ui/index.html
var starHTML string

//go:embed ui/decode.txt
var decodeTxt string

var (
	wv       webview2.WebView
	starHwnd uintptr
	starMu   sync.Mutex
	starPk   *pack
	starAuto *autoInfo

	pSetWindowPos         = user32.NewProc("SetWindowPos")
	pOpenClipboard        = user32.NewProc("OpenClipboard")
	pCloseClipboard       = user32.NewProc("CloseClipboard")
	pEmptyClipboard       = user32.NewProc("EmptyClipboard")
	pSetClipboardData     = user32.NewProc("SetClipboardData")
	pGlobalAlloc          = kernel32.NewProc("GlobalAlloc")
	pGlobalLock           = kernel32.NewProc("GlobalLock")
	pGlobalUnlock         = kernel32.NewProc("GlobalUnlock")
	dwmapi                = syscall.NewLazyDLL("dwmapi.dll")
	pDwmSetWindowAttr     = dwmapi.NewProc("DwmSetWindowAttribute")
	pGetSystemMetricsStar = user32.NewProc("GetSystemMetrics")
)

func starDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	d := filepath.Join(base, "StarProject")
	os.MkdirAll(d, 0o755)
	return d
}

func hasArg(a string) bool {
	for _, x := range os.Args[1:] {
		if strings.EqualFold(x, a) {
			return true
		}
	}
	return false
}

func main() {
	marker := filepath.Join(starDir(), "starting.flag")
	if hasArg("--classic") {
		classicMain()
		return
	}
	if v, err := webviewloader.GetInstalledVersion(); err != nil || v == "" {
		classicMain()
		return
	}
	if _, err := os.Stat(marker); err == nil { // 上次新介面沒有順利開起來
		os.Remove(marker)
		classicNote = "（上次「繁星計畫」新介面沒能啟動，這次改用傳統介面；下次會再試新介面）"
		classicMain()
		return
	}
	os.WriteFile(marker, []byte("1"), 0o644)
	if lf, err := os.Create(filepath.Join(starDir(), "webview.log")); err == nil {
		log.SetOutput(lf)
	}
	if !starMain(marker) {
		os.Remove(marker)
		classicMain()
	}
}

// 參數裡的 zip／ini（例如以管理員身分重開時帶過來的語言包）
func argPack() *pack {
	for _, a := range os.Args[1:] {
		if strings.HasPrefix(a, "--") {
			continue
		}
		if p, err := loadPack(a); err == nil {
			return p
		}
	}
	return nil
}

func starMain(marker string) bool {
	// 高解析度螢幕：讓 WebView2 自己依 DPI 縮放
	if pSetProcessDpiAwareCtx.Find() == nil {
		pSetProcessDpiAwareCtx.Call(^uintptr(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)
	}
	scale := uintptr(96)
	if pGetDpiForSystem.Find() == nil {
		if d, _, _ := pGetDpiForSystem.Call(); d >= 96 {
			scale = d
		}
	}
	w, h := uint(1000*scale/96), uint(700*scale/96)
	sw, _, _ := pGetSystemMetricsStar.Call(0)
	sh, _, _ := pGetSystemMetricsStar.Call(1)
	if uint(sw) < w+20 {
		w = uint(sw) - 20
	}
	if uint(sh) < h+60 {
		h = uint(sh) - 60
	}
	wv = webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     hasArg("--debug"),
		DataPath:  filepath.Join(starDir(), "WebView2"),
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  "繁星計畫 v" + version,
			Width:  w,
			Height: h,
			Center: true,
		},
	})
	if wv == nil {
		return false
	}
	starHwnd = uintptr(wv.Window())
	setWindowIcon(starHwnd, int(scale))
	dark := int32(1)
	if pDwmSetWindowAttr.Find() == nil { // 深色標題列（Win10 1809 以後）
		pDwmSetWindowAttr.Call(starHwnd, 20, uintptr(unsafe.Pointer(&dark)), 4)
		capColor := uint32(0x00180F0A) // 標題列顏色（BGR），Win11 才有效果
		pDwmSetWindowAttr.Call(starHwnd, 35, uintptr(unsafe.Pointer(&capColor)), 4)
	}
	wv.SetSize(int(900*scale/96), int(620*scale/96), webview2.HintMin)
	starPk = argPack()
	initQuickArgs()
	bindAll(marker)
	wv.SetHtml(starHTML)
	wv.Run()
	return true
}

// ---------- 給網頁呼叫的函式 ----------

type folderInfo struct {
	Path      string `json:"path"`
	Channel   string `json:"channel"`
	Lang      string `json:"lang"`
	Chinese   bool   `json:"chinese"`
	HasIni    bool   `json:"hasIni"`
	Kind      string `json:"kind"` // bi／pure：已是最新的自動更新版
	AutoKnown bool   `json:"autoKnown"`
}

type packInfo struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Lines   int    `json:"lines"`
}

type prefs struct {
	Kind   string `json:"kind"`
	Folder string `json:"folder"`
	Pin    bool   `json:"pin"`
	Quick  bool   `json:"quick"`
	Hotkey hotkey `json:"hotkey"`
	// 截圖（預設開啟，所以存「關閉」）
	ShotOff  bool   `json:"shotOff"`
	ShotKey  hotkey `json:"shotKey"`
	ShotDir  string `json:"shotDir"`
	ShotFmt  string `json:"shotFmt"`
	ShotMute bool   `json:"shotMute"`
}

func prefsPath() string { return filepath.Join(starDir(), "prefs.json") }

func loadPrefs() prefs {
	p := prefs{Kind: "bi"}
	if b, err := os.ReadFile(prefsPath()); err == nil {
		json.Unmarshal(b, &p)
	}
	return p
}

func folderStatus(live string) folderInfo {
	fi := folderInfo{Path: live, Channel: strings.ToUpper(channelOf(live))}
	fi.Lang = currentLanguage(live)
	if fi.Lang == "" {
		fi.Lang = "english"
	}
	fi.Chinese = isChineseInstalled(live)
	fi.HasIni = installedSha(live) != ""
	starMu.Lock()
	a := starAuto
	starMu.Unlock()
	if a != nil {
		fi.AutoKnown = true
		fi.Kind = installedKind(live, a)
	}
	return fi
}

func packInfoOf(p *pack) *packInfo {
	if p == nil {
		return nil
	}
	return &packInfo{Path: p.Path, Name: filepath.Base(p.Path), Version: p.Version, Lines: p.Lines}
}

func evalJS(fn string, args ...interface{}) {
	parts := make([]string, len(args))
	for i, a := range args {
		b, _ := json.Marshal(a)
		parts[i] = string(b)
	}
	js := fn + "(" + strings.Join(parts, ",") + ")"
	wv.Dispatch(func() { wv.Eval(js) })
}

func uiLog(s string) { log.Println(s); evalJS("STAR.log", s) }

func isAccessDenied(err error) bool {
	m := err.Error()
	return strings.Contains(m, "Access is denied") || strings.Contains(strings.ToLower(m), "permission") || strings.Contains(m, "拒絕存取")
}

// 背景工作：馬上回傳，做完再呼叫網頁的 STAR.done(id, 錯誤, 結果)
func job(id int, f func() (interface{}, error)) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				evalJS("STAR.done", id, fmt.Sprint(r), nil)
			}
		}()
		res, err := f()
		msg := ""
		if err != nil {
			msg = err.Error()
			if isAccessDenied(err) {
				msg = "ADMIN:" + msg
			}
		}
		evalJS("STAR.done", id, msg, res)
	}()
}

func bindAll(marker string) {
	wv.Bind("goReady", func() {
		os.Remove(marker)
	})
	wv.Bind("goInit", func() map[string]interface{} {
		pr := loadPrefs()
		fs := findGameFolders()
		if pr.Folder != "" {
			if live, ok := normalizeGameFolder(pr.Folder); ok {
				found := false
				for _, f := range fs {
					if strings.EqualFold(f, live) {
						found = true
					}
				}
				if !found {
					fs = append(fs, live)
				}
			}
		}
		if starPk == nil {
			starPk, _ = findPack(nil)
		}
		if pr.Pin {
			setTopmost(true)
		}
		if hasArg("--quick-on") {
			pr.Quick = true
		}
		go watchGame()
		page := ""
		for _, a := range os.Args[1:] {
			if strings.HasPrefix(a, "--page=") {
				page = strings.TrimPrefix(a, "--page=")
			}
		}
		return map[string]interface{}{
			"selftest": hasArg("--selftest-hotkey"), "selftestLaunch": hasArg("--selftest-launch"), "page": page, "version": version, "folders": fs, "prefs": pr, "pack": packInfoOf(starPk), "admin": isAdmin(),
		}
	})
	wv.Bind("goSavePrefs", func(p prefs) {
		b, _ := json.Marshal(p)
		os.WriteFile(prefsPath(), b, 0o644)
	})
	wv.Bind("goFolder", func(path string) (folderInfo, error) {
		live, ok := normalizeGameFolder(path)
		if !ok {
			return folderInfo{}, errors.New("這個資料夾裡找不到 Data.p4k 或 Bin64\\StarCitizen.exe，請選擇 StarCitizen 底下的 LIVE 或 PTU 資料夾")
		}
		return folderStatus(live), nil
	})
	wv.Bind("goPickFolder", func() string { return pickFolder(starHwnd) })
	wv.Bind("goPickPack", func() (*packInfo, error) {
		path := pickPackFile(starHwnd)
		if path == "" {
			return nil, nil
		}
		p, err := loadPack(path)
		if err != nil {
			return nil, err
		}
		starPk = p
		return packInfoOf(p), nil
	})
	// 拖進視窗的檔案：網頁讀成 base64 傳過來，存到暫存資料夾再讀
	wv.Bind("goDropPack", func(name, b64 string) (*packInfo, error) {
		b, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			return nil, err
		}
		dir := filepath.Join(os.TempDir(), "sc-zhtw-drop")
		os.MkdirAll(dir, 0o755)
		path := filepath.Join(dir, filepath.Base(name))
		if err := os.WriteFile(path, b, 0o644); err != nil {
			return nil, err
		}
		p, err := loadPack(path)
		if err != nil {
			return nil, err
		}
		starPk = p
		return packInfoOf(p), nil
	})
	wv.Bind("goCheckAuto", func(id int) {
		job(id, func() (interface{}, error) {
			a, err := fetchAutoInfo()
			if err != nil {
				return nil, err
			}
			starMu.Lock()
			starAuto = a
			starMu.Unlock()
			return a, nil
		})
	})
	wv.Bind("goAutoDownload", func(id int, path, kind string) {
		job(id, func() (interface{}, error) {
			live, ok := normalizeGameFolder(path)
			if !ok {
				return nil, errors.New("請先選擇遊戲資料夾")
			}
			a, err := fetchAutoInfo()
			if err != nil {
				return nil, err
			}
			starMu.Lock()
			starAuto = a
			starMu.Unlock()
			if f, ok := a.Files[channelOf(live)+"_"+kind]; ok && f.Sha256 != "" && f.Sha256 == installedSha(live) && isChineseInstalled(live) {
				return map[string]interface{}{"upToDate": true}, nil
			}
			p, err := downloadAutoPack(live, kind, a, uiLog)
			if err != nil {
				return nil, err
			}
			starPk = p
			return map[string]interface{}{"pack": packInfoOf(p), "built": a.Built}, nil
		})
	})
	wv.Bind("goInstall", func(id int, path string) {
		job(id, func() (interface{}, error) {
			live, ok := normalizeGameFolder(path)
			if !ok || starPk == nil {
				return nil, errors.New("請先選擇遊戲資料夾和語言包")
			}
			if err := install(live, starPk, uiLog); err != nil {
				return nil, err
			}
			return folderStatus(live), nil
		})
	})
	wv.Bind("goUninstall", func(id int, path string) {
		job(id, func() (interface{}, error) {
			live, ok := normalizeGameFolder(path)
			if !ok {
				return nil, errors.New("請先選擇遊戲資料夾")
			}
			if err := uninstall(live, uiLog); err != nil {
				return nil, err
			}
			return folderStatus(live), nil
		})
	})
	wv.Bind("goTranslate", func(id int, text string) {
		job(id, func() (interface{}, error) { return translateEN(text) })
	})
	wv.Bind("goDict", func() string { return decodeTxt })
	wv.Bind("goLauncher", func(id int, folders []string) {
		job(id, func() (interface{}, error) { return launcherStatus(folders), nil })
	})
	wv.Bind("goLaunch", func(id int, folders []string) {
		job(id, func() (interface{}, error) { return openLauncher(folders) })
	})
	wv.Bind("goQuick", func(on bool, k hotkey) bool { return setQuick(on, k) })
	wv.Bind("goShot", func(o shotOpts) map[string]interface{} {
		ok := setShot(o)
		quickMu.Lock()
		d := shotDir
		quickMu.Unlock()
		return map[string]interface{}{"ok": ok, "dir": d}
	})
	wv.Bind("goPickShotDir", func() string { return pickFolder(starHwnd) })
	wv.Bind("goOpenFile", func(path string) {
		pShellExecuteW.Call(starHwnd, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(path))), 0, 0, 1)
	})
	wv.Bind("goShotsFolder", func() {
		quickMu.Lock()
		d := shotDir
		quickMu.Unlock()
		os.MkdirAll(d, 0o755)
		pShellExecuteW.Call(starHwnd, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(d))), 0, 0, 1)
	})
	wv.Bind("goLog", func(s string) { log.Println(s) })
	wv.Bind("goCopy", func(text string) bool { return setClipboard(text) })
	wv.Bind("goPin", func(on bool) { setTopmost(on) })
	wv.Bind("goOpen", func(what, path string) error {
		target := ""
		switch what {
		case "backup":
			live, ok := normalizeGameFolder(path)
			if !ok {
				return errors.New("請先選擇遊戲資料夾")
			}
			target = backupRoot(live)
			if _, err := os.Stat(target); err != nil {
				return errors.New("還沒有任何備份，安裝或切回英文時才會建立")
			}
		case "folder":
			live, ok := normalizeGameFolder(path)
			if !ok {
				return errors.New("請先選擇遊戲資料夾")
			}
			target = live
		case "site":
			target = "https://taksito.github.io/sc-zh-tw-merge/"
		case "source":
			target = "https://github.com/taksito/sc-zh-tw-merge/tree/main/installer"
		case "guide":
			target = "https://taksito.github.io/sc-tw/"
		default:
			return nil
		}
		pShellExecuteW.Call(starHwnd, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(target))), 0, 0, 1)
		return nil
	})
	wv.Bind("goAdmin", func() bool {
		exe, err := os.Executable()
		if err != nil {
			return false
		}
		args := ""
		if starPk != nil {
			args = `"` + starPk.Path + `"`
		}
		r, _, _ := pShellExecuteW.Call(starHwnd, uintptr(unsafe.Pointer(u16("runas"))), uintptr(unsafe.Pointer(u16(exe))), uintptr(unsafe.Pointer(u16(args))), 0, 1)
		if r > 32 {
			wv.Dispatch(func() { wv.Terminate() })
			return true
		}
		return false
	})
	wv.Bind("goClassic", func() {
		exe, err := os.Executable()
		if err != nil {
			return
		}
		pShellExecuteW.Call(starHwnd, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(exe))), uintptr(unsafe.Pointer(u16("--classic"))), 0, 1)
		wv.Dispatch(func() { wv.Terminate() })
	})
}

// ---------- Windows 小工具 ----------

func isAdmin() bool {
	f, err := os.Open(`\\.\PHYSICALDRIVE0`)
	if err != nil {
		return false
	}
	f.Close()
	return true
}

func setTopmost(on bool) {
	after := ^uintptr(1) // HWND_NOTOPMOST (-2)
	if on {
		after = ^uintptr(0) // HWND_TOPMOST (-1)
	}
	pSetWindowPos.Call(starHwnd, after, 0, 0, 0, 0, 0x0001|0x0002|0x0010) // NOSIZE|NOMOVE|NOACTIVATE
}

func setClipboard(text string) bool {
	u := syscall.StringToUTF16(text)
	if r, _, _ := pOpenClipboard.Call(starHwnd); r == 0 {
		return false
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()
	h, _, _ := pGlobalAlloc.Call(0x0002, uintptr(len(u)*2)) // GMEM_MOVEABLE
	if h == 0 {
		return false
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		return false
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(u)), u)
	pGlobalUnlock.Call(h)
	r, _, _ := pSetClipboardData.Call(13, h) // CF_UNICODETEXT
	return r != 0
}

func pickFolder(owner uintptr) string {
	buf := make([]uint16, 260)
	bi := browseInfo{hwndOwner: owner, pszDisplayName: &buf[0], lpszTitle: u16("選擇 Star Citizen 的 LIVE 資料夾（或 StarCitizen 資料夾）"), ulFlags: 0x0001 | 0x0040}
	pidl, _, _ := pSHBrowseForFolderW.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return ""
	}
	path := make([]uint16, 1024)
	pSHGetPathFromIDListW.Call(pidl, uintptr(unsafe.Pointer(&path[0])))
	pCoTaskMemFree.Call(pidl)
	return syscall.UTF16ToString(path)
}

func pickPackFile(owner uintptr) string {
	filter := utf16z("語言包 (*.zip; *.ini; *.txt)", "*.zip;*.ini;*.txt", "所有檔案", "*.*")
	file := make([]uint16, 1024)
	init := ""
	if home, err := os.UserHomeDir(); err == nil {
		init = filepath.Join(home, "Downloads")
	}
	ofn := openFileName{hwndOwner: owner, lpstrFilter: &filter[0], nFilterIndex: 1, lpstrFile: &file[0], nMaxFile: uint32(len(file)),
		lpstrInitialDir: u16(init), lpstrTitle: u16("選擇語言包（從網站下載的 zip 或 global.ini）"), flags: 0x1000 | 0x0800 | 0x00080000}
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	if r, _, _ := pGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn))); r != 0 {
		return syscall.UTF16ToString(file)
	}
	return ""
}

// 跟網站上的「中文字元轉換器」一樣，用 Google 翻譯的公開介面翻成英文
func translateEN(text string) (string, error) {
	b, err := httpGet("https://translate.googleapis.com/translate_a/single?client=gtx&sl=auto&tl=en&dt=t&q=" + url.QueryEscape(text))
	if err != nil {
		return "", fmt.Errorf("翻譯服務連不上（%v）", err)
	}
	var d []interface{}
	if err := json.Unmarshal(b, &d); err != nil || len(d) == 0 {
		return "", errors.New("翻譯結果讀不懂")
	}
	segs, _ := d[0].([]interface{})
	var sb strings.Builder
	for _, s := range segs {
		if a, ok := s.([]interface{}); ok && len(a) > 0 {
			if t, ok := a[0].(string); ok {
				sb.WriteString(t)
			}
		}
	}
	return strings.TrimSpace(sb.String()), nil
}
