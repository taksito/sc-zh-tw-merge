//go:build windows

// 遊戲內快速輸入：在 Star Citizen 裡按快速鍵（預設 \）叫出輸入框，打中文按 Enter
// → 轉碼（不加翻譯，送出比較快） → 切回遊戲 → 按 Enter 開聊天框 → Ctrl+V 貼上 → Enter 送出。
package main

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	pSetWindowsHookExW       = user32.NewProc("SetWindowsHookExW")
	pUnhookWindowsHookEx     = user32.NewProc("UnhookWindowsHookEx")
	pCallNextHookEx          = user32.NewProc("CallNextHookEx")
	pGetAsyncKeyState        = user32.NewProc("GetAsyncKeyState")
	pGetForegroundWindow     = user32.NewProc("GetForegroundWindow")
	pSetForegroundWindow     = user32.NewProc("SetForegroundWindow")
	pBringWindowToTop        = user32.NewProc("BringWindowToTop")
	pSetFocus                = user32.NewProc("SetFocus")
	pGetWindowThreadProcId   = user32.NewProc("GetWindowThreadProcessId")
	pAttachThreadInput       = user32.NewProc("AttachThreadInput")
	pSendInput               = user32.NewProc("SendInput")
	pGetWindowTextW          = user32.NewProc("GetWindowTextW")
	pGetWindowTextLengthW    = user32.NewProc("GetWindowTextLengthW")
	pPostThreadMessageW      = user32.NewProc("PostThreadMessageW")
	pGetWindowRect           = user32.NewProc("GetWindowRect")
	pMonitorFromWindow       = user32.NewProc("MonitorFromWindow")
	pGetMonitorInfoW         = user32.NewProc("GetMonitorInfoW")
	pGetClientRect           = user32.NewProc("GetClientRect")
	pFillRect                = user32.NewProc("FillRect")
	pIsWindowVisible         = user32.NewProc("IsWindowVisible")
	pGetCurrentThreadId      = kernel32.NewProc("GetCurrentThreadId")
	pOpenProcess             = kernel32.NewProc("OpenProcess")
	pCloseHandle             = kernel32.NewProc("CloseHandle")
	pQueryFullProcessImageW  = kernel32.NewProc("QueryFullProcessImageNameW")
	pCreateToolhelp32Snap    = kernel32.NewProc("CreateToolhelp32Snapshot")
	pProcess32FirstW         = kernel32.NewProc("Process32FirstW")
	pProcess32NextW          = kernel32.NewProc("Process32NextW")
	pCreateSolidBrush        = gdi32.NewProc("CreateSolidBrush")
	pGetWindowLongPtrW       = user32.NewProc("GetWindowLongPtrW")
	pEnumWindows             = user32.NewProc("EnumWindows")
	pIsIconic                = user32.NewProc("IsIconic")
	pSHQueryUserNotifState   = shell32.NewProc("SHQueryUserNotificationState")
	gameMode                 string // windowed／borderless／fullscreen／空字串＝不知道
	lastFullWarn             time.Time
	pSetTextColor            = gdi32.NewProc("SetTextColor")
	pSetBkColor              = gdi32.NewProc("SetBkColor")
	pSetBkMode               = gdi32.NewProc("SetBkMode")
	quickMu                  sync.Mutex
	quickOn                  bool
	quickTarget              = "StarCitizen.exe"
	quickTest                bool // CI 測試：目標換成別的程式，也接受模擬按鍵
	hookThread               uintptr
	quickPopup, quickEdit    uintptr
	quickTip                 uintptr
	quickGame                uintptr // 叫出輸入框之前的遊戲視窗
	quickBusy                bool
	brBg, brEdit, brGold     uintptr
	quickFontBig, quickFontS uintptr
	reCJKAlnum               = regexp.MustCompile(`([\x{4e00}-\x{9fa5}])([a-zA-Z0-9])`)
	reAlnumCJK               = regexp.MustCompile(`([a-zA-Z0-9])([\x{4e00}-\x{9fa5}])`)
	charCode                 map[rune]string
)

const injectMark = 0x53544152 // "STAR"：自己送出的按鍵，鉤子不要處理

const (
	wmQuickShow = 0x8001 // WM_APP+1：叫出輸入框
)

var quickShownAt time.Time

// 輸入框有自己的執行緒和訊息迴圈（用 W 版本的 API，中文輸入才不會變亂碼）
func startQuickThread() {
	ready := make(chan bool)
	go func() {
		runtime.LockOSThread()
		createQuick()
		ready <- quickPopup != 0
		var m msgT
		for {
			r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
			if m.message == 0x0100 && m.hwnd == quickEdit { // WM_KEYDOWN
				switch m.wParam {
				case 0x0D: // Enter
					submitQuick()
					continue
				case 0x1B: // Esc
					hideQuick(true)
					continue
				}
			}
			pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
	<-ready
}

type kbdLL struct {
	vk, scan, flags, time uint32
	extra                 uintptr
}

type inputT struct {
	typ        uint32
	_          [4]byte
	vk, scan   uint16
	flags, tim uint32
	_          [4]byte
	extra      uintptr
	_          [8]byte
}

type monitorInfo struct {
	cbSize          uint32
	rcMonitor, work rect
	flags           uint32
}

type procEntry struct {
	size, usage, pid uint32
	heap             uintptr
	module, threads  uint32
	parent           uint32
	pri              int32
	flags            uint32
	exe              [260]uint16
}

func initQuickArgs() {
	for _, a := range os.Args[1:] {
		if strings.HasPrefix(a, "--quick-target=") {
			quickTarget = strings.TrimPrefix(a, "--quick-target=")
			quickTest = true
		}
	}
}

// ---------- 轉碼（跟網頁版一樣） ----------

func encodeChat(text string) string {
	if charCode == nil {
		charCode = map[rune]string{}
		for _, l := range strings.Split(decodeTxt, "\n") {
			l = strings.TrimSpace(strings.TrimPrefix(l, "\uFEFF"))
			if i := strings.Index(l, "="); i > 0 {
				if r := []rune(strings.TrimSpace(l[i+1:])); len(r) == 1 {
					charCode[r[0]] = strings.TrimSpace(l[:i])
				}
			}
		}
	}
	t := reAlnumCJK.ReplaceAllString(reCJKAlnum.ReplaceAllString(text, "$1 $2"), "$1 $2")
	var sb strings.Builder
	for _, c := range t {
		if code, ok := charCode[c]; ok {
			sb.WriteString("@" + code)
		} else {
			sb.WriteRune(c)
		}
	}
	return "[zh]" + strings.TrimSpace(sb.String())
}

// ---------- 偵測遊戲 ----------

func procName(pid uint32) string {
	h, _, _ := pOpenProcess.Call(0x1000, 0, uintptr(pid)) // PROCESS_QUERY_LIMITED_INFORMATION
	if h == 0 {
		return ""
	}
	defer pCloseHandle.Call(h)
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	if r, _, _ := pQueryFullProcessImageW.Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n))); r == 0 {
		return ""
	}
	return filepath.Base(syscall.UTF16ToString(buf[:n]))
}

func isTargetWindow(h uintptr) bool {
	if h == 0 {
		return false
	}
	var pid uint32
	pGetWindowThreadProcId.Call(h, uintptr(unsafe.Pointer(&pid)))
	return strings.EqualFold(procName(pid), quickTarget)
}

func gameRunning() bool { return procRunning(quickTarget) }

// 前景是「獨佔全螢幕」的 Direct3D 程式時，Windows 會回報 QUNS_RUNNING_D3D_FULL_SCREEN (3)
func exclusiveFullscreen() bool {
	if pSHQueryUserNotifState.Find() != nil {
		return false
	}
	var st int32
	if r, _, _ := pSHQueryUserNotifState.Call(uintptr(unsafe.Pointer(&st))); r != 0 {
		return false
	}
	return st == 3
}

// 找遊戲最大的那個主視窗（callback 只建立一次，Windows 的 callback 數量有上限）
var enumBest uintptr
var enumArea int32
var enumCB = syscall.NewCallback(func(h, _ uintptr) uintptr {
	if v, _, _ := pIsWindowVisible.Call(h); v == 0 {
		return 1
	}
	if !isTargetWindow(h) {
		return 1
	}
	var r rect
	pGetWindowRect.Call(h, uintptr(unsafe.Pointer(&r)))
	if a := (r.right - r.left) * (r.bottom - r.top); a > enumArea {
		enumBest, enumArea = h, a
	}
	return 1
})

func gameWindow() uintptr {
	enumBest, enumArea = 0, 0
	pEnumWindows.Call(enumCB, 0)
	return enumBest
}

// 遊戲的顯示模式：有標題列＝視窗；沒有標題列＝無邊框；獨佔全螢幕另外判斷
func windowMode(h uintptr) string {
	if h == 0 {
		return ""
	}
	fg, _, _ := pGetForegroundWindow.Call()
	if fg == h && exclusiveFullscreen() {
		return "fullscreen"
	}
	if ic, _, _ := pIsIconic.Call(h); ic != 0 {
		// 獨佔全螢幕切到別的程式時遊戲會被縮小；沿用上次看到的模式
		return gameMode
	}
	style, _, _ := pGetWindowLongPtrW.Call(h, ^uintptr(15)) // GWL_STYLE (-16)
	if style&0x00C00000 == 0x00C00000 {                     // WS_CAPTION
		return "windowed"
	}
	return "borderless"
}

// 每 2 秒告訴介面遊戲有沒有在跑、用什麼顯示模式
func watchGame() {
	lastRun, lastMode := -1, "?"
	for {
		run := 0
		mode := ""
		if gameRunning() {
			run = 1
			mode = windowMode(gameWindow())
		}
		quickMu.Lock()
		if run == 0 {
			gameMode = ""
		} else if mode != "" {
			gameMode = mode
		}
		mode = gameMode
		quickMu.Unlock()
		if run != lastRun || mode != lastMode {
			lastRun, lastMode = run, mode
			evalJS("STAR.game", run == 1, quickTarget, mode)
		}
		time.Sleep(2 * time.Second)
	}
}

// ---------- 鍵盤鉤子 ----------

// 快速鍵：預設 \（Ctrl 在遊戲裡是蹲下，不適合）；可在介面自訂
type hotkey struct {
	VK    uint32 `json:"vk"`
	Ctrl  bool   `json:"ctrl"`
	Alt   bool   `json:"alt"`
	Shift bool   `json:"shift"`
	Label string `json:"label"`
}

var (
	quickKey    = hotkey{VK: 0xDC, Label: "\\"}
	swallowUpVK uint32
)

func isModVK(vk uint32) bool {
	switch vk {
	case 0x10, 0x11, 0x12, 0xA0, 0xA1, 0xA2, 0xA3, 0xA4, 0xA5:
		return true
	}
	return false
}

func keyDown(vk uintptr) bool { s, _, _ := pGetAsyncKeyState.Call(vk); return s&0x8000 != 0 }

// 組合鍵要剛好符合：要的修飾鍵有按、不要的沒按
func modsMatch(k hotkey) bool {
	if isModVK(k.VK) {
		return true
	}
	return keyDown(0x11) == k.Ctrl && keyDown(0x12) == k.Alt && keyDown(0x10) == k.Shift
}

var hookCB = syscall.NewCallback(func(code int, wParam uintptr, lParam *kbdLL) uintptr {
	next := func() uintptr {
		r, _, _ := pCallNextHookEx.Call(0, uintptr(code), wParam, uintptr(unsafe.Pointer(lParam)))
		return r
	}
	if code != 0 || lParam.extra == injectMark {
		return next()
	}
	quickMu.Lock()
	k, qOn := quickKey, quickOn
	sk, sOn := shotKey, shotOn
	quickMu.Unlock()
	down := wParam == 0x0100 || wParam == 0x0104 // WM_KEYDOWN／WM_SYSKEYDOWN
	up := wParam == 0x0101 || wParam == 0x0105
	if up && swallowUpVK != 0 && lParam.vk == swallowUpVK { // 按下時吃掉了，放開也一起吃掉
		swallowUpVK = 0
		return 1
	}
	// 截圖快速鍵
	if down && sOn && lParam.vk == sk.VK && (lParam.flags&0x10 == 0 || quickTest) && modsMatch(sk) {
		if fg, _, _ := pGetForegroundWindow.Call(); isTargetWindow(fg) {
			if swallowUpVK != sk.VK { // 按住不放的連發只截一張
				go takeShot(fg)
			}
			swallowUpVK = sk.VK
			return 1
		}
	}
	if !qOn || !down || lParam.vk != k.VK {
		return next()
	}
	if lParam.flags&0x10 != 0 && !quickTest { // 別的程式模擬的按鍵不理
		return next()
	}
	if !modsMatch(k) {
		return next()
	}
	fg, _, _ := pGetForegroundWindow.Call()
	if !isTargetWindow(fg) {
		return next()
	}
	if exclusiveFullscreen() { // 獨佔全螢幕：不叫出輸入框，按鍵照常交給遊戲
		quickMu.Lock()
		gameMode = "fullscreen"
		warn := time.Since(lastFullWarn) > 10*time.Second
		if warn {
			lastFullWarn = time.Now()
		}
		quickMu.Unlock()
		if warn {
			evalJS("STAR.fullWarn")
		}
		return next()
	}
	swallowUpVK = k.VK
	if v, _, _ := pIsWindowVisible.Call(quickPopup); v == 0 { // 按住不放的連發不要重複叫出
		quickGame = fg
		pPostMessageW.Call(quickPopup, wmQuickShow, 0, 0)
	}
	return 1 // 吃掉快速鍵，遊戲收不到
})

func startHook() {
	if hookThread != 0 {
		return
	}
	ready := make(chan uintptr)
	go func() {
		runtime.LockOSThread()
		tid, _, _ := pGetCurrentThreadId.Call()
		hInst, _, _ := pGetModuleHandleW.Call(0)
		h, _, _ := pSetWindowsHookExW.Call(13, hookCB, hInst, 0) // WH_KEYBOARD_LL
		if h == 0 {
			ready <- 0
			return
		}
		ready <- tid
		var m msgT
		for {
			r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
		}
		pUnhookWindowsHookEx.Call(h)
	}()
	hookThread = <-ready
}

func stopHook() {
	if hookThread != 0 {
		pPostThreadMessageW.Call(hookThread, 0x0012, 0, 0) // WM_QUIT
		hookThread = 0
	}
}

func setQuick(on bool, k hotkey) bool {
	quickMu.Lock()
	quickOn = on
	if k.VK != 0 {
		quickKey = k
	}
	quickMu.Unlock()
	if on && quickPopup == 0 {
		startQuickThread()
	}
	return refreshHook()
}

// 快速輸入或截圖有一個開著，就需要鍵盤鉤子
func refreshHook() bool {
	quickMu.Lock()
	need := quickOn || shotOn
	quickMu.Unlock()
	if need {
		startHook()
		return hookThread != 0
	}
	stopHook()
	return true
}

// ---------- 輸入框 ----------

func rgb(r, g, b uint32) uintptr { return uintptr(r | g<<8 | b<<16) }

var quickProc = syscall.NewCallback(func(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case 0x0014: // WM_ERASEBKGND：金色外框＋深色底
		var rc rect
		pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
		pFillRect.Call(wParam, uintptr(unsafe.Pointer(&rc)), brGold)
		in := rect{rc.left + 2, rc.top + 2, rc.right - 2, rc.bottom - 2}
		pFillRect.Call(wParam, uintptr(unsafe.Pointer(&in)), brBg)
		return 1
	case 0x0133: // WM_CTLCOLOREDIT
		pSetTextColor.Call(wParam, rgb(255, 255, 255))
		pSetBkColor.Call(wParam, rgb(16, 24, 44))
		return brEdit
	case 0x0138: // WM_CTLCOLORSTATIC
		pSetTextColor.Call(wParam, rgb(246, 200, 106))
		pSetBkMode.Call(wParam, 1)
		return brBg
	case wmQuickShow:
		showQuick()
		return 0
	case 0x0006: // WM_ACTIVATE：切到別的視窗就收起來（剛叫出來時切換焦點的過程不算）
		if wParam&0xFFFF == 0 && !quickBusy && time.Since(quickShownAt) > 800*time.Millisecond {
			hideQuick(false)
		}
		return 0
	case 0x0010: // WM_CLOSE
		hideQuick(true)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
})

func createQuick() {
	if quickPopup != 0 {
		return
	}
	scale := uintptr(96)
	if pGetDpiForSystem.Find() == nil {
		if d, _, _ := pGetDpiForSystem.Call(); d >= 96 {
			scale = d
		}
	}
	sc := func(x int) int { return x * int(scale) / 96 }
	brBg, _, _ = pCreateSolidBrush.Call(rgb(8, 12, 24))
	brEdit, _, _ = pCreateSolidBrush.Call(rgb(16, 24, 44))
	brGold, _, _ = pCreateSolidBrush.Call(rgb(246, 200, 106))
	face := uintptr(unsafe.Pointer(u16("Microsoft JhengHei UI")))
	quickFontBig, _, _ = pCreateFontW.Call(uintptr(-sc(26)), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, face)
	quickFontS, _, _ = pCreateFontW.Call(uintptr(-sc(15)), 0, 0, 0, 700, 0, 0, 0, 1, 0, 0, 5, 0, face)
	hInst, _, _ := pGetModuleHandleW.Call(0)
	cursor, _, _ := pLoadCursorW.Call(0, 32512)
	cls := u16("StarProjectQuick")
	wc := wndClassEx{lpfnWndProc: quickProc, hInstance: hInst, hCursor: cursor, lpszClassName: cls}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	w, h := sc(680), sc(118)
	quickPopup, _, _ = pCreateWindowExW.Call(0x00000008|0x00000080, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16("繁星計畫 快速輸入"))),
		0x80000000, 0, 0, uintptr(w), uintptr(h), 0, 0, hInst, 0) // WS_EX_TOPMOST|WS_EX_TOOLWINDOW、WS_POPUP
	quickTip, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("STATIC"))), uintptr(unsafe.Pointer(u16(""))),
		0x40000000|0x10000000, uintptr(sc(18)), uintptr(sc(12)), uintptr(w-sc(36)), uintptr(sc(22)), quickPopup, 0, hInst, 0)
	quickEdit, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("EDIT"))), uintptr(unsafe.Pointer(u16(""))),
		0x40000000|0x10000000|0x00010000|0x0080, uintptr(sc(18)), uintptr(sc(44)), uintptr(w-sc(36)), uintptr(sc(56)), quickPopup, 100, hInst, 0) // WS_CHILD|WS_VISIBLE|WS_TABSTOP|ES_AUTOHSCROLL
	send(quickTip, 0x0030, quickFontS, 1)
	send(quickEdit, 0x0030, quickFontBig, 1)
	send(quickEdit, 0x00C5, 120, 0) // EM_LIMITTEXT
	m := uintptr(sc(10))
	send(quickEdit, 0x00D3, 3, m|m<<16) // EM_SETMARGINS
}

func quickTipText() string {
	return "✦ 繁星計畫　輸入中文，按 Enter 送到遊戲聊天（Esc 取消）"
}

// 把自己的視窗拉到最前面（遊戲在前景時，Windows 預設不讓別的程式搶焦點）
func forceForeground(h, focus uintptr) {
	fg, _, _ := pGetForegroundWindow.Call()
	fgThread, _, _ := pGetWindowThreadProcId.Call(fg, 0)
	cur, _, _ := pGetCurrentThreadId.Call()
	if fgThread != 0 && fgThread != cur {
		pAttachThreadInput.Call(fgThread, cur, 1)
		defer pAttachThreadInput.Call(fgThread, cur, 0)
	}
	pShowWindow.Call(h, 5)
	pBringWindowToTop.Call(h)
	pSetForegroundWindow.Call(h)
	if focus != 0 {
		pSetFocus.Call(focus)
	}
}

func showQuick() {
	if quickBusy {
		return
	}
	setText(quickTip, quickTipText())
	setText(quickEdit, "")
	// 放在遊戲那個螢幕的下方三分之一
	var mi monitorInfo
	mi.cbSize = uint32(unsafe.Sizeof(mi))
	mon, _, _ := pMonitorFromWindow.Call(quickGame, 2)
	pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	var wr rect
	pGetWindowRect.Call(quickPopup, uintptr(unsafe.Pointer(&wr)))
	w := wr.right - wr.left
	x := mi.rcMonitor.left + (mi.rcMonitor.right-mi.rcMonitor.left-w)/2
	y := mi.rcMonitor.top + (mi.rcMonitor.bottom-mi.rcMonitor.top)*62/100
	quickShownAt = time.Now()
	pSetWindowPos.Call(quickPopup, ^uintptr(0), uintptr(x), uintptr(y), 0, 0, 0x0001|0x0040) // HWND_TOPMOST、NOSIZE|SHOWWINDOW
	forceForeground(quickPopup, quickEdit)
}

func hideQuick(backToGame bool) {
	if quickPopup == 0 {
		return
	}
	pShowWindow.Call(quickPopup, 0)
	if backToGame && quickGame != 0 {
		forceForeground(quickGame, 0)
	}
}

func submitQuick() {
	if quickBusy {
		return
	}
	n, _, _ := pGetWindowTextLengthW.Call(quickEdit)
	buf := make([]uint16, n+1)
	pGetWindowTextW.Call(quickEdit, uintptr(unsafe.Pointer(&buf[0])), n+1)
	text := strings.TrimSpace(syscall.UTF16ToString(buf))
	if text == "" {
		hideQuick(true)
		return
	}
	deliver(text, encodeChat(text))
}

func key(vk, scan uint16, up bool) inputT {
	in := inputT{typ: 1, vk: vk, scan: scan, extra: injectMark}
	if up {
		in.flags = 2 // KEYEVENTF_KEYUP
	}
	return in
}

func sendKeys(ins ...inputT) {
	pSendInput.Call(uintptr(len(ins)), uintptr(unsafe.Pointer(&ins[0])), unsafe.Sizeof(ins[0]))
}

// 放進剪貼簿 → 回遊戲 → Enter 開聊天框 → Ctrl+V → Enter 送出
func deliver(src, out string) {
	if !setClipboard(out) {
		uiLog("✘ 快速輸入：剪貼簿被別的程式佔用，請再試一次")
		hideQuick(true)
		return
	}
	hideQuick(true)
	evalJS("STAR.quickSent", src, out)
	go func() {
		time.Sleep(180 * time.Millisecond)
		sendKeys(key(0x0D, 0x1C, false), key(0x0D, 0x1C, true))
		time.Sleep(300 * time.Millisecond)
		sendKeys(key(0x11, 0x1D, false), key(0x56, 0x2F, false), key(0x56, 0x2F, true), key(0x11, 0x1D, true))
		time.Sleep(200 * time.Millisecond)
		sendKeys(key(0x0D, 0x1C, false), key(0x0D, 0x1C, true))
	}()
}
