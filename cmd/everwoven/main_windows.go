//go:build windows

// Windows platform layer: a native Win32 window written against the system
// DLLs with Go's syscall package (no cgo, no external libraries), GDI
// blitting with integer scaling, keyboard/mouse/XInput input, waveOut audio
// and borderless fullscreen. Everything ships inside one .exe.
package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	e "github.com/b-neless/7ds/engine"
	"github.com/b-neless/7ds/game"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	winmm    = syscall.NewLazyDLL("winmm.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")

	pRegisterClassExW    = user32.NewProc("RegisterClassExW")
	pCreateWindowExW     = user32.NewProc("CreateWindowExW")
	pDefWindowProcW      = user32.NewProc("DefWindowProcW")
	pPeekMessageW        = user32.NewProc("PeekMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessageW    = user32.NewProc("DispatchMessageW")
	pPostQuitMessage     = user32.NewProc("PostQuitMessage")
	pDestroyWindow       = user32.NewProc("DestroyWindow")
	pGetDC               = user32.NewProc("GetDC")
	pLoadCursorW         = user32.NewProc("LoadCursorW")
	pGetClientRect       = user32.NewProc("GetClientRect")
	pAdjustWindowRect    = user32.NewProc("AdjustWindowRect")
	pGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	pSetWindowLongPtrW   = user32.NewProc("SetWindowLongPtrW")
	pSetWindowPos        = user32.NewProc("SetWindowPos")
	pGetWindowRect       = user32.NewProc("GetWindowRect")
	pMonitorFromWindow   = user32.NewProc("MonitorFromWindow")
	pGetMonitorInfoW     = user32.NewProc("GetMonitorInfoW")
	pValidateRect        = user32.NewProc("ValidateRect")
	pSetProcessDPIAware  = user32.NewProc("SetProcessDPIAware")
	pMessageBoxW         = user32.NewProc("MessageBoxW")
	pSendMessageW        = user32.NewProc("SendMessageW")
	pShowWindow          = user32.NewProc("ShowWindow")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	pCreateIconIndirect  = user32.NewProc("CreateIconIndirect")
	pShowCursor          = user32.NewProc("ShowCursor")

	pStretchDIBits     = gdi32.NewProc("StretchDIBits")
	pSetStretchBltMode = gdi32.NewProc("SetStretchBltMode")
	pPatBlt            = gdi32.NewProc("PatBlt")
	pCreateDIBSection  = gdi32.NewProc("CreateDIBSection")
	pCreateBitmap      = gdi32.NewProc("CreateBitmap")

	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")

	pWaveOutOpen          = winmm.NewProc("waveOutOpen")
	pWaveOutPrepareHeader = winmm.NewProc("waveOutPrepareHeader")
	pWaveOutWrite         = winmm.NewProc("waveOutWrite")
	pWaveOutReset         = winmm.NewProc("waveOutReset")
	pWaveOutClose         = winmm.NewProc("waveOutClose")
	pTimeBeginPeriod      = winmm.NewProc("timeBeginPeriod")

	pDwmFlush = dwmapi.NewProc("DwmFlush")
)

const (
	wsOverlappedWindow = 0x00CF0000
	wsVisible          = 0x10000000
	wsPopup            = 0x80000000
	csOwnDC            = 0x0020
	csHRedraw          = 0x0002
	csVRedraw          = 0x0001

	wmDestroy     = 0x0002
	wmSize        = 0x0005
	wmSetFocus    = 0x0007
	wmKillFocus   = 0x0008
	wmPaint       = 0x000F
	wmClose       = 0x0010
	wmEraseBkgnd  = 0x0014
	wmSetIcon     = 0x0080
	wmKeyDown     = 0x0100
	wmKeyUp       = 0x0101
	wmChar        = 0x0102
	wmSysKeyDown  = 0x0104
	wmSysKeyUp    = 0x0105
	wmMouseMove   = 0x0200
	wmLButtonDown = 0x0201
	wmLButtonUp   = 0x0202
	wmRButtonDown = 0x0204
	wmRButtonUp   = 0x0205
	wmMButtonDown = 0x0207
	wmMButtonUp   = 0x0208
	wmMouseWheel  = 0x020A
	pmRemove      = 0x0001
	wmQuit        = 0x0012
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type point struct{ X, Y int32 }

type msg struct {
	hwnd     uintptr
	message  uint32
	wParam   uintptr
	lParam   uintptr
	time     uint32
	pt       point
	lPrivate uint32
}

type rect struct{ Left, Top, Right, Bottom int32 }

type monitorInfo struct {
	cbSize    uint32
	rcMonitor rect
	rcWork    rect
	dwFlags   uint32
}

type bitmapInfoHeader struct {
	biSize          uint32
	biWidth         int32
	biHeight        int32
	biPlanes        uint16
	biBitCount      uint16
	biCompression   uint32
	biSizeImage     uint32
	biXPelsPerMeter int32
	biYPelsPerMeter int32
	biClrUsed       uint32
	biClrImportant  uint32
}

type bitmapInfo struct {
	h      bitmapInfoHeader
	colors [4]byte
}

type iconInfo struct {
	fIcon    int32
	xHotspot uint32
	yHotspot uint32
	hbmMask  uintptr
	hbmColor uintptr
}

// ---------------------------------------------------------------------------

type platform struct {
	hwnd       uintptr
	hdc        uintptr
	cw, ch     int32
	keys       [256]bool
	quit       bool
	g          *game.Game
	in         *e.Input
	fb         *e.Image
	bmi        bitmapInfo
	fullscreen bool
	winRect    rect
	clear      bool
	ox, oy     int32
	scale      float64
	lastMouse  time.Time
	mouseX     int32
	mouseY     int32
	pad        *xinput
	audioOK    bool
	frames     int
	saveDir    string
}

var plat *platform

func utf16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

func wndProc(hwnd, umsg, wparam, lparam uintptr) uintptr {
	p := plat
	switch uint32(umsg) {
	case wmClose:
		p.quit = true
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		pValidateRect.Call(hwnd, 0)
		return 0
	case wmSize:
		p.cw = int32(lparam & 0xFFFF)
		p.ch = int32((lparam >> 16) & 0xFFFF)
		p.clear = true
		return 0
	case wmKillFocus:
		for i := range p.keys {
			p.keys[i] = false
		}
		p.in.ReleaseAll()
		return 0
	case wmKeyDown, wmSysKeyDown:
		vk := int(wparam & 0xFF)
		alt := lparam&(1<<29) != 0
		if vk == 0x0D && alt {
			p.toggleFullscreen()
			return 0
		}
		if vk == game.VKF11 {
			p.toggleFullscreen()
			return 0
		}
		if vk == game.VKF12 {
			p.screenshot()
			return 0
		}
		if vk == 0x73 && alt { // Alt+F4
			p.quit = true
			return 0
		}
		if lparam&(1<<30) == 0 {
			p.in.LastKey = vk
		}
		p.keys[vk] = true
		if uint32(umsg) == wmSysKeyDown && vk != 0x12 {
			return 0
		}
		if vk == 0x12 || vk == 0x79 {
			return 0
		}
	case wmKeyUp, wmSysKeyUp:
		p.keys[wparam&0xFF] = false
		if uint32(umsg) == wmSysKeyUp {
			return 0
		}
	case wmChar:
		r := rune(wparam)
		if r == 8 {
			p.in.Backspace++
		} else if r == 13 {
			p.in.Text = append(p.in.Text, '\n')
		} else if r == 9 {
			p.in.Text = append(p.in.Text, '\t') // Tab, for the speech bar's volume
		} else if r >= 32 {
			p.in.Text = append(p.in.Text, r)
		}
		return 0
	case wmMouseMove:
		x, y := int32(int16(lparam&0xFFFF)), int32(int16((lparam>>16)&0xFFFF))
		if abs32(x-p.mouseX) > 1 || abs32(y-p.mouseY) > 1 {
			p.lastMouse = time.Now()
			p.in.MouseMoved = true
		}
		p.mouseX, p.mouseY = x, y
		p.updateMouse()
		return 0
	case wmLButtonDown, wmLButtonUp, wmRButtonDown, wmRButtonUp, wmMButtonDown, wmMButtonUp:
		p.lastMouse = time.Now()
		down := umsg == wmLButtonDown || umsg == wmRButtonDown || umsg == wmMButtonDown
		btn := 0
		switch uint32(umsg) {
		case wmRButtonDown, wmRButtonUp:
			btn = 1
		case wmMButtonDown, wmMButtonUp:
			btn = 2
		}
		p.in.SetMouse(btn, down)
		return 0
	case wmMouseWheel:
		d := int16((wparam >> 16) & 0xFFFF)
		if d > 0 {
			p.in.Wheel++
		} else if d < 0 {
			p.in.Wheel--
		}
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, umsg, wparam, lparam)
	return r
}

func abs32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

func (p *platform) updateMouse() {
	if p.scale <= 0 {
		return
	}
	p.in.MouseX = int(float64(p.mouseX-p.ox) / p.scale)
	p.in.MouseY = int(float64(p.mouseY-p.oy) / p.scale)
}

func (p *platform) createWindow() error {
	hinst, _, _ := pGetModuleHandleW.Call(0)
	cursor, _, _ := pLoadCursorW.Call(0, 32512)
	icon := makeIcon(32)
	iconSm := makeIcon(16)
	cls := utf16("EverwovenWindow")
	wc := wndClassEx{style: csOwnDC | csHRedraw | csVRedraw, lpfnWndProc: syscall.NewCallback(wndProc), hInstance: hinst, hCursor: cursor, lpszClassName: cls, hIcon: icon, hIconSm: iconSm}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf("RegisterClassEx: %v", err)
	}
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	scale := int(math.Min(float64(int(sw)-80)/game.ScreenW, float64(int(sh)-120)/game.ScreenH))
	if s := p.g.Set.Scale; s > 0 && s < scale {
		scale = s
	}
	if scale < 1 {
		scale = 1
	}
	r := rect{0, 0, int32(game.ScreenW * scale), int32(game.ScreenH * scale)}
	pAdjustWindowRect.Call(uintptr(unsafe.Pointer(&r)), wsOverlappedWindow, 0)
	w, h := r.Right-r.Left, r.Bottom-r.Top
	x, y := (int32(sw)-w)/2, (int32(sh)-h)/2
	hwnd, _, err := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(utf16("Everwoven"))),
		wsOverlappedWindow|wsVisible, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, hinst, 0)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowEx: %v", err)
	}
	p.hwnd = hwnd
	pSendMessageW.Call(hwnd, wmSetIcon, 1, icon)
	pSendMessageW.Call(hwnd, wmSetIcon, 0, iconSm)
	p.hdc, _, _ = pGetDC.Call(hwnd)
	pSetStretchBltMode.Call(p.hdc, 3)
	var cr rect
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))
	p.cw, p.ch = cr.Right, cr.Bottom
	pShowWindow.Call(hwnd, 5)
	pSetForegroundWindow.Call(hwnd)
	if p.g.Set.Fullscreen {
		p.setFullscreen(true)
	}
	return nil
}

func (p *platform) setFullscreen(on bool) {
	if on == p.fullscreen {
		return
	}
	gwlStyle := ^uintptr(15) // -16
	if on {
		pGetWindowRect.Call(p.hwnd, uintptr(unsafe.Pointer(&p.winRect)))
		mon, _, _ := pMonitorFromWindow.Call(p.hwnd, 2)
		mi := monitorInfo{}
		mi.cbSize = uint32(unsafe.Sizeof(mi))
		pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
		pSetWindowLongPtrW.Call(p.hwnd, gwlStyle, wsPopup|wsVisible)
		r := mi.rcMonitor
		pSetWindowPos.Call(p.hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), 0x0020|0x0200|0x0040)
	} else {
		pSetWindowLongPtrW.Call(p.hwnd, gwlStyle, wsOverlappedWindow|wsVisible)
		r := p.winRect
		pSetWindowPos.Call(p.hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), 0x0020|0x0200|0x0040)
	}
	p.fullscreen = on
	p.g.Set.Fullscreen = on
	p.clear = true
}

func (p *platform) toggleFullscreen() { p.setFullscreen(!p.fullscreen) }

func (p *platform) present() {
	if p.cw <= 0 || p.ch <= 0 {
		return
	}
	sx := float64(p.cw) / game.ScreenW
	sy := float64(p.ch) / game.ScreenH
	s := math.Min(sx, sy)
	if s >= 1 {
		s = math.Floor(s)
	}
	dw, dh := int32(game.ScreenW*s), int32(game.ScreenH*s)
	ox, oy := (p.cw-dw)/2, (p.ch-dh)/2
	if ox != p.ox || oy != p.oy || s != p.scale {
		p.clear = true
	}
	p.ox, p.oy, p.scale = ox, oy, s
	if p.clear {
		pPatBlt.Call(p.hdc, 0, 0, uintptr(p.cw), uintptr(p.ch), 0x00000042)
		p.clear = false
	}
	pStretchDIBits.Call(p.hdc, uintptr(ox), uintptr(oy), uintptr(dw), uintptr(dh), 0, 0, game.ScreenW, game.ScreenH,
		uintptr(unsafe.Pointer(&p.fb.Pix[0])), uintptr(unsafe.Pointer(&p.bmi)), 0, 0x00CC0020)
}

func (p *platform) pump() {
	var m msg
	for {
		r, _, _ := pPeekMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, pmRemove)
		if r == 0 {
			return
		}
		if m.message == wmQuit {
			p.quit = true
			return
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

// mapInput converts raw key/mouse/pad state into game actions.
func (p *platform) mapInput() {
	in := p.in
	g := p.g
	var pad padState
	if p.pad != nil {
		pad = p.pad.poll()
	}
	playing := g.State == game.StPlay && !g.UI.Modal()
	for a := e.Action(0); a < e.NumActions; a++ {
		down := g.Set.Held(a, &p.keys) || pad.action(a)
		if playing && a == e.AAttack && in.MouseHeld(0) {
			down = true
		}
		if playing && a == e.ABlock && in.MouseHeld(1) {
			down = true
		}
		in.SetAction(a, down)
	}
	in.AxisX, in.AxisY = pad.lx, pad.ly
	if pad.lx != 0 || pad.ly != 0 {
		in.UsingPad = true
	}
	in.UsingMouse = time.Since(p.lastMouse) < 2*time.Second && !in.UsingPad
	if in.UsingMouse {
		in.UsingPad = false
	}
}

func (p *platform) screenshot() {
	dir := filepath.Join(p.saveDir, "screenshots")
	os.MkdirAll(dir, 0o755)
	path := filepath.Join(dir, time.Now().Format("2006-01-02_15-04-05")+".png")
	if err := e.SavePNG(p.fb, path); err == nil && p.g.W != nil {
		p.g.W.Toast("Screenshot saved.", 0xe0e0e0)
	}
}

func messageBox(title, text string) {
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(utf16(text))), uintptr(unsafe.Pointer(utf16(title))), 0x10)
}

// ---------------------------------------------------------------------------
// Icon: painted at runtime from the game's own pixel art.

func makeIcon(size int) uintptr {
	img := game.PaintAppIcon(size)
	bmi := bitmapInfo{}
	bmi.h = bitmapInfoHeader{biWidth: int32(size), biHeight: -int32(size), biPlanes: 1, biBitCount: 32}
	bmi.h.biSize = uint32(unsafe.Sizeof(bmi.h))
	var bits uintptr
	hbm, _, _ := pCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hbm == 0 || bits == 0 {
		return 0
	}
	dst := unsafe.Slice((*uint32)(unsafe.Pointer(bits)), size*size)
	copy(dst, img.Pix)
	mask, _, _ := pCreateBitmap.Call(uintptr(size), uintptr(size), 1, 1, 0)
	ii := iconInfo{fIcon: 1, hbmMask: mask, hbmColor: hbm}
	h, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	return h
}

// ---------------------------------------------------------------------------
// XInput gamepad

type xinputState struct {
	packet  uint32
	buttons uint16
	lt, rt  uint8
	lx, ly  int16
	rx, ry  int16
}

type xinput struct {
	proc  *syscall.LazyProc
	ok    bool
	retry time.Time
}

type padState struct {
	buttons uint16
	lt, rt  uint8
	lx, ly  float64
}

func newXInput() *xinput {
	for _, name := range []string{"xinput1_4.dll", "xinput1_3.dll", "xinput9_1_0.dll"} {
		dll := syscall.NewLazyDLL(name)
		if dll.Load() == nil {
			pr := dll.NewProc("XInputGetState")
			if pr.Find() == nil {
				return &xinput{proc: pr, ok: true}
			}
		}
	}
	return nil
}

func (x *xinput) poll() padState {
	if !x.ok && time.Now().Before(x.retry) {
		return padState{}
	}
	var st xinputState
	r, _, _ := x.proc.Call(0, uintptr(unsafe.Pointer(&st)))
	if r != 0 {
		x.ok = false
		x.retry = time.Now().Add(2 * time.Second)
		return padState{}
	}
	x.ok = true
	ps := padState{buttons: st.buttons, lt: st.lt, rt: st.rt}
	axis := func(v int16) float64 {
		f := float64(v) / 32767
		if math.Abs(f) < 0.24 {
			return 0
		}
		return f
	}
	ps.lx, ps.ly = axis(st.lx), -axis(st.ly)
	return ps
}

func (ps padState) action(a e.Action) bool {
	b := ps.buttons
	switch a {
	case e.AUp:
		return b&0x0001 != 0 || ps.ly < -0.55
	case e.ADown:
		return b&0x0002 != 0 || ps.ly > 0.55
	case e.ALeft:
		return b&0x0004 != 0 || ps.lx < -0.55
	case e.ARight:
		return b&0x0008 != 0 || ps.lx > 0.55
	case e.AMenu:
		return b&0x0010 != 0
	case e.AInventory:
		return b&0x0020 != 0
	case e.AMap:
		return b&0x0040 != 0
	case e.AJournal:
		return b&0x0080 != 0
	case e.ABlock:
		return b&0x0100 != 0
	case e.ACast2:
		return b&0x0200 != 0
	case e.AInteract, e.AConfirm:
		return b&0x1000 != 0
	case e.ADodge, e.ACancel:
		return b&0x2000 != 0
	case e.AAttack:
		return b&0x4000 != 0
	case e.ACast:
		return b&0x8000 != 0
	case e.ARun:
		return ps.lt > 80
	case e.AInsight:
		return ps.rt > 80
	case e.AConsole:
		// LB + RB + Back together open SIN's hidden input
		return b&0x0100 != 0 && b&0x0200 != 0 && b&0x0020 != 0
	case e.AGrip:
		// hold RB and press A
		return b&0x0200 != 0 && b&0x1000 != 0
	}
	return false
}

// ---------------------------------------------------------------------------
// waveOut audio

type waveFormatEx struct {
	wFormatTag      uint16
	nChannels       uint16
	nSamplesPerSec  uint32
	nAvgBytesPerSec uint32
	nBlockAlign     uint16
	wBitsPerSample  uint16
	cbSize          uint16
}

type waveHdr struct {
	lpData          uintptr
	dwBufferLength  uint32
	dwBytesRecorded uint32
	dwUser          uintptr
	dwFlags         uint32
	dwLoops         uint32
	lpNext          uintptr
	reserved        uintptr
}

type audioOut struct {
	h    uintptr
	hdrs [4]*waveHdr
	bufs [4][]int16
	stop atomic.Bool
}

func startAudio(mix *e.Mixer) (*audioOut, error) {
	if winmm.Load() != nil {
		return nil, fmt.Errorf("winmm unavailable")
	}
	wf := waveFormatEx{wFormatTag: 1, nChannels: 2, nSamplesPerSec: e.SampleRate, wBitsPerSample: 16, nBlockAlign: 4, nAvgBytesPerSec: e.SampleRate * 4}
	a := &audioOut{}
	r, _, _ := pWaveOutOpen.Call(uintptr(unsafe.Pointer(&a.h)), 0xFFFFFFFF, uintptr(unsafe.Pointer(&wf)), 0, 0, 0)
	if r != 0 {
		return nil, fmt.Errorf("waveOutOpen failed (%d)", r)
	}
	const frames = 1024
	for i := range a.hdrs {
		a.bufs[i] = make([]int16, frames*2)
		h := &waveHdr{lpData: uintptr(unsafe.Pointer(&a.bufs[i][0])), dwBufferLength: frames * 4}
		a.hdrs[i] = h
		pWaveOutPrepareHeader.Call(a.h, uintptr(unsafe.Pointer(h)), unsafe.Sizeof(*h))
		mix.Fill(a.bufs[i])
		pWaveOutWrite.Call(a.h, uintptr(unsafe.Pointer(h)), unsafe.Sizeof(*h))
	}
	go func() {
		i := 0
		for !a.stop.Load() {
			h := a.hdrs[i]
			if atomic.LoadUint32(&h.dwFlags)&1 == 0 {
				time.Sleep(2 * time.Millisecond)
				continue
			}
			mix.Fill(a.bufs[i])
			atomic.StoreUint32(&h.dwFlags, atomic.LoadUint32(&h.dwFlags)&^1)
			pWaveOutWrite.Call(a.h, uintptr(unsafe.Pointer(h)), unsafe.Sizeof(*h))
			i = (i + 1) % len(a.hdrs)
		}
	}()
	return a, nil
}

func (a *audioOut) close() {
	a.stop.Store(true)
	time.Sleep(10 * time.Millisecond)
	pWaveOutReset.Call(a.h)
	pWaveOutClose.Call(a.h)
}

// ---------------------------------------------------------------------------

// copyOldSaves carries saves and settings over from the game's previous name
// the first time Everwoven runs. Files are copied, never moved, so the old
// folder stays intact as a backup.
func copyOldSaves(newDir, oldDir string) {
	if _, err := os.Stat(newDir); err == nil {
		return
	}
	entries, err := os.ReadDir(oldDir)
	if err != nil {
		return
	}
	os.MkdirAll(newDir, 0o755)
	for _, en := range entries {
		if en.IsDir() || en.Name() == "crash.txt" || en.Name() == "selftest.txt" {
			continue
		}
		if b, err := os.ReadFile(filepath.Join(oldDir, en.Name())); err == nil {
			os.WriteFile(filepath.Join(newDir, en.Name()), b, 0o644)
		}
	}
}

func main() {
	runtime.LockOSThread()
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	saveDir := filepath.Join(dir, "Everwoven")
	copyOldSaves(saveDir, filepath.Join(dir, "LegendsOfHearthmoor"))
	os.MkdirAll(saveDir, 0o755)
	game.OpenURL = openURL // "Check for updates" can open the download page
	selftest := len(os.Args) > 1 && os.Args[1] == "--selftest"
	if len(os.Args) > 1 && (os.Args[1] == "--artkit" || os.Args[1] == "-artkit") {
		// Everwoven.exe --artkit [folder]: write the art kit and exit
		out := "art_kit"
		if len(os.Args) > 2 {
			out = os.Args[2]
		}
		if err := game.ExportArtKit(out); err != nil {
			messageBox("Everwoven", "Could not write the art kit: "+err.Error())
			os.Exit(1)
		}
		abs, _ := filepath.Abs(out)
		messageBox("Everwoven", "Art kit written to:\n"+abs+"\n\nSee ART_SPEC.md inside it.")
		return
	}
	defer func() {
		if r := recover(); r != nil {
			msg := fmt.Sprintf("Everwoven crashed:\n\n%v\n\n%s", r, debug.Stack())
			os.WriteFile(filepath.Join(saveDir, "crash.txt"), []byte(msg), 0o644)
			if !selftest {
				messageBox("Everwoven", fmt.Sprintf("Sorry — the game crashed:\n%v\n\nDetails were written to:\n%s", r, filepath.Join(saveDir, "crash.txt")))
			} else {
				fmt.Fprintln(os.Stderr, msg)
			}
			os.Exit(2)
		}
	}()
	pSetProcessDPIAware.Call()
	pTimeBeginPeriod.Call(1)
	set := game.LoadSettings(saveDir)
	if selftest {
		set.Fullscreen = false
	}
	mix := e.NewMixer()
	g := game.NewGame(set, saveDir, mix)
	p := &platform{g: g, in: g.In, fb: e.NewImage(game.ScreenW, game.ScreenH), saveDir: saveDir}
	p.bmi.h = bitmapInfoHeader{biWidth: game.ScreenW, biHeight: -game.ScreenH, biPlanes: 1, biBitCount: 32}
	p.bmi.h.biSize = uint32(unsafe.Sizeof(p.bmi.h))
	plat = p
	if err := p.createWindow(); err != nil {
		if selftest {
			fmt.Fprintln(os.Stderr, "window:", err)
			os.Exit(3)
		}
		messageBox("Everwoven", "Could not create the game window: "+err.Error())
		return
	}
	p.pad = newXInput()
	audio, aerr := startAudio(mix)
	p.audioOK = aerr == nil
	if selftest {
		runSelfTest(p, aerr)
		return
	}
	defer func() {
		if audio != nil {
			audio.close()
		}
	}()
	step := time.Second / 60
	prev := time.Now()
	var acc time.Duration
	fpsT, fpsN := time.Now(), 0
	var lastPresent time.Time
	for !p.quit && !g.WantsQuit() {
		frameStart := time.Now()
		p.pump()
		if g.Applied == false {
			g.Applied = true
			p.setFullscreen(set.Fullscreen)
		}
		now := time.Now()
		acc += now.Sub(prev)
		prev = now
		if acc > 250*time.Millisecond {
			acc = 250 * time.Millisecond
		}
		p.mapInput()
		n := 0
		for acc >= step && n < 5 {
			g.Update()
			acc -= step
			n++
		}
		// draw the moment it is now, between the last two ticks, so motion
		// is even whatever the display's rate (game/interp.go)
		g.Interp = true
		g.RenderAlpha = float64(acc) / float64(step)
		g.Draw(p.fb)
		p.present()
		if !lastPresent.IsZero() {
			g.NoteFrame(float64(time.Since(lastPresent).Microseconds()) / 1000)
		}
		lastPresent = time.Now()
		fpsN++
		if d := time.Since(fpsT); d > time.Second {
			g.FPS = float64(fpsN) / d.Seconds()
			fpsT, fpsN = time.Now(), 0
		}
		vsynced := false
		if set.VSync && dwmapi.Load() == nil {
			if r, _, _ := pDwmFlush.Call(); r == 0 {
				vsynced = true
			}
		}
		if set.FPSCap > 0 && !vsynced {
			target := time.Second / time.Duration(set.FPSCap)
			if el := time.Since(frameStart); el < target {
				time.Sleep(target - el)
			}
		}
	}
	set.Save()
	pDestroyWindow.Call(p.hwnd)
}

// runSelfTest opens the real window, plays through the opening, renders
// frames to the screen and writes a report + screenshot. Used by CI on a
// clean Windows machine.
func runSelfTest(p *platform, aerr error) {
	g := p.g
	report := []string{fmt.Sprintf("window: %dx%d client", p.cw, p.ch)}
	if aerr != nil {
		report = append(report, "audio: unavailable ("+aerr.Error()+") — game continues silently")
	} else {
		report = append(report, "audio: waveOut opened")
	}
	if p.pad != nil {
		report = append(report, "xinput: loaded")
	} else {
		report = append(report, "xinput: not present")
	}
	frames := 0
	t0 := time.Now()
	shot := func(name string) {
		p.pump()
		g.Draw(p.fb)
		p.present()
		frames++
		path := filepath.Join(p.saveDir, "selftest_"+name+".png")
		e.SavePNG(p.fb, path)
		report = append(report, "screenshot: "+path)
	}
	if err := game.RunScript(g, "smoke", shot); err != nil {
		report = append(report, "script error: "+err.Error())
		os.WriteFile(filepath.Join(p.saveDir, "selftest.txt"), []byte(fmt.Sprint(report)), 0o644)
		os.Exit(4)
	}
	// run the live loop for a few seconds with real presentation
	for i := 0; i < 240 && !p.quit; i++ {
		p.pump()
		p.mapInput()
		g.Update()
		g.Draw(p.fb)
		p.present()
		frames++
	}
	report = append(report, pacingReport(p)...)
	if err := g.Save(2); err != nil {
		report = append(report, "save: FAILED "+err.Error())
	} else if err := g.Load(2); err != nil {
		report = append(report, "load: FAILED "+err.Error())
	} else {
		report = append(report, "save/load: ok")
	}
	el := time.Since(t0)
	report = append(report, fmt.Sprintf("frames: %d in %v", frames, el))
	out := ""
	for _, l := range report {
		out += l + "\n"
	}
	os.WriteFile(filepath.Join(p.saveDir, "selftest.txt"), []byte(out), 0o644)
	fmt.Print(out)
	pDestroyWindow.Call(p.hwnd)
	os.Exit(0)
}

// pacingReport measures, on this machine, what drawing the world costs at
// each resolution and how evenly frames reach the screen with the real
// loop (fixed ticks, interpolated frames, vsync where the desktop has it),
// and how evenly the title screen's drifting camera moves from frame to
// frame (CAMERA §10, §11).
func pacingReport(p *platform) []string {
	g := p.g
	var out []string
	saved, savedSet := g.Set.WorldRes, g.Set.WorldResSet
	cost := "world render:"
	for _, k := range []int{1, 2, 3, 4} {
		g.SetWorldRes(k)
		g.Draw(p.fb)
		t0 := time.Now()
		for i := 0; i < 40; i++ {
			g.Draw(p.fb)
		}
		cost += fmt.Sprintf(" %dx%d %.1f ms;", 320*k, 180*k, float64(time.Since(t0).Microseconds())/40/1000)
	}
	g.Set.WorldRes, g.Set.WorldResSet = saved, savedSet
	out = append(out, cost)
	g.GoToTitle()
	step := time.Second / 60
	prev := time.Now()
	var acc time.Duration
	var last time.Time
	var ivals, vel []float64
	px := math.NaN()
	for f := 0; f < 300 && !p.quit; f++ {
		p.pump()
		now := time.Now()
		acc += now.Sub(prev)
		prev = now
		for acc >= step {
			g.Update()
			acc -= step
		}
		g.Interp = true
		g.RenderAlpha = float64(acc) / float64(step)
		x, _ := g.ViewCamera()
		g.Draw(p.fb)
		p.present()
		vsynced := false
		if dwmapi.Load() == nil {
			if r, _, _ := pDwmFlush.Call(); r == 0 {
				vsynced = true
			}
		}
		if !vsynced {
			if el := time.Since(now); el < step {
				time.Sleep(step - el)
			}
		}
		t := time.Now()
		if !last.IsZero() {
			dt := t.Sub(last).Seconds()
			ivals = append(ivals, dt*1000)
			if !math.IsNaN(px) && dt > 0 {
				vel = append(vel, math.Abs(x-px)/dt)
			}
		}
		last, px = t, x
	}
	spread := func(v []float64) (mean, sd, worst float64) {
		for _, x := range v {
			mean += x / float64(len(v))
			worst = math.Max(worst, x)
		}
		for _, x := range v {
			sd += (x - mean) * (x - mean) / float64(len(v))
		}
		return mean, math.Sqrt(sd), worst
	}
	if len(ivals) > 10 {
		m, sd, w := spread(ivals)
		out = append(out, fmt.Sprintf("frame pacing: %d frames, %.2f ms mean, %.2f ms deviation, worst %.2f ms", len(ivals), m, sd, w))
	}
	if len(vel) > 10 {
		m, sd, _ := spread(vel)
		out = append(out, fmt.Sprintf("title camera: %.1f px/s, frame-to-frame speed varies %.1f%%", m, 100*sd/math.Max(m, 1e-9)))
	}
	return out
}

// openURL: a web page in the player's own browser (the system's handler
// for https links), only ever the game's own release page, only when asked.
func openURL(url string) error {
	if !strings.HasPrefix(url, "https://github.com/b-neless/7ds/") {
		return fmt.Errorf("not the game's own page")
	}
	shell32 := syscall.NewLazyDLL("shell32.dll")
	r, _, _ := shell32.NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(utf16("open"))), uintptr(unsafe.Pointer(utf16(url))), 0, 0, 1)
	if r <= 32 {
		return fmt.Errorf("Windows couldn't open it (%d)", r)
	}
	return nil
}
