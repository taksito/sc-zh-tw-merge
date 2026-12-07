//go:build windows

// 「繁星計畫」圖示：把 icon/star.ico 包在程式裡，執行時設定成視窗與工作列的圖示。
package main

import (
	_ "embed"
	"encoding/binary"
	"unsafe"
)

//go:embed icon/star.ico
var starICO []byte

var pCreateIconFromResourceEx = user32.NewProc("CreateIconFromResourceEx")

// 從 .ico 裡挑最接近 size 的那張，建立 HICON
func iconFromICO(size int) uintptr {
	if len(starICO) < 6 {
		return 0
	}
	n := int(binary.LittleEndian.Uint16(starICO[4:6]))
	best, bestDiff := -1, 1<<30
	for i := 0; i < n; i++ {
		e := 6 + i*16
		if e+16 > len(starICO) {
			break
		}
		w := int(starICO[e])
		if w == 0 {
			w = 256
		}
		d := w - size
		if d < 0 {
			d = -d*4 + 1 // 寧可縮小大圖，也不要放大小圖
		}
		if d < bestDiff {
			best, bestDiff = e, d
		}
	}
	if best < 0 {
		return 0
	}
	sz := binary.LittleEndian.Uint32(starICO[best+8:])
	off := binary.LittleEndian.Uint32(starICO[best+12:])
	if int(off+sz) > len(starICO) {
		return 0
	}
	data := starICO[off : off+sz]
	h, _, _ := pCreateIconFromResourceEx.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(sz), 1, 0x00030000, uintptr(size), uintptr(size), 0)
	return h
}

// 設定視窗左上角與工作列的圖示（大小依螢幕縮放）
func setWindowIcon(hwnd uintptr, dpi int) {
	if dpi < 96 {
		dpi = 96
	}
	if big := iconFromICO(32 * dpi / 96); big != 0 {
		pSendMessageW.Call(hwnd, 0x0080, 1, big) // WM_SETICON, ICON_BIG
	}
	if small := iconFromICO(16 * dpi / 96); small != 0 {
		pSendMessageW.Call(hwnd, 0x0080, 0, small) // WM_SETICON, ICON_SMALL
	}
}
