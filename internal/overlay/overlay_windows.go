//go:build windows

// Package overlay shows the cat in a transparent, always-on-top, click-through
// window on Windows using plain Win32 calls (no cgo, no GUI toolkit).
package overlay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/lumiocraft/pulse/internal/beat"
	"github.com/lumiocraft/pulse/internal/viz"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")

	pRegisterClassEx     = user32.NewProc("RegisterClassExW")
	pCreateWindowEx      = user32.NewProc("CreateWindowExW")
	pDefWindowProc       = user32.NewProc("DefWindowProcW")
	pDestroyWindow       = user32.NewProc("DestroyWindow")
	pGetMessage          = user32.NewProc("GetMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessage     = user32.NewProc("DispatchMessageW")
	pPostQuitMessage     = user32.NewProc("PostQuitMessage")
	pSetTimer            = user32.NewProc("SetTimer")
	pKillTimer           = user32.NewProc("KillTimer")
	pUpdateLayeredWindow = user32.NewProc("UpdateLayeredWindow")
	pGetDC               = user32.NewProc("GetDC")
	pReleaseDC           = user32.NewProc("ReleaseDC")
	pSetWindowsHookEx    = user32.NewProc("SetWindowsHookExW")
	pUnhookWindowsHookEx = user32.NewProc("UnhookWindowsHookEx")
	pCallNextHookEx      = user32.NewProc("CallNextHookEx")
	pLoadCursor          = user32.NewProc("LoadCursorW")
	pShowWindow          = user32.NewProc("ShowWindow")
	pSetWindowPos        = user32.NewProc("SetWindowPos")
	pGetAsyncKeyState    = user32.NewProc("GetAsyncKeyState")
	pGetWindowRect       = user32.NewProc("GetWindowRect")
	pCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	pAppendMenu          = user32.NewProc("AppendMenuW")
	pTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	pDestroyMenu         = user32.NewProc("DestroyMenu")
	pGetCursorPos        = user32.NewProc("GetCursorPos")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	pSystemParametersInf = user32.NewProc("SystemParametersInfoW")
	pGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	pSetProcessDPIAware  = user32.NewProc("SetProcessDPIAware")
	pRegisterWindowMsg   = user32.NewProc("RegisterWindowMessageW")
	pCreateIconIndirect  = user32.NewProc("CreateIconIndirect")
	pDestroyIcon         = user32.NewProc("DestroyIcon")
	pPostMessage         = user32.NewProc("PostMessageW")
	pSetWindowLongPtr    = user32.NewProc("SetWindowLongPtrW")
	pGetWindowLongPtr    = user32.NewProc("GetWindowLongPtrW")
	pQueryNotifState     = shell32.NewProc("SHQueryUserNotificationState")

	pCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC           = gdi32.NewProc("DeleteDC")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pCreateBitmap       = gdi32.NewProc("CreateBitmap")

	pGetModuleHandle = kernel32.NewProc("GetModuleHandleW")
	pCreateMutex     = kernel32.NewProc("CreateMutexW")

	pShellNotifyIcon = shell32.NewProc("Shell_NotifyIconW")
	pShellExecute    = shell32.NewProc("ShellExecuteW")
)

const (
	wmDestroy     = 0x0002
	wmClose       = 0x0010
	wmEndSession  = 0x0016
	wmLButtonDown = 0x0201
	wmMouseMove   = 0x0200
	wmCommand     = 0x0111
	wmTimer       = 0x0113
	wmApp         = 0x8000
	wmLButtonUp   = 0x0202
	wmRButtonUp   = 0x0205

	wsPopup          = 0x80000000
	wsExLayered      = 0x00080000
	wsExTopmost      = 0x00000008
	wsExToolWindow   = 0x00000080
	wsExNoActivate   = 0x08000000
	whKeyboardLL     = 13
	wmKeyDown        = 0x0100
	wmSysKeyDown     = 0x0104
	ulwAlpha         = 2
	acSrcOver        = 0
	acSrcAlpha       = 1
	swShowNoActivate = 4
	swpNoSize        = 0x1
	swpNoMove        = 0x2
	swpNoActivate    = 0x10
	swpNoZOrder      = 0x4
	spiGetWorkArea   = 0x30
	mfString         = 0
	mfChecked        = 8
	mfGrayed         = 1
	mfSeparator      = 0x800
	mfPopup          = 0x10
	tpmRightButton   = 0x2
	tpmReturnCmd     = 0x100
	nimAdd           = 0
	nimModify        = 1
	nimDelete        = 2
	nifMessage       = 1
	nifIcon          = 2
	nifTip           = 4

	idPause    = 1
	idAutorun  = 2
	idGitHub   = 3
	idQuit     = 4
	idSizeBase = 10

	trayMsg     = wmApp + 1
	timerID     = 1
	runKeyPath  = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValue    = "Pulse"
	oldRunValue = "LumioPulse"
	repoURL     = "https://github.com/lumiocraft/pulse"
)

var hwndTopmost = ^uintptr(0) // HWND_TOPMOST (-1)

type point struct{ X, Y int32 }
type size struct{ Cx, Cy int32 }
type rect struct{ Left, Top, Right, Bottom int32 }
type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}
type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}
type blendFunction struct{ BlendOp, BlendFlags, SourceConstantAlpha, AlphaFormat byte }
type bitmapInfoHeader struct {
	Size          uint32
	Width, Height int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPels, YPels  int32
	ClrUsed       uint32
	ClrImportant  uint32
}
type kbdLLHookStruct struct {
	VkCode, ScanCode, Flags, Time uint32
	ExtraInfo                     uintptr
}
type iconInfo struct {
	FIcon          int32
	XHot, YHot     uint32
	MaskBmp, Color uintptr
}
type notifyIconData struct {
	Size            uint32
	Hwnd            uintptr
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            uintptr
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Version         uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GuidItem        windows.GUID
	BalloonIcon     uintptr
}

// Extra menu ids.
const (
	idFullscreen = 5
	idStageBase  = 80
	idCaptions   = 90
	idGainBase   = 60
	idCalm       = 9
	idConfetti   = 14
	idDemo       = 7
	idResetPos   = 8
	idLock       = 6
	idKindBase   = 20
	idCrewBase   = 100
	idStyleBase  = 40 // 40 = auto, 41.. = fixed dances
	wsExTransp   = 0x20
	gwlExStyle   = -20
	swHide       = 0
)

// Config is stored in %AppData%\Pulse\config.json.
type Config struct {
	Stage      int
	NoCaptions bool
	X, Y       int32
	Scale      float64
	Set        bool
	Kind       int  // lead pet
	Crew       int  // 1..3 panels
	Style      int  // 0 = change dance automatically, 1.. = one fixed dance
	KeepInGame bool // true = do NOT hide in full-screen apps
	Gain       int  // 0 normal, 1 gentle, 2 boosted, 3 extra
	Calm       bool // reduced motion, no confetti
	NoConfetti bool
	Demo       bool // animate to an internal synthetic beat, without reading audio
	Lock       bool // click-through: panels ignore the mouse
}

var sizes = []struct {
	Name  string
	Scale float64
}{{"Tiny", 0.6}, {"Small", 0.8}, {"Medium", 1.0}, {"Large", 1.4}}

type app struct {
	combo    int
	comboAt  time.Time
	version  string
	hwnd     uintptr
	cfg      Config
	model    *viz.Model
	rend     *viz.Renderer
	det      *beat.Detector
	meter    meter
	memDC    uintptr
	dib      uintptr
	oldBmp   uintptr
	bits     []byte
	prev     []byte
	last     time.Time
	interval int
	paused   bool
	hidden   bool
	icon     uintptr
	taskbar  uint32
	posAtDn  rect
	dragFrom point
	dragging bool
	pressed  bool
	lastTop  time.Time
	lastFS   time.Time

	selftest bool
	ticks    int
	failure  string
}

var theApp *app

func cfgPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "Pulse", "config.json")
}

// oldCfgPath is where versions before 1.2.0 stored the settings.
func oldCfgPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "Lumio", "Pulse", "config.json")
}

func (a *app) loadConfig() {
	a.cfg = Config{Scale: 1.0, Crew: 1}
	b, err := os.ReadFile(cfgPath())
	if err != nil {
		b, err = os.ReadFile(oldCfgPath())
	}
	if err == nil {
		_ = json.Unmarshal(b, &a.cfg)
	}
	if math.IsNaN(a.cfg.Scale) || math.IsInf(a.cfg.Scale, 0) || a.cfg.Scale < 0.4 || a.cfg.Scale > 3 {
		a.cfg.Scale = 1.0
	}
	if a.cfg.Crew < 1 || a.cfg.Crew > 3 {
		a.cfg.Crew = 1
	}
	if a.cfg.Kind < 0 || a.cfg.Kind >= int(viz.NumKinds) {
		a.cfg.Kind = 0
	}
	if a.cfg.Stage < 0 || a.cfg.Stage > 4 {
		a.cfg.Stage = 0
	}
	if a.cfg.Gain < 0 || a.cfg.Gain > 3 {
		a.cfg.Gain = 0
	}
	if a.cfg.Style < 0 || a.cfg.Style > int(viz.NumStyles) {
		a.cfg.Style = 0
	}
}

func (a *app) saveConfig() {
	if a.selftest {
		return
	}
	p := cfgPath()
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	b, _ := json.MarshalIndent(a.cfg, "", "  ")
	_ = os.WriteFile(p, b, 0o644)
}

func u16(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

// crew lists the pets: the chosen one first, then the next kinds in the list.
func (a *app) crew() []viz.Kind {
	var ks []viz.Kind
	for i := 0; i < a.cfg.Crew; i++ {
		ks = append(ks, viz.Kind((a.cfg.Kind+i)%int(viz.NumKinds)))
	}
	return ks
}

func (a *app) applyStyle() {
	if a.cfg.Style == 0 {
		a.model.Style = viz.Auto
	} else {
		a.model.Style = viz.Style(a.cfg.Style - 1)
	}
}

// Run starts the overlay and blocks until the user quits.
// scale overrides the saved size when > 0. With selftest it runs a short
// automatic check with a synthetic beat and returns an error if it fails.
func Run(version string, scale float64, selftest bool) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	pSetProcessDPIAware.Call()
	initCOM()
	mname := `Local\PulseSingleton`
	if selftest {
		mname += "Test"
	}
	name := u16(mname)
	h, _, err := pCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return fmt.Errorf("mutex: %w", err)
	}
	defer windows.CloseHandle(windows.Handle(h))
	if err == windows.ERROR_ALREADY_EXISTS {
		return nil // already running, quietly do nothing
	}

	a := &app{version: version, last: time.Now(), interval: 50, det: beat.New(), selftest: selftest}
	theApp = a
	a.loadConfig()
	if selftest {
		a.cfg = Config{Scale: 1, Crew: 1}
	}
	if !math.IsNaN(scale) && !math.IsInf(scale, 0) && scale > 0 {
		a.cfg.Scale = math.Max(.4, math.Min(3, scale))
	}
	a.model = viz.NewModel(time.Now().UnixNano(), a.crew()...)
	a.applyStyle()
	a.rend = a.newRenderer()
	a.taskbar = uint32(a.regMsg("TaskbarCreated"))

	inst, _, _ := pGetModuleHandle.Call(0)
	cur, _, _ := pLoadCursor.Call(0, 32649)
	cls := u16("PulseWindow")
	wc := wndClassEx{Size: uint32(unsafe.Sizeof(wndClassEx{})), WndProc: syscall.NewCallback(wndProc), Instance: inst, Cursor: cur, ClassName: cls}
	if r, _, e := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf("RegisterClassEx: %w", e)
	}
	ex := uintptr(wsExLayered | wsExTopmost | wsExToolWindow | wsExNoActivate)
	if a.cfg.Lock {
		ex |= wsExTransp
	}
	hwnd, _, e := pCreateWindowEx.Call(ex,
		uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16("Pulse"))), wsPopup,
		0, 0, uintptr(a.rend.W), uintptr(a.rend.H), 0, 0, inst, 0)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowEx: %w", e)
	}
	a.hwnd = hwnd
	if err := a.makeSurface(); err != nil {
		pDestroyWindow.Call(hwnd)
		return err
	}
	defer a.freeSurface()
	a.placeInitial()
	a.draw()
	pShowWindow.Call(hwnd, swShowNoActivate)
	a.addTray()
	pSetTimer.Call(hwnd, timerID, uintptr(a.interval), 0)

	var m msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	a.meter.Close()
	a.delTray()
	if a.failure != "" {
		return fmt.Errorf("selftest failed: %s", a.failure)
	}
	return nil
}

func (a *app) regMsg(s string) uintptr {
	r, _, _ := pRegisterWindowMsg.Call(uintptr(unsafe.Pointer(u16(s))))
	return r
}

// makeSurface (re)creates the memory DC + DIB the frames are copied into.
func (a *app) freeSurface() {
	if a.memDC != 0 {
		pSelectObject.Call(a.memDC, a.oldBmp)
		pDeleteObject.Call(a.dib)
		pDeleteDC.Call(a.memDC)
		a.memDC = 0
		a.dib = 0
		a.oldBmp = 0
		a.bits = nil
	}
}
func (a *app) makeSurface() error {
	a.freeSurface()
	screen, _, _ := pGetDC.Call(0)
	a.memDC, _, _ = pCreateCompatibleDC.Call(screen)
	if a.memDC == 0 {
		pReleaseDC.Call(0, screen)
		return fmt.Errorf("CreateCompatibleDC failed")
	}
	bi := bitmapInfoHeader{Size: 40, Width: int32(a.rend.W), Height: -int32(a.rend.H), Planes: 1, BitCount: 32}
	var ptr unsafe.Pointer
	a.dib, _, _ = pCreateDIBSection.Call(screen, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	pReleaseDC.Call(0, screen)
	if a.dib == 0 || ptr == nil {
		pDeleteDC.Call(a.memDC)
		a.memDC = 0
		return fmt.Errorf("CreateDIBSection failed")
	}
	a.oldBmp, _, _ = pSelectObject.Call(a.memDC, a.dib)
	n := a.rend.W * a.rend.H * 4
	a.bits = unsafe.Slice((*byte)(ptr), n)
	a.prev = make([]byte, n)
	return nil
}

func (a *app) placeInitial() {
	var wa rect
	pSystemParametersInf.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), 0)
	vx, _, _ := pGetSystemMetrics.Call(76)
	vy, _, _ := pGetSystemMetrics.Call(77)
	vw, _, _ := pGetSystemMetrics.Call(78)
	vh, _, _ := pGetSystemMetrics.Call(79)
	x := wa.Right - int32(a.rend.W) - 24
	y := wa.Bottom - int32(a.rend.H)
	if a.cfg.Set {
		cx, cy := a.cfg.X+int32(a.rend.W)/2, a.cfg.Y+int32(a.rend.H)/2
		if cx >= int32(vx) && cx < int32(vx)+int32(vw) && cy >= int32(vy) && cy < int32(vy)+int32(vh) {
			x, y = a.cfg.X, a.cfg.Y
		}
	}
	pSetWindowPos.Call(a.hwnd, hwndTopmost, uintptr(x), uintptr(y), uintptr(a.rend.W), uintptr(a.rend.H), swpNoActivate)
}

// draw renders the current scene and pushes it to the layered window.
func (a *app) draw() {
	scene := a.model.Scene()
	if a.cfg.Calm {
		scene = viz.CalmScene(scene)
	}
	img := a.rend.Render(scene)
	px := img.Pix
	// RGBA (premultiplied) -> BGRA (premultiplied)
	for i := 0; i+3 < len(px); i += 4 {
		a.bits[i], a.bits[i+1], a.bits[i+2], a.bits[i+3] = px[i+2], px[i+1], px[i], px[i+3]
	}
	if bytes.Equal(a.bits, a.prev) {
		return
	}
	copy(a.prev, a.bits)
	screen, _, _ := pGetDC.Call(0)
	sz := size{int32(a.rend.W), int32(a.rend.H)}
	src := point{}
	bf := blendFunction{BlendOp: acSrcOver, SourceConstantAlpha: 255, AlphaFormat: acSrcAlpha}
	ok, _, _ := pUpdateLayeredWindow.Call(a.hwnd, screen, 0, uintptr(unsafe.Pointer(&sz)), a.memDC,
		uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&bf)), ulwAlpha)
	if ok == 0 && a.selftest {
		a.failure = "UpdateLayeredWindow failed"
	}
	pReleaseDC.Call(0, screen)
}

// dragStep moves the window while the left button is held and handles the
// release (save position after a drag, cheer after a plain click).
func (a *app) dragStep() {
	if !a.pressed {
		return
	}
	st, _, _ := pGetAsyncKeyState.Call(0x01)
	var c point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&c)))
	dx, dy := c.X-a.dragFrom.X, c.Y-a.dragFrom.Y
	if !a.dragging && (dx > 4 || dx < -4 || dy > 4 || dy < -4) {
		a.dragging = true
	}
	if a.dragging {
		pSetWindowPos.Call(a.hwnd, 0, uintptr(a.posAtDn.Left+dx), uintptr(a.posAtDn.Top+dy), 0, 0, swpNoSize|swpNoActivate|swpNoZOrder)
	}
	if st&0x8000 == 0 { // released
		a.pressed = false
		if a.dragging {
			var r rect
			pGetWindowRect.Call(a.hwnd, uintptr(unsafe.Pointer(&r)))
			a.cfg.X, a.cfg.Y, a.cfg.Set = r.Left, r.Top, true
			a.saveConfig()
		} else {
			a.model.Pet()
		}
	}
}

// fullscreenApp reports whether a game, video or presentation owns the screen.
func fullscreenApp() bool {
	var st int32
	hr, _, _ := pQueryNotifState.Call(uintptr(unsafe.Pointer(&st)))
	if hr != 0 {
		return false
	}
	return st == 2 || st == 3 || st == 4 // busy / Direct3D full screen / presentation
}

// synth is the fake beat used by --selftest: 120 BPM thumps.
func synth(t float64) float64 {
	ph := t - 0.5*float64(int(t/0.5))
	v := 0.1
	for k, x := 0, ph; k < 1; k++ {
		if x < 0.4 {
			v += 0.6 * (1 - x/0.4) * (1 - x/0.4) * (1 - x/0.4)
		}
	}
	return v
}

func (a *app) tick() {
	a.dragStep()
	now := time.Now()
	dt := now.Sub(a.last).Seconds()
	if dt > 1 {
		dt = .016
		a.det.Reset()
	}
	a.last = now

	// Hide while a game or video is full screen.
	if !a.selftest && now.Sub(a.lastFS) > time.Second {
		a.lastFS = now
		if fs := !a.cfg.KeepInGame && fullscreenApp(); fs != a.hidden {
			a.hidden = fs
			if fs {
				pShowWindow.Call(a.hwnd, swHide)
			} else {
				pShowWindow.Call(a.hwnd, swShowNoActivate)
				a.prev = make([]byte, len(a.prev)) // force a repaint
			}
		}
	}

	var peak float64
	switch {
	case a.selftest:
		peak = synth(float64(a.ticks) * 0.016)
		dt = 0.016
	case a.paused || a.hidden:
		peak = 0
	case a.cfg.Demo:
		peak = synth(float64(now.UnixNano()%int64(time.Hour)) / 1e9)
	default:
		peak = a.meter.Peak()
	}
	peak *= []float64{1, .55, 1.6, 2.4}[a.cfg.Gain]
	out := a.det.Feed(peak, dt)
	if out.Beat {
		a.combo++
		if a.combo > 99999 {
			a.combo = 99999
		}
		a.comboAt = now
	}
	if now.Sub(a.comboAt) > 3*time.Second {
		a.combo = 0
	}
	a.rend.Combo = a.combo
	a.model.Update(dt, out)
	if !a.hidden {
		a.draw()
	}
	if a.selftest {
		a.selfStep()
		return
	}
	iv := a.model.IntervalMS()
	if a.hidden || a.paused {
		iv = 500
	} else if iv > 50 {
		iv = 50 // keep listening so the first beat is not missed
	}
	if iv != a.interval {
		a.interval = iv
		pSetTimer.Call(a.hwnd, timerID, uintptr(iv), 0)
	}
	// Other topmost windows (the taskbar...) can steal the top spot; reclaim it.
	if !a.hidden && now.Sub(a.lastTop) > 3*time.Second {
		a.lastTop = now
		pSetWindowPos.Call(a.hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
	}
}

// selfStep drives --selftest: every pet, a crew of three, every dance, then check the pixels.
func (a *app) selfStep() {
	a.ticks++
	switch {
	case a.ticks%35 == 0 && a.ticks <= 245:
		a.cfg.Kind = (a.cfg.Kind + 1) % int(viz.NumKinds)
		a.rebuild()
	case a.ticks == 180:
		a.cfg.Stage = 1
		a.rebuild()
	case a.ticks == 330:
		a.cfg.Crew = 3
		a.rebuild()
	case a.ticks >= 340 && a.ticks < 460 && a.ticks%20 == 0:
		a.cfg.Style = (a.ticks-340)/20 + 1
		a.applyStyle()
	case a.ticks == 455:
		a.command(idGainBase + 2)
		if a.cfg.Gain != 2 {
			a.failure = "response level not set"
		}
	case a.ticks == 460:
		a.command(idCalm)
		a.command(idConfetti)
	case a.ticks == 465:
		a.command(idDemo)
		if !a.cfg.Demo {
			a.failure = "demo toggle failed"
		}
		a.command(idDemo)
		a.command(idResetPos)
	case a.ticks == 480:
		// Is the window really on screen with something painted in it?
		n := 0
		for i := 3; i < len(a.bits); i += 4 {
			if a.bits[i] > 0 {
				n++
			}
		}
		if n < 5000 {
			a.failure = fmt.Sprintf("only %d painted pixels", n)
		}
		if a.det.Feed(0, 0.016).Silence < 0 {
			a.failure = "detector broken"
		}
		pm := &meter{}
		pm.open()
		fmt.Printf("selftest: %d frames, %d painted pixels, beats counted %d, audio meter available: %v\n", a.ticks, n, a.model.Beats(), pm.Ok)
		pm.Close()
		pPostMessage.Call(a.hwnd, wmClose, 0, 0)
	}
	if a.ticks <= 480 && a.interval != 8 {
		a.interval = 8
		pSetTimer.Call(a.hwnd, timerID, 8, 0)
	}
}

func wndProc(hwnd, m, wParam, lParam uintptr) uintptr {
	a := theApp
	if a != nil {
		switch uint32(m) {
		case wmTimer:
			a.tick()
			return 0
		case wmLButtonDown:
			pGetCursorPos.Call(uintptr(unsafe.Pointer(&a.dragFrom)))
			pGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&a.posAtDn)))
			a.dragging, a.pressed = false, true
			return 0
		case wmLButtonUp:
			a.dragStep()
			return 0
		case wmRButtonUp:
			a.showMenu()
			return 0
		case wmCommand:
			a.command(int(wParam & 0xffff))
			return 0
		case trayMsg:
			switch uint32(lParam & 0xffff) {
			case wmLButtonUp:
				a.model.Pet()
			case wmRButtonUp:
				a.showMenu()
			}
			return 0
		case wmClose, wmEndSession:
			a.saveConfig()
			pDestroyWindow.Call(hwnd)
			return 0
		case wmDestroy:
			pPostQuitMessage.Call(0)
			return 0
		}
		if a.taskbar != 0 && uint32(m) == a.taskbar {
			a.addTray()
			return 0
		}
	}
	r, _, _ := pDefWindowProc.Call(hwnd, m, wParam, lParam)
	return r
}

func (a *app) autorunOn() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(runValue)
	if err != nil {
		_, _, err = k.GetStringValue(oldRunValue)
	}
	return err == nil
}

func (a *app) setAutorun(on bool) {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if on {
		if exe, err := os.Executable(); err == nil {
			_ = k.DeleteValue(oldRunValue)
			_ = k.SetStringValue(runValue, `"`+exe+`"`)
		}
	} else {
		_ = k.DeleteValue(runValue)
		_ = k.DeleteValue(oldRunValue)
	}
}

func (a *app) showMenu() {
	menu, _, _ := pCreatePopupMenu.Call()
	add := func(m uintptr, flags uintptr, id uintptr, text string) {
		pAppendMenu.Call(m, flags, id, uintptr(unsafe.Pointer(u16(text))))
	}
	chk := func(on bool) uintptr {
		if on {
			return mfString | mfChecked
		}
		return mfString
	}
	sub := func(title string, fill func(m uintptr)) {
		m, _, _ := pCreatePopupMenu.Call()
		fill(m)
		add(menu, mfPopup, m, title)
	}
	add(menu, mfString|mfGrayed, 0, "Pulse "+a.version)
	status := "Audio: waiting for an output device"
	if a.cfg.Demo {
		status = "Audio: internal demo rhythm"
	} else if a.paused {
		status = "Audio: paused"
	} else if a.meter.Ok {
		status = "Audio: speaker meter connected"
	}
	add(menu, mfString|mfGrayed, 0, status)
	add(menu, mfSeparator, 0, "")
	add(menu, chk(a.paused), idPause, "Pause (stop listening)")
	add(menu, chk(a.cfg.Demo), idDemo, "Demo mode (no audio device needed)")
	add(menu, chk(a.cfg.Calm), idCalm, "Reduced motion (no jumping or confetti)")
	sub("Theme", func(m uintptr) {
		for k := 0; k < int(viz.NumKinds); k++ {
			add(m, chk(a.cfg.Kind == k), uintptr(idKindBase+k), viz.Names[k])
		}
	})
	sub("Panels", func(m uintptr) {
		for i, t := range []string{"One panel", "Two panels", "Three panels"} {
			add(m, chk(a.cfg.Crew == i+1), uintptr(idCrewBase+i+1), t)
		}
	})
	sub("Mode", func(m uintptr) {
		add(m, chk(a.cfg.Style == 0), idStyleBase, "Surprise me (changes every 16 beats)")
		for s := 0; s < int(viz.NumStyles); s++ {
			add(m, chk(a.cfg.Style == s+1), uintptr(idStyleBase+1+s), viz.StyleNames[s])
		}
	})
	sub("Portrait filming stage (9:16)", func(m uintptr) {
		for i, n := range []string{"Off, desktop overlay", "Warm charcoal background", "Black background", "Green screen", "Transparent"} {
			add(m, chk(a.cfg.Stage == i), uintptr(idStageBase+i), n)
		}
		add(m, chk(!a.cfg.NoCaptions), idCaptions, "Beat captions and combo counter")
	})
	sub("Response level", func(m uintptr) {
		for i, n := range []string{"Normal", "Gentle", "Boosted", "Extra"} {
			add(m, chk(a.cfg.Gain == i), uintptr(idGainBase+i), n)
		}
	})
	sub("Size", func(m uintptr) {
		for i, s := range sizes {
			add(m, chk(s.Scale == a.cfg.Scale), uintptr(idSizeBase+i), s.Name)
		}
	})
	add(menu, mfSeparator, 0, "")
	add(menu, chk(!a.cfg.KeepInGame), idFullscreen, "Hide in full-screen games and videos")
	add(menu, chk(a.cfg.Lock), idLock, "Click-through (mouse passes through)")
	add(menu, chk(a.autorunOn()), idAutorun, "Start with Windows")
	add(menu, mfString, idResetPos, "Bring back to this screen")
	add(menu, mfString, idGitHub, "Pulse on GitHub")
	add(menu, mfSeparator, 0, "")
	add(menu, mfString, idQuit, "Quit")

	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(a.hwnd)
	cmd, _, _ := pTrackPopupMenu.Call(menu, tpmRightButton|tpmReturnCmd, uintptr(pt.X), uintptr(pt.Y), 0, a.hwnd, 0)
	pPostMessage.Call(a.hwnd, 0, 0, 0)
	pDestroyMenu.Call(menu)
	if cmd != 0 {
		a.command(int(cmd))
	}
}

func (a *app) command(id int) {
	switch {
	case id == idCaptions:
		a.cfg.NoCaptions = !a.cfg.NoCaptions
		a.rebuild()
	case id >= idStageBase && id < idStageBase+5:
		a.cfg.Stage = id - idStageBase
		a.rebuild()
	case id >= idGainBase && id < idGainBase+4:
		a.cfg.Gain = id - idGainBase
		a.det.Reset()
		a.saveConfig()
	case id == idCalm:
		a.cfg.Calm = !a.cfg.Calm
		a.saveConfig()
	case id == idConfetti:
		a.cfg.NoConfetti = !a.cfg.NoConfetti
		a.saveConfig()
	case id == idDemo:
		a.cfg.Demo = !a.cfg.Demo
		a.det.Reset()
		a.meter.Close()
		a.saveConfig()
	case id == idResetPos:
		a.cfg.Set = false
		a.placeInitial()
		var rr rect
		pGetWindowRect.Call(a.hwnd, uintptr(unsafe.Pointer(&rr)))
		a.cfg.X, a.cfg.Y, a.cfg.Set = rr.Left, rr.Top, true
		a.saveConfig()
	case id == idPause:
		a.paused = !a.paused
	case id == idAutorun:
		a.setAutorun(!a.autorunOn())
	case id == idGitHub:
		pShellExecute.Call(0, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(repoURL))), 0, 0, 1)
	case id == idQuit:
		pPostMessage.Call(a.hwnd, wmClose, 0, 0)
	case id == idFullscreen:
		a.cfg.KeepInGame = !a.cfg.KeepInGame
		a.saveConfig()
	case id == idLock:
		a.cfg.Lock = !a.cfg.Lock
		ex, _, _ := pGetWindowLongPtr.Call(a.hwnd, gwlEx)
		if a.cfg.Lock {
			ex |= wsExTransp
		} else {
			ex &^= wsExTransp
		}
		pSetWindowLongPtr.Call(a.hwnd, gwlEx, ex)
		a.saveConfig()
	case id >= idKindBase && id < idKindBase+int(viz.NumKinds):
		a.cfg.Kind = id - idKindBase
		a.rebuild()
	case id >= idCrewBase+1 && id <= idCrewBase+3:
		a.cfg.Crew = id - idCrewBase
		a.rebuild()
	case id >= idStyleBase && id <= idStyleBase+int(viz.NumStyles):
		a.cfg.Style = id - idStyleBase
		a.applyStyle()
		a.saveConfig()
	case id >= idSizeBase && id < idSizeBase+len(sizes):
		a.cfg.Scale = sizes[id-idSizeBase].Scale
		a.rebuild()
	}
}

// gwlExStyleAbs is |GWL_EXSTYLE| (-20) so it can be turned into the uintptr form -20.
var gwlEx = ^uintptr(19) // GWL_EXSTYLE (-20)

// rebuild applies a change of pet, crew or size: new renderer and window size,
// keeping the pets' feet (bottom centre) where they were.
func (a *app) rebuild() {
	var r rect
	pGetWindowRect.Call(a.hwnd, uintptr(unsafe.Pointer(&r)))
	oldW, oldH := int32(a.rend.W), int32(a.rend.H)
	a.rend = a.newRenderer()
	a.model.SetCrew(a.crew()...)
	if err := a.makeSurface(); err != nil {
		a.failure = err.Error()
		pPostMessage.Call(a.hwnd, wmClose, 0, 0)
		return
	}
	nx := r.Left + oldW/2 - int32(a.rend.W)/2
	ny := r.Top + oldH - int32(a.rend.H)
	pSetWindowPos.Call(a.hwnd, hwndTopmost, uintptr(nx), uintptr(ny), uintptr(a.rend.W), uintptr(a.rend.H), swpNoActivate)
	if !a.selftest {
		a.cfg.X, a.cfg.Y, a.cfg.Set = nx, ny, true
	}
	a.saveConfig()
	a.draw()
}

func (a *app) trayData() notifyIconData {
	nd := notifyIconData{Hwnd: a.hwnd, ID: 1, Flags: nifMessage | nifIcon | nifTip, CallbackMessage: trayMsg, Icon: a.icon}
	nd.Size = uint32(unsafe.Sizeof(nd))
	tip, _ := windows.UTF16FromString("Pulse")
	copy(nd.Tip[:], tip)
	return nd
}

func (a *app) addTray() {
	if a.icon == 0 {
		a.icon = makeIcon(viz.Icon(32))
	}
	nd := a.trayData()
	pShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&nd)))
}

func (a *app) delTray() {
	nd := a.trayData()
	pShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&nd)))
	if a.icon != 0 {
		pDestroyIcon.Call(a.icon)
	}
}

// makeIcon builds an HICON from a premultiplied RGBA image.
func makeIcon(img *image.RGBA) uintptr {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	screen, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, screen)
	bi := bitmapInfoHeader{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	var ptr unsafe.Pointer
	color, _, _ := pCreateDIBSection.Call(screen, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if color == 0 {
		return 0
	}
	bits := unsafe.Slice((*byte)(ptr), w*h*4)
	px := img.Pix
	for i := 0; i+3 < len(px); i += 4 {
		bits[i], bits[i+1], bits[i+2], bits[i+3] = px[i+2], px[i+1], px[i], px[i+3]
	}
	mask, _, _ := pCreateBitmap.Call(uintptr(w), uintptr(h), 1, 1, 0)
	ii := iconInfo{FIcon: 1, MaskBmp: mask, Color: color}
	icon, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	pDeleteObject.Call(color)
	pDeleteObject.Call(mask)
	return icon
}

func (a *app) newRenderer() *viz.Renderer {
	if a.cfg.Stage > 0 {
		return viz.NewStageRenderer(a.cfg.Crew, a.cfg.Stage, !a.cfg.NoCaptions)
	}
	return viz.NewRenderer(a.cfg.Crew, a.cfg.Scale)
}
