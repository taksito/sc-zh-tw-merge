//go:build windows

// 啟動遊戲：找到 RSI Launcher，沒在執行就開啟，已在執行就叫到前面
package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const launcherExe = "RSI Launcher.exe"

func procRunning(name string) bool {
	snap, _, _ := pCreateToolhelp32Snap.Call(2, 0) // TH32CS_SNAPPROCESS
	if snap == ^uintptr(0) {
		return false
	}
	defer pCloseHandle.Call(snap)
	var e procEntry
	e.size = uint32(unsafe.Sizeof(e))
	for r, _, _ := pProcess32FirstW.Call(snap, uintptr(unsafe.Pointer(&e))); r != 0; r, _, _ = pProcess32NextW.Call(snap, uintptr(unsafe.Pointer(&e))) {
		if strings.EqualFold(syscall.UTF16ToString(e.exe[:]), name) {
			return true
		}
	}
	return false
}

// 依序找：遊戲資料夾旁邊、Program Files、使用者資料夾、各磁碟常見位置
func findLauncher(games []string) string {
	var cands []string
	for _, g := range games {
		// ...\Roberts Space Industries\StarCitizen\LIVE → ...\Roberts Space Industries\RSI Launcher
		cands = append(cands, filepath.Join(filepath.Dir(filepath.Dir(g)), "RSI Launcher", launcherExe))
	}
	for _, env := range []string{"ProgramFiles", "ProgramW6432", "ProgramFiles(x86)"} {
		if p := os.Getenv(env); p != "" {
			cands = append(cands, filepath.Join(p, "Roberts Space Industries", "RSI Launcher", launcherExe))
		}
	}
	if la := os.Getenv("LOCALAPPDATA"); la != "" {
		cands = append(cands, filepath.Join(la, "Programs", "rsi-launcher", launcherExe), filepath.Join(la, "Programs", "RSI Launcher", launcherExe))
	}
	for c := 'C'; c <= 'Z'; c++ {
		root := string(c) + `:\`
		if _, err := os.Stat(root); err != nil {
			continue
		}
		for _, s := range []string{`Program Files\Roberts Space Industries\RSI Launcher`, `Roberts Space Industries\RSI Launcher`, `Games\Roberts Space Industries\RSI Launcher`, `RSI Launcher`} {
			cands = append(cands, filepath.Join(root, s, launcherExe))
		}
	}
	for _, p := range cands {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

type launcherInfo struct {
	Path    string `json:"path"`
	Running bool   `json:"running"`
	Game    bool   `json:"game"`
}

func launcherStatus(games []string) launcherInfo {
	return launcherInfo{Path: findLauncher(games), Running: procRunning(launcherExe), Game: procRunning("StarCitizen.exe")}
}

// 開啟（或叫到前面）RSI Launcher；已在執行時再開一次，Launcher 會把原本的視窗叫出來
func openLauncher(games []string) (launcherInfo, error) {
	st := launcherStatus(games)
	if st.Path == "" {
		return st, errors.New("找不到 RSI Launcher。請確認已安裝，或到 robertsspaceindustries.com 下載")
	}
	r, _, _ := pShellExecuteW.Call(starHwnd, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(st.Path))), 0,
		uintptr(unsafe.Pointer(u16(filepath.Dir(st.Path)))), 1)
	if r <= 32 {
		return st, errors.New("無法開啟 RSI Launcher：" + st.Path)
	}
	return st, nil
}
