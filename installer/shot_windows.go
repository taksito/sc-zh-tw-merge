//go:build windows

// 遊戲截圖：Star Citizen 在前景時按快速鍵（預設 F7），把遊戲畫面存成 PNG／JPG。
package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"time"
	"unsafe"
)

var (
	pGetDC               = user32.NewProc("GetDC")
	pReleaseDC           = user32.NewProc("ReleaseDC")
	pClientToScreen      = user32.NewProc("ClientToScreen")
	pMessageBeep         = user32.NewProc("MessageBeep")
	pCreateCompatibleDC  = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBmp = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObject        = gdi32.NewProc("SelectObject")
	pBitBlt              = gdi32.NewProc("BitBlt")
	pGetDIBits           = gdi32.NewProc("GetDIBits")
	pDeleteObject        = gdi32.NewProc("DeleteObject")
	pDeleteDC            = gdi32.NewProc("DeleteDC")
	shotOn               bool
	shotKey              = hotkey{VK: 0x76, Label: "F7"}
	shotDir              string
	shotFmt              = "png"
	shotMute             bool
	shotBusy             bool
)

type shotOpts struct {
	On   bool   `json:"on"`
	Key  hotkey `json:"key"`
	Dir  string `json:"dir"`
	Fmt  string `json:"fmt"`
	Mute bool   `json:"mute"`
}

type bitmapInfoHeader struct {
	size                   uint32
	width, height          int32
	planes, bitCount       uint16
	compression, sizeImage uint32
	xPels, yPels           int32
	clrUsed, clrImportant  uint32
}

func defaultShotDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Pictures", "Star Citizen 截圖")
}

func setShot(o shotOpts) bool {
	quickMu.Lock()
	shotOn = o.On
	if o.Key.VK != 0 {
		shotKey = o.Key
	}
	shotDir = o.Dir
	if shotDir == "" {
		shotDir = defaultShotDir()
	}
	if o.Fmt == "jpg" {
		shotFmt = "jpg"
	} else {
		shotFmt = "png"
	}
	shotMute = o.Mute
	quickMu.Unlock()
	return refreshHook()
}

// 截下遊戲視窗內容（從螢幕上抓，無邊框視窗／視窗模式都可以）
func grabWindow(h uintptr) (*image.RGBA, error) {
	var rc rect
	pGetClientRect.Call(h, uintptr(unsafe.Pointer(&rc)))
	pt := struct{ x, y int32 }{0, 0}
	pClientToScreen.Call(h, uintptr(unsafe.Pointer(&pt)))
	w, hgt := rc.right-rc.left, rc.bottom-rc.top
	if w <= 0 || hgt <= 0 {
		return nil, errors.New("遊戲視窗大小是 0（可能縮小了）")
	}
	sdc, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, sdc)
	mdc, _, _ := pCreateCompatibleDC.Call(sdc)
	defer pDeleteDC.Call(mdc)
	bmp, _, _ := pCreateCompatibleBmp.Call(sdc, uintptr(w), uintptr(hgt))
	if bmp == 0 {
		return nil, errors.New("記憶體不足，無法截圖")
	}
	defer pDeleteObject.Call(bmp)
	old, _, _ := pSelectObject.Call(mdc, bmp)
	pBitBlt.Call(mdc, 0, 0, uintptr(w), uintptr(hgt), sdc, uintptr(pt.x), uintptr(pt.y), 0x00CC0020|0x40000000) // SRCCOPY|CAPTUREBLT
	pSelectObject.Call(mdc, old)
	bi := bitmapInfoHeader{width: w, height: -hgt, planes: 1, bitCount: 32}
	bi.size = uint32(unsafe.Sizeof(bi))
	img := image.NewRGBA(image.Rect(0, 0, int(w), int(hgt)))
	if r, _, _ := pGetDIBits.Call(mdc, bmp, 0, uintptr(hgt), uintptr(unsafe.Pointer(&img.Pix[0])), uintptr(unsafe.Pointer(&bi)), 0); r == 0 {
		return nil, errors.New("讀取畫面失敗")
	}
	black := true
	p := img.Pix
	for i := 0; i < len(p); i += 4 {
		p[i], p[i+2] = p[i+2], p[i] // BGRA → RGBA
		p[i+3] = 255
		if black && (p[i]|p[i+1]|p[i+2]) > 8 {
			black = false
		}
	}
	if black {
		return img, errors.New("截到的是全黑畫面：遊戲可能是「全螢幕」模式，請改成「無邊框視窗」")
	}
	return img, nil
}

// 縮圖給介面顯示
func thumb(img *image.RGBA, maxW int) string {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 {
		return ""
	}
	tw := maxW
	if w < tw {
		tw = w
	}
	th := h * tw / w
	t := image.NewRGBA(image.Rect(0, 0, tw, th))
	for y := 0; y < th; y++ {
		sy := y * h / th
		for x := 0; x < tw; x++ {
			sx := x * w / tw
			copy(t.Pix[(y*tw+x)*4:(y*tw+x)*4+4], img.Pix[(sy*w+sx)*4:(sy*w+sx)*4+4])
		}
	}
	var buf bytes.Buffer
	jpeg.Encode(&buf, t, &jpeg.Options{Quality: 80})
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func takeShot(h uintptr) {
	quickMu.Lock()
	if shotBusy {
		quickMu.Unlock()
		return
	}
	shotBusy = true
	dir, format, mute := shotDir, shotFmt, shotMute
	quickMu.Unlock()
	defer func() { quickMu.Lock(); shotBusy = false; quickMu.Unlock() }()

	img, err := grabWindow(h)
	if img == nil {
		evalJS("STAR.shotDone", "", "", err.Error())
		return
	}
	if !mute {
		pMessageBeep.Call(0x40) // MB_ICONASTERISK：截圖完成的提示音
	}
	warn := ""
	if err != nil {
		warn = err.Error()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		evalJS("STAR.shotDone", "", "", "無法建立資料夾："+dir)
		return
	}
	name := "SC_" + time.Now().Format("2006-01-02_15-04-05")
	path := filepath.Join(dir, name+"."+format)
	for i := 2; ; i++ {
		if _, err := os.Stat(path); err != nil {
			break
		}
		path = filepath.Join(dir, fmt.Sprintf("%s_%d.%s", name, i, format))
	}
	f, err := os.Create(path)
	if err != nil {
		evalJS("STAR.shotDone", "", "", "無法存檔："+err.Error())
		return
	}
	if format == "jpg" {
		err = jpeg.Encode(f, img, &jpeg.Options{Quality: 95})
	} else {
		err = (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(f, img)
	}
	f.Close()
	if err != nil {
		evalJS("STAR.shotDone", "", "", "存檔失敗："+err.Error())
		return
	}
	evalJS("STAR.shotDone", path, thumb(img, 320), warn)
}
