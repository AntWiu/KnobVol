	//go:build windows

	// VolumePorApp - controla o volume de UM app especifico (Spotify, YouTube no navegador, etc.)
	// com o botao/rodinha do teclado, sem mexer no volume geral do PC.
	// Sem dependencias externas: apenas a API do Windows e a biblioteca padrao do Go.
	package main

	import (
		"encoding/json"
		"fmt"
		"math"
		"os"
		"os/exec"
		"path/filepath"
		"runtime"
		"sort"
		"strings"
		"syscall"
		"unicode/utf16"
		"unsafe"
	)

	func init() { runtime.LockOSThread() }

	// ================================================================ DLLs / procs

	var (
		user32   = syscall.NewLazyDLL("user32.dll")
		kernel32 = syscall.NewLazyDLL("kernel32.dll")
		shell32  = syscall.NewLazyDLL("shell32.dll")
		ole32    = syscall.NewLazyDLL("ole32.dll")
		gdi32    = syscall.NewLazyDLL("gdi32.dll")
		gdiplus  = syscall.NewLazyDLL("gdiplus.dll")
		dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
		comdlg32 = syscall.NewLazyDLL("comdlg32.dll")

		pGetOpenFileName = comdlg32.NewProc("GetOpenFileNameW")

		pRegisterClassEx   = user32.NewProc("RegisterClassExW")
		pCreateWindowEx    = user32.NewProc("CreateWindowExW")
		pDestroyWindow     = user32.NewProc("DestroyWindow")
		pDefWindowProc     = user32.NewProc("DefWindowProcW")
		pGetMessage        = user32.NewProc("GetMessageW")
		pTranslateMessage  = user32.NewProc("TranslateMessage")
		pDispatchMessage   = user32.NewProc("DispatchMessageW")
		pPostQuitMessage   = user32.NewProc("PostQuitMessage")
		pPostMessage       = user32.NewProc("PostMessageW")
		pSendMessage       = user32.NewProc("SendMessageW")
		pCreatePopupMenu   = user32.NewProc("CreatePopupMenu")
		pAppendMenu        = user32.NewProc("AppendMenuW")
		pTrackPopupMenu    = user32.NewProc("TrackPopupMenu")
		pDestroyMenu       = user32.NewProc("DestroyMenu")
		pGetCursorPos      = user32.NewProc("GetCursorPos")
		pSetForegroundWin  = user32.NewProc("SetForegroundWindow")
		pLoadIcon          = user32.NewProc("LoadIconW")
		pLoadCursor        = user32.NewProc("LoadCursorW")
		pSetCursor         = user32.NewProc("SetCursor")
		pSetWindowsHookEx  = user32.NewProc("SetWindowsHookExW")
		pUnhookWindowsHook = user32.NewProc("UnhookWindowsHookEx")
		pCallNextHook      = user32.NewProc("CallNextHookEx")
		pGetAsyncKeyState  = user32.NewProc("GetAsyncKeyState")
		pSetTimer          = user32.NewProc("SetTimer")
		pKillTimer         = user32.NewProc("KillTimer")
		pRegisterWinMsg    = user32.NewProc("RegisterWindowMessageW")
		pSetProcessDPIAw   = user32.NewProc("SetProcessDPIAware")
		pGetDC             = user32.NewProc("GetDC")
		pReleaseDC         = user32.NewProc("ReleaseDC")
		pBeginPaint        = user32.NewProc("BeginPaint")
		pEndPaint          = user32.NewProc("EndPaint")
		pInvalidateRect    = user32.NewProc("InvalidateRect")
		pShowWindow        = user32.NewProc("ShowWindow")
		pIsWindowVisible   = user32.NewProc("IsWindowVisible")
		pIsIconic          = user32.NewProc("IsIconic")
		pGetWindowTextLen  = user32.NewProc("GetWindowTextLengthW")
		pGetWindowText     = user32.NewProc("GetWindowTextW")
		pGetWindowThreadPI = user32.NewProc("GetWindowThreadProcessId")
		pEnumWindows       = user32.NewProc("EnumWindows")
		pGetClientRect     = user32.NewProc("GetClientRect")
		pAdjustWindowRect  = user32.NewProc("AdjustWindowRectEx")
		pSetCapture        = user32.NewProc("SetCapture")
		pReleaseCapture    = user32.NewProc("ReleaseCapture")
		pFillRect          = user32.NewProc("FillRect")
		pDrawText          = user32.NewProc("DrawTextW")
		pFindWindow        = user32.NewProc("FindWindowW")

		pShellNotifyIcon = shell32.NewProc("Shell_NotifyIconW")

		pGetModuleHandle           = kernel32.NewProc("GetModuleHandleW")
		pCreateMutex               = kernel32.NewProc("CreateMutexW")
		pOpenProcess               = kernel32.NewProc("OpenProcess")
		pCloseHandle               = kernel32.NewProc("CloseHandle")
		pQueryFullProcessImageName = kernel32.NewProc("QueryFullProcessImageNameW")

		pCoInitializeEx   = ole32.NewProc("CoInitializeEx")
		pCoUninitialize   = ole32.NewProc("CoUninitialize")
		pCoCreateInstance = ole32.NewProc("CoCreateInstance")

		pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
		pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
		pSelectObject           = gdi32.NewProc("SelectObject")
		pDeleteObject           = gdi32.NewProc("DeleteObject")
		pDeleteDC               = gdi32.NewProc("DeleteDC")
		pBitBlt                 = gdi32.NewProc("BitBlt")
		pCreateFont             = gdi32.NewProc("CreateFontW")
		pSetBkMode              = gdi32.NewProc("SetBkMode")
		pSetTextColor           = gdi32.NewProc("SetTextColor")
		pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
		pGetDeviceCaps          = gdi32.NewProc("GetDeviceCaps")

		pGdiplusStartup              = gdiplus.NewProc("GdiplusStartup")
		pGdipCreateFromHDC           = gdiplus.NewProc("GdipCreateFromHDC")
		pGdipDeleteGraphics          = gdiplus.NewProc("GdipDeleteGraphics")
		pGdipSetSmoothingMode        = gdiplus.NewProc("GdipSetSmoothingMode")
		pGdipCreateSolidFill         = gdiplus.NewProc("GdipCreateSolidFill")
		pGdipDeleteBrush             = gdiplus.NewProc("GdipDeleteBrush")
		pGdipFillRectangleI          = gdiplus.NewProc("GdipFillRectangleI")
		pGdipFillEllipseI            = gdiplus.NewProc("GdipFillEllipseI")
		pGdipFlush                   = gdiplus.NewProc("GdipFlush")
		pGdipCreateBitmapFromScan0   = gdiplus.NewProc("GdipCreateBitmapFromScan0")
		pGdipGetImageGraphicsContext = gdiplus.NewProc("GdipGetImageGraphicsContext")
		pGdipCreateHICONFromBitmap   = gdiplus.NewProc("GdipCreateHICONFromBitmap")
		pGdipDisposeImage            = gdiplus.NewProc("GdipDisposeImage")

		pDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
	)

	const (
		wmDestroy     = 0x0002
		wmPaint       = 0x000F
		wmClose       = 0x0010
		wmEraseBkgnd  = 0x0014
		wmSetCursor   = 0x0020
		wmCommand     = 0x0111
		wmTimer       = 0x0113
		wmMouseMove   = 0x0200
		wmLButtonDown = 0x0201
		wmLButtonUp   = 0x0202
		wmRButtonUp   = 0x0205
		wmTray        = 0x0401
		wmCaptured    = 0x8001
		wmAction      = 0x8002
		wmShowMain    = 0x8003

		nimAdd    = 0
		nimModify = 1
		nimDelete = 2

		nifMessage = 0x1
		nifIcon    = 0x2
		nifTip     = 0x4
		nifInfo    = 0x10

		mfString    = 0x0
		mfGrayed    = 0x1
		mfSeparator = 0x800

		timerCapture = 1
		timerRefresh = 2
		timerNotice  = 3

		logicalW = 360
		logicalH = 566
	)

	type point struct{ X, Y int32 }
	type rect struct{ L, T, R, B int32 }

	type msg struct {
		Hwnd    uintptr
		Message uint32
		WParam  uintptr
		LParam  uintptr
		Time    uint32
		Pt      point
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

	type paintStruct struct {
		Hdc      uintptr
		Erase    int32
		Rc       rect
		Restore  int32
		IncUpd   int32
		Reserved [32]byte
	}

	type notifyIconData struct {
		Size             uint32
		Hwnd             uintptr
		ID               uint32
		Flags            uint32
		CallbackMessage  uint32
		Icon             uintptr
		Tip              [128]uint16
		State            uint32
		StateMask        uint32
		Info             [256]uint16
		TimeoutOrVersion uint32
		InfoTitle        [64]uint16
		InfoFlags        uint32
		GuidItem         syscall.GUID
		BalloonIcon      uintptr
	}

	type kbdll struct {
		VkCode    uint32
		ScanCode  uint32
		Flags     uint32
		Time      uint32
		ExtraInfo uintptr
	}

	type gdiplusInput struct {
		Version        uint32
		DebugCallback  uintptr
		SuppressThread int32
		SuppressCodecs int32
	}

	func u16(s string) *uint16 {
		p, _ := syscall.UTF16PtrFromString(s)
		return p
	}

	func up[T any](p *T) uintptr { return uintptr(unsafe.Pointer(p)) }

	func copyU16(dst []uint16, s string) {
		for i := range dst {
			dst[i] = 0
		}
		u, err := syscall.UTF16FromString(s)
		if err != nil {
			return
		}
		if len(u) > len(dst) {
			u = u[:len(dst)]
			u[len(u)-1] = 0
		}
		copy(dst, u)
	}

	// ================================================================ configuracao

	type config struct {
		Target   string   `json:"target"`
		Step     int      `json:"step"`
		Enabled  bool     `json:"enabled"`
		DownVK   uint32   `json:"down_vk"`
		DownMods uint32   `json:"down_mods"`
		UpVK     uint32   `json:"up_vk"`
		UpMods   uint32   `json:"up_mods"`
		Extra    []string `json:"extra"`
		Hidden   []string `json:"hidden"`
	}

	// Padrao: o botao de volume do teclado (teclas "Volume -" e "Volume +").
	var cfg = config{Target: "", Step: 5, Enabled: true, DownVK: 0xAE, DownMods: 0, UpVK: 0xAF, UpMods: 0}

	func cfgPath() string {
		d, err := os.UserConfigDir()
		if err != nil {
			d = "."
		}
		return filepath.Join(d, "VolumePorApp", "config.json")
	}

	func loadConfig() bool {
		b, err := os.ReadFile(cfgPath())
		if err != nil {
			return false
		}
		_ = json.Unmarshal(b, &cfg)
		if cfg.Step < 1 || cfg.Step > 50 {
			cfg.Step = 5
		}
		return true
	}

	func saveConfig() {
		p := cfgPath()
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		b, _ := json.MarshalIndent(cfg, "", "  ")
		_ = os.WriteFile(p, b, 0o644)
	}

	// ================================================================ nomes de teclas

	func vkName(vk uint32) string {
		switch {
		case vk >= 0x70 && vk <= 0x87:
			return fmt.Sprintf("F%d", vk-0x6F)
		case vk >= 0x30 && vk <= 0x39, vk >= 0x41 && vk <= 0x5A:
			return string(rune(vk))
		}
		names := map[uint32]string{
			0x25: "Seta ←", 0x26: "Seta ↑", 0x27: "Seta →", 0x28: "Seta ↓",
			0xAE: "Volume −", 0xAF: "Volume +", 0xAD: "Mudo",
			0xB0: "Próxima faixa", 0xB1: "Faixa anterior", 0xB2: "Parar", 0xB3: "Play/Pause",
			0x21: "PageUp", 0x22: "PageDown", 0x24: "Home", 0x23: "End",
			0x2D: "Insert", 0x2E: "Delete", 0x20: "Espaço",
		}
		if n, ok := names[vk]; ok {
			return n
		}
		return fmt.Sprintf("Tecla 0x%X", vk)
	}

	func keyName(vk, mods uint32) string {
		var parts []string
		if mods&2 != 0 {
			parts = append(parts, "Ctrl")
		}
		if mods&1 != 0 {
			parts = append(parts, "Alt")
		}
		if mods&4 != 0 {
			parts = append(parts, "Shift")
		}
		if mods&8 != 0 {
			parts = append(parts, "Win")
		}
		parts = append(parts, vkName(vk))
		return strings.Join(parts, " + ")
	}

	// ================================================================ COM (Core Audio) sem dependencias

	var (
		gPtr   uintptr // saidas de ponteiros COM (memoria global = endereco estavel)
		gCount int32
		gPid   uint32
		gVol   uint32 // bits de um float32

		clsidMMDevEnum = syscall.GUID{Data1: 0xBCDE0395, Data2: 0xE52F, Data3: 0x467C,
			Data4: [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
		iidMMDevEnum = syscall.GUID{Data1: 0xA95664D2, Data2: 0x9614, Data3: 0x4F35,
			Data4: [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
		iidSessionMgr2 = syscall.GUID{Data1: 0x77AA99A0, Data2: 0x1BD6, Data3: 0x484F,
			Data4: [8]byte{0x8B, 0xC7, 0x2C, 0x65, 0x4C, 0x9A, 0x9B, 0x6F}}
		iidCtl2 = syscall.GUID{Data1: 0xBFB7FF88, Data2: 0x7239, Data3: 0x4FC9,
			Data4: [8]byte{0x8F, 0xA2, 0x07, 0xC9, 0x50, 0xBE, 0x9C, 0x6D}}
		iidSimpleVol = syscall.GUID{Data1: 0x87CE5498, Data2: 0x68D6, Data3: 0x44E5,
			Data4: [8]byte{0x92, 0x15, 0x6D, 0xA4, 0x7E, 0xF8, 0x83, 0xD8}}
	)

	// vcall chama o metodo de indice idx na vtable do objeto COM. Retorna o HRESULT.
	func vcall(obj uintptr, idx uintptr, args ...uintptr) int32 {
		vtbl := *(*uintptr)(unsafe.Pointer(obj))
		fn := *(*uintptr)(unsafe.Pointer(vtbl + idx*unsafe.Sizeof(uintptr(0))))
		a := make([]uintptr, 0, len(args)+1)
		a = append(a, obj)
		a = append(a, args...)
		r, _, _ := syscall.SyscallN(fn, a...)
		return int32(r)
	}

	func release(obj uintptr) {
		if obj != 0 {
			vcall(obj, 2)
		}
	}

	func procName(pid uint32) string {
		if pid == 0 {
			return ""
		}
		h, _, _ := pOpenProcess.Call(0x1000, 0, uintptr(pid)) // PROCESS_QUERY_LIMITED_INFORMATION
		if h == 0 {
			return ""
		}
		defer pCloseHandle.Call(h)
		buf := make([]uint16, 1040)
		size := uint32(len(buf))
		r, _, _ := pQueryFullProcessImageName.Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
		if r == 0 || size == 0 {
			return ""
		}
		return filepath.Base(syscall.UTF16ToString(buf[:size]))
	}

	// diagnostico: ajuda a entender por que um app nao aparece
	type diagInfo struct {
		devices  int
		sessions int
		named    int
		err      string
		names    []string
	}

	var diag diagInfo

	func hrFail(step string, hr int32) bool {
		if hr < 0 {
			if diag.err == "" {
				diag.err = fmt.Sprintf("%s: erro 0x%08X", step, uint32(hr))
			}
			return true
		}
		return false
	}

	// scanDevice percorre as sessoes de audio de UM dispositivo de saida.
	func scanDevice(dev uintptr, fn func(proc string, vol uintptr)) {
		if hrFail("Activate", vcall(dev, 3, up(&iidSessionMgr2), 0x17, 0, up(&gPtr))) {
			return
		}
		mgr := gPtr
		defer release(mgr)

		if hrFail("GetSessionEnumerator", vcall(mgr, 5, up(&gPtr))) {
			return
		}
		se := gPtr
		defer release(se)

		if hrFail("GetCount", vcall(se, 3, up(&gCount))) {
			return
		}
		n := int(gCount)
		for i := 0; i < n; i++ {
			if hrFail("GetSession", vcall(se, 4, uintptr(i), up(&gPtr))) {
				continue
			}
			ctl := gPtr
			func() {
				defer release(ctl)
				diag.sessions++
				if hrFail("QueryInterface(Control2)", vcall(ctl, 0, up(&iidCtl2), up(&gPtr))) {
					return
				}
				ctl2 := gPtr
				defer release(ctl2)
				gPid = 0
				if hrFail("GetProcessId", vcall(ctl2, 14, up(&gPid))) {
					return
				}
				pid := gPid
				name := procName(pid)
				if name == "" {
					diag.names = append(diag.names, fmt.Sprintf("pid %d (sem nome)", pid))
					return
				}
				diag.names = append(diag.names, name)
				if hrFail("QueryInterface(Volume)", vcall(ctl, 0, up(&iidSimpleVol), up(&gPtr))) {
					return
				}
				vol := gPtr
				defer release(vol)
				diag.named++
				fn(name, vol)
			}()
		}
	}

	// forEachSession percorre as sessoes de audio de TODOS os dispositivos de saida ativos.
	func forEachSession(fn func(proc string, vol uintptr)) bool {
		diag = diagInfo{}
		hr, _, _ := pCoCreateInstance.Call(up(&clsidMMDevEnum), 0, 0x17, up(&iidMMDevEnum), up(&gPtr))
		if hrFail("CoCreateInstance", int32(hr)) {
			return false
		}
		enum := gPtr
		defer release(enum)

		// EnumAudioEndpoints(eRender, DEVICE_STATE_ACTIVE)
		if hrFail("EnumAudioEndpoints", vcall(enum, 3, 0, 1, up(&gPtr))) {
			return false
		}
		coll := gPtr
		defer release(coll)

		if hrFail("Collection.GetCount", vcall(coll, 3, up(&gCount))) {
			return false
		}
		ndev := int(gCount)
		for d := 0; d < ndev; d++ {
			if hrFail("Collection.Item", vcall(coll, 4, uintptr(d), up(&gPtr))) {
				continue
			}
			dev := gPtr
			diag.devices++
			scanDevice(dev, fn)
			release(dev)
		}
		return true
	}

	func getVol(vol uintptr) float32 {
		gVol = 0
		if vcall(vol, 4, up(&gVol)) < 0 { // GetMasterVolume
			return 0
		}
		return math.Float32frombits(gVol)
	}

	func setVol(vol uintptr, v float32) {
		// SetMasterVolume(float, GUID*). O runtime do Go copia os 4 primeiros argumentos
		// tambem para os registradores XMM, entao o float chega corretamente.
		vcall(vol, 3, uintptr(math.Float32bits(v)), 0)
	}

	func norm(s string) string { return strings.TrimSuffix(strings.ToLower(s), ".exe") }

	func clamp01(v float32) float32 {
		if v < 0 {
			return 0
		}
		if v > 1 {
			return 1
		}
		return v
	}

	// setAppVolume define o volume (0..1) de todas as sessoes do app.
	func setAppVolume(exe string, v float32) {
		key := norm(exe)
		forEachSession(func(proc string, vol uintptr) {
			if norm(proc) == key {
				setVol(vol, clamp01(v))
			}
		})
	}

	// adjust sobe/desce o volume do app escolhido em passos.
	func adjust(dir int) {
		if cfg.Target == "" {
			return
		}
		key := norm(cfg.Target)
		forEachSession(func(proc string, vol uintptr) {
			if norm(proc) == key {
				setVol(vol, clamp01(getVol(vol)+float32(dir*cfg.Step)/100))
			}
		})
	}

	// ================================================================ lista de apps

	type appInfo struct {
		exe   string
		label string
		sub   string
		vol   float32
		live  bool
	}

	var (
		apps     []appInfo
		shown    []appInfo
		siteMemo = map[string]string{}
		siteTmp  map[string]string
	)

	var browsers = map[string]bool{"chrome": true, "msedge": true, "firefox": true, "brave": true, "opera": true, "vivaldi": true}

	var prettyNames = map[string]string{
		"spotify": "Spotify", "chrome": "Google Chrome", "msedge": "Microsoft Edge", "firefox": "Firefox",
		"brave": "Brave", "opera": "Opera", "vivaldi": "Vivaldi", "vlc": "VLC", "discord": "Discord",
		"teams": "Teams", "zoom": "Zoom", "wmplayer": "Windows Media Player",
	}

	func prettyName(key string) string {
		if n, ok := prettyNames[key]; ok {
			return n
		}
		if key == "" {
			return ""
		}
		return strings.ToUpper(key[:1]) + key[1:]
	}

	func detectSite(title string) string {
		t := strings.ToLower(title)
		switch {
		case strings.Contains(t, "youtube music"):
			return "YouTube Music"
		case strings.Contains(t, "youtube"):
			return "YouTube"
		case strings.Contains(t, "twitch"):
			return "Twitch"
		case strings.Contains(t, "netflix"):
			return "Netflix"
		}
		return ""
	}

	var enumCb = syscall.NewCallback(func(h, lp uintptr) uintptr {
		if v, _, _ := pIsWindowVisible.Call(h); v == 0 {
			return 1
		}
		n, _, _ := pGetWindowTextLen.Call(h)
		if n == 0 {
			return 1
		}
		buf := make([]uint16, n+1)
		pGetWindowText.Call(h, uintptr(unsafe.Pointer(&buf[0])), n+1)
		site := detectSite(syscall.UTF16ToString(buf))
		if site == "" {
			return 1
		}
		var pid uint32
		pGetWindowThreadPI.Call(h, uintptr(unsafe.Pointer(&pid)))
		k := norm(procName(pid))
		if browsers[k] {
			if _, ok := siteTmp[k]; !ok {
				siteTmp[k] = site
			}
		}
		return 1
	})

	func refreshApps() {
		type ent struct {
			exe string
			vol float32
		}
		found := map[string]ent{}
		forEachSession(func(proc string, vol uintptr) {
			k := norm(proc)
			if hiddenApp(k) {
				return
			}
			v := getVol(vol)
			e, ok := found[k]
			if !ok || v > e.vol {
				e = ent{proc, v}
			}
			found[k] = e
		})

		siteTmp = map[string]string{}
		pEnumWindows.Call(enumCb, 0)

		var list []appInfo
		for k, e := range found {
			a := appInfo{exe: e.exe, vol: e.vol, live: true, label: prettyName(k), sub: "Aplicativo"}
			if browsers[k] {
				a.sub = "Navegador"
				if s, ok := siteTmp[k]; ok {
					siteMemo[k] = s
				}
				if s, ok := siteMemo[k]; ok {
					a.label = s
					a.sub = prettyName(k)
				}
			}
			list = append(list, a)
		}
		for k := range siteMemo {
			if _, ok := found[k]; !ok {
				delete(siteMemo, k)
			}
		}
		sort.Slice(list, func(i, j int) bool { return strings.ToLower(list[i].label) < strings.ToLower(list[j].label) })

		have := map[string]bool{}
		for k := range found {
			have[k] = true
		}
		extras := append([]string{}, cfg.Extra...)
		if cfg.Target != "" {
			extras = append(extras, cfg.Target)
		}
		for _, ex := range extras {
			k := norm(ex)
			if k == "" || have[k] || hiddenApp(k) {
				continue
			}
			have[k] = true
			list = append(list, appInfo{exe: ex, label: prettyName(k), sub: "sem áudio agora"})
		}
		apps = list
		writeDebugLog()
	}

	func writeDebugLog() {
		p := filepath.Join(filepath.Dir(cfgPath()), "debug.log")
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		txt := fmt.Sprintf("dispositivos=%d sessoes=%d com_nome=%d erro=%q\nsessoes: %s\n",
			diag.devices, diag.sessions, diag.named, diag.err, strings.Join(diag.names, ", "))
		_ = os.WriteFile(p, []byte(txt), 0o644)
	}

	func visibleApps() []appInfo {
		if len(apps) <= 4 {
			return apps
		}
		out := append([]appInfo{}, apps[:4]...)
		for i, a := range apps {
			if i >= 4 && norm(a.exe) == norm(cfg.Target) {
				out[3] = a
			}
		}
		return out
	}

	func inExtra(exe string) bool {
		for _, e := range cfg.Extra {
			if norm(e) == norm(exe) {
				return true
			}
		}
		return false
	}

	// removable: apps adicionados manualmente ou que estao sem audio podem ser tirados da lista.
	func removable(a appInfo) bool { return true }

	// sons do proprio Windows que nao interessam na lista
	var systemIgnore = map[string]bool{"shellexperiencehost": true, "searchhost": true, "startmenuexperiencehost": true}

	func hiddenApp(k string) bool {
		if systemIgnore[k] {
			return true
		}
		for _, h := range cfg.Hidden {
			if norm(h) == k {
				return true
			}
		}
		return false
	}

	func removeApp(exe string) {
		var keep []string
		for _, e := range cfg.Extra {
			if norm(e) != norm(exe) {
				keep = append(keep, e)
			}
		}
		cfg.Extra = keep
		if !hiddenApp(norm(exe)) {
			cfg.Hidden = append(cfg.Hidden, exe)
		}
		if norm(cfg.Target) == norm(exe) {
			cfg.Target = ""
		}
		saveConfig()
		refreshApps()
		invalidate()
	}

	func selectedApp() (appInfo, bool) {
		for _, a := range apps {
			if cfg.Target != "" && norm(a.exe) == norm(cfg.Target) {
				return a, true
			}
		}
		return appInfo{}, false
	}

	// ================================================================ estado da interface

	var (
		hwnd          uintptr
		hInst         uintptr
		hIcon         uintptr
		hArrow        uintptr
		hHand         uintptr
		scale         = 1.0
		fonts         [5]uintptr
		nid           notifyIconData
		taskbarMsg    uint32
		quitting      bool
		shownTrayHint bool
		hoverID       int
		dragging      bool
		noticeText    string
		autostart     bool
	)

	const (
		fTitle = iota
		fBody
		fBodyB
		fSmall
		fBig
	)

	const (
		cBg        = 0x121316
		cCard      = 0x1C1E22
		cCardHover = 0x25282D
		cCardSel   = 0x1E2431
		cAccent    = 0x5B8CFF
		cTint      = 0x2A3350
		cText      = 0xF2F3F5
		cText2     = 0x8B9099
		cTrack     = 0x30333A
		cWarn      = 0xE8B04B
		cWhite     = 0xFFFFFF
	)

	const (
		txtL = 0x4 | 0x20 | 0x8000 | 0x800 // esquerda, centro vertical, 1 linha, reticencias
		txtR = txtL | 0x2
		txtC = txtL | 0x1
	)

	type shape struct {
		x, y, w, h, r int
		c             uint32
		ellipse       bool
	}

	type textItem struct {
		s          string
		x, y, w, h int
		font       int
		c          uint32
		flags      uintptr
	}

	type hit struct{ x, y, w, h, id int }

	type uiData struct {
		shapes []shape
		texts  []textItem
		hits   []hit
	}

	var cur uiData

	const (
		idToggle = 1
		idSlider = 2
		idKeyDn  = 3
		idKeyUp  = 4
		idStep   = 5
		idAuto   = 6
		idAdd    = 7
		idApp0   = 1000
		idDel0   = 2000
	)

	func buildUI() uiData {
		var u uiData
		S := func(v int) int { return int(float64(v)*scale + 0.5) }
		rr := func(x, y, w, h, r int, c uint32) {
			u.shapes = append(u.shapes, shape{S(x), S(y), S(w), S(h), S(r), c, false})
		}
		el := func(x, y, w, h int, c uint32) {
			u.shapes = append(u.shapes, shape{S(x), S(y), S(w), S(h), 0, c, true})
		}
		tx := func(s string, x, y, w, h, font int, c uint32, fl uintptr) {
			u.texts = append(u.texts, textItem{s, S(x), S(y), S(w), S(h), font, c, fl})
		}
		hi := func(x, y, w, h, id int) {
			u.hits = append(u.hits, hit{S(x), S(y), S(w), S(h), id})
		}

		// ---- cabecalho
		tx("KnobVol ;)", 20, 16, 250, 30, fTitle, cText, txtL)
		sub := "O botão controla só o app escolhido"
		if !cfg.Enabled {
			sub = "Pausado: o botão controla o volume do PC"
		}
		tx(sub, 20, 46, 262, 18, fSmall, cText2, txtL)
		if cfg.Enabled {
			rr(296, 22, 44, 24, 12, cAccent)
			el(320, 26, 16, 16, cWhite)
		} else {
			rr(296, 22, 44, 24, 12, cTrack)
			el(300, 26, 16, 16, cText2)
		}
		hi(288, 14, 60, 40, idToggle)

		// ---- lista de apps
		tx("ESCOLHA O QUE CONTROLAR", 20, 84, 190, 16, fSmall, cText2, txtL)
		addC := uint32(cAccent)
		if hoverID == idAdd {
			addC = cText
		}
		tx("+ Adicionar app…", 210, 84, 130, 16, fSmall, addC, txtR)
		hi(206, 80, 134, 24, idAdd)
		shown = visibleApps()
		if len(shown) == 0 {
			u.texts = append(u.texts, textItem{"Toque algo no Spotify ou no navegador e ele aparece aqui. Ou use “+ Adicionar app…” para escolher o programa.",
				S(30), S(124), S(300), S(40), fSmall, cText2, 0x1 | 0x10 | 0x800})
			d := fmt.Sprintf("Diagnóstico: %d dispositivo(s), %d sessão(ões) de áudio", diag.devices, diag.sessions)
			if diag.err != "" {
				d += "\n" + diag.err
			}
			u.texts = append(u.texts, textItem{d, S(30), S(176), S(300), S(60), fSmall, cWarn, 0x1 | 0x10 | 0x800})
		}
		for i, a := range shown {
			y := 106 + i*62
			sel := cfg.Target != "" && norm(a.exe) == norm(cfg.Target)
			id := idApp0 + i
			if sel {
				rr(20, y, 320, 56, 12, cAccent)
				rr(22, y+2, 316, 52, 10, cCardSel)
			} else if hoverID == id {
				rr(20, y, 320, 56, 12, cCardHover)
			} else {
				rr(20, y, 320, 56, 12, cCard)
			}
			el(32, y+10, 36, 36, cTint)
			letter := "?"
			if r := []rune(a.label); len(r) > 0 {
				letter = strings.ToUpper(string(r[0]))
			}
			tx(letter, 32, y+10, 36, 36, fBodyB, cAccent, txtC)
			nameC := uint32(cText)
			if !a.live {
				nameC = cText2
			}
			tx(a.label, 80, y+9, 190, 20, fBodyB, nameC, txtL)
			tx(a.sub, 80, y+29, 190, 16, fSmall, cText2, txtL)
			if a.live {
				tx(fmt.Sprintf("%d%%", int(math.Round(float64(a.vol)*100))), 256, y, 50, 56, fBody, cText2, txtR)
			}
			hi(20, y, 320, 56, id)
			if removable(a) {
				did := idDel0 + i
				if hoverID == did {
					el(312, y+18, 20, 20, cTrack)
				}
				tx("×", 312, y+18, 20, 20, fBody, cText2, txtC)
				hi(308, y+12, 28, 32, did)
			}
		}

		// ---- volume do app escolhido
		sel, ok := selectedApp()
		rr(20, 360, 320, 84, 14, cCard)
		title, pct := "Escolha um app acima", "—"
		var vol float32
		if cfg.Target != "" {
			title = "Volume de " + sel.label
			if ok && sel.live {
				vol = sel.vol
				pct = fmt.Sprintf("%d%%", int(math.Round(float64(vol)*100)))
			} else {
				pct = "—"
			}
		}
		tx(title, 36, 372, 190, 20, fSmall, cText2, txtL)
		tx(pct, 226, 366, 98, 32, fBig, cText, txtR)
		rr(36, 414, 288, 8, 4, cTrack)
		live := ok && sel.live
		if live {
			fw := int(math.Round(288 * float64(vol)))
			if fw > 0 {
				rr(36, 414, fw, 8, 4, cAccent)
			}
			el(36+fw-8, 410, 16, 16, cWhite)
			hi(28, 402, 304, 32, idSlider)
		}

		// ---- botoes do teclado
		chip := func(x int, id int, label string, vk, mods uint32, which int) {
			active := capturing == which
			if active {
				rr(x, 456, 155, 52, 12, cAccent)
				rr(x+2, 458, 151, 48, 10, cCardSel)
			} else if hoverID == id {
				rr(x, 456, 155, 52, 12, cCardHover)
			} else {
				rr(x, 456, 155, 52, 12, cCard)
			}
			tx(label, x+14, 464, 130, 14, fSmall, cText2, txtL)
			if active {
				tx("Pressione o botão…", x+14, 481, 135, 20, fBody, cAccent, txtL)
			} else {
				tx(keyName(vk, mods), x+14, 481, 135, 20, fBody, cText, txtL)
			}
			hi(x, 456, 155, 52, id)
		}
		chip(20, idKeyDn, "DIMINUIR", cfg.DownVK, cfg.DownMods, 1)
		chip(185, idKeyUp, "AUMENTAR", cfg.UpVK, cfg.UpMods, 2)

		notice := noticeText
		if capturing != 0 {
			notice = "Gire ou aperte o botão agora (Esc cancela)"
		}
		if notice != "" {
			tx(notice, 20, 510, 320, 16, fSmall, cWarn, txtL)
		}

		// ---- rodape
		stepC := uint32(cText2)
		if hoverID == idStep {
			stepC = cAccent
		}
		tx(fmt.Sprintf("Passo: %d%%", cfg.Step), 20, 532, 120, 22, fSmall, stepC, txtL)
		hi(20, 530, 110, 26, idStep)
		autoC := uint32(cText2)
		if hoverID == idAuto {
			autoC = cAccent
		}
		if autostart {
			el(190, 537, 12, 12, cAccent)
		} else {
			el(190, 537, 12, 12, cTrack)
		}
		tx("Iniciar com o Windows", 210, 532, 130, 22, fSmall, autoC, txtL)
		hi(184, 530, 156, 26, idAuto)
		return u
	}

	// ================================================================ desenho (GDI+ para formas, GDI para texto)

	func colorref(c uint32) uintptr {
		return uintptr((c&0xFF)<<16 | c&0xFF00 | (c>>16)&0xFF)
	}

	func fillRectG(g uintptr, br uintptr, x, y, w, h int) {
		if w <= 0 || h <= 0 {
			return
		}
		pGdipFillRectangleI.Call(g, br, uintptr(x), uintptr(y), uintptr(w), uintptr(h))
	}

	func fillEllG(g uintptr, br uintptr, x, y, w, h int) {
		if w <= 0 || h <= 0 {
			return
		}
		pGdipFillEllipseI.Call(g, br, uintptr(x), uintptr(y), uintptr(w), uintptr(h))
	}

	func drawShape(g uintptr, s shape) {
		var br uintptr
		pGdipCreateSolidFill.Call(uintptr(0xFF000000|s.c), up(&br))
		if s.ellipse {
			fillEllG(g, br, s.x, s.y, s.w, s.h)
		} else {
			r := s.r
			if r*2 > s.h {
				r = s.h / 2
			}
			if r*2 > s.w {
				r = s.w / 2
			}
			if r <= 0 {
				fillRectG(g, br, s.x, s.y, s.w, s.h)
			} else {
				fillRectG(g, br, s.x+r, s.y, s.w-2*r, s.h)
				fillRectG(g, br, s.x, s.y+r, s.w, s.h-2*r)
				fillEllG(g, br, s.x, s.y, 2*r, 2*r)
				fillEllG(g, br, s.x+s.w-2*r, s.y, 2*r, 2*r)
				fillEllG(g, br, s.x, s.y+s.h-2*r, 2*r, 2*r)
				fillEllG(g, br, s.x+s.w-2*r, s.y+s.h-2*r, 2*r, 2*r)
			}
		}
		pGdipDeleteBrush.Call(br)
	}

	func render(mdc uintptr, w, h int) {
		// fundo
		bg, _, _ := pCreateSolidBrush.Call(colorref(cBg))
		rc := rect{0, 0, int32(w), int32(h)}
		pFillRect.Call(mdc, up(&rc), bg)
		pDeleteObject.Call(bg)

		cur = buildUI()

		var g uintptr
		pGdipCreateFromHDC.Call(mdc, up(&g))
		pGdipSetSmoothingMode.Call(g, 4) // AntiAlias
		for _, s := range cur.shapes {
			drawShape(g, s)
		}
		pGdipFlush.Call(g, 1)
		pGdipDeleteGraphics.Call(g)

		pSetBkMode.Call(mdc, 1) // TRANSPARENT
		for _, t := range cur.texts {
			old, _, _ := pSelectObject.Call(mdc, fonts[t.font])
			pSetTextColor.Call(mdc, colorref(t.c))
			r := rect{int32(t.x), int32(t.y), int32(t.x + t.w), int32(t.y + t.h)}
			pDrawText.Call(mdc, uintptr(unsafe.Pointer(u16(t.s))), ^uintptr(0), up(&r), t.flags)
			pSelectObject.Call(mdc, old)
		}
	}

	func onPaint() {
		var ps paintStruct
		hdc, _, _ := pBeginPaint.Call(hwnd, up(&ps))
		var rc rect
		pGetClientRect.Call(hwnd, up(&rc))
		w, h := int(rc.R), int(rc.B)
		mdc, _, _ := pCreateCompatibleDC.Call(hdc)
		bmp, _, _ := pCreateCompatibleBitmap.Call(hdc, uintptr(w), uintptr(h))
		old, _, _ := pSelectObject.Call(mdc, bmp)
		render(mdc, w, h)
		pBitBlt.Call(hdc, 0, 0, uintptr(w), uintptr(h), mdc, 0, 0, 0x00CC0020) // SRCCOPY
		pSelectObject.Call(mdc, old)
		pDeleteObject.Call(bmp)
		pDeleteDC.Call(mdc)
		pEndPaint.Call(hwnd, up(&ps))
	}

	func invalidate() { pInvalidateRect.Call(hwnd, 0, 0) }

	func createFonts() {
		mk := func(px, weight int) uintptr {
			h := -int32(math.Round(float64(px) * scale))
			f, _, _ := pCreateFont.Call(uintptr(h), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0,
				uintptr(unsafe.Pointer(u16("Segoe UI"))))
			return f
		}
		fonts[fTitle] = mk(22, 600)
		fonts[fBody] = mk(15, 400)
		fonts[fBodyB] = mk(15, 600)
		fonts[fSmall] = mk(12, 400)
		fonts[fBig] = mk(26, 600)
	}

	// icone do app desenhado em codigo (sem arquivo .ico)
	var iconPix [32 * 32]uint32

	func makeIcon() uintptr {
		var bmp uintptr
		st, _, _ := pGdipCreateBitmapFromScan0.Call(32, 32, 128, 0x26200A, up(&iconPix[0]), up(&bmp))
		if st != 0 || bmp == 0 {
			return 0
		}
		var g uintptr
		pGdipGetImageGraphicsContext.Call(bmp, up(&g))
		pGdipSetSmoothingMode.Call(g, 4)
		drawShape(g, shape{0, 0, 32, 32, 8, cAccent, false})
		drawShape(g, shape{8, 15, 4, 9, 2, cWhite, false})
		drawShape(g, shape{14, 8, 4, 16, 2, cWhite, false})
		drawShape(g, shape{20, 12, 4, 12, 2, cWhite, false})
		pGdipFlush.Call(g, 1)
		pGdipDeleteGraphics.Call(g)
		var hicon uintptr
		pGdipCreateHICONFromBitmap.Call(bmp, up(&hicon))
		pGdipDisposeImage.Call(bmp)
		return hicon
	}

	// ================================================================ bandeja

	func addTray() {
		nid = notifyIconData{}
		nid.Size = uint32(unsafe.Sizeof(nid))
		nid.Hwnd = hwnd
		nid.ID = 1
		nid.Flags = nifMessage | nifIcon | nifTip
		nid.CallbackMessage = wmTray
		nid.Icon = hIcon
		copyU16(nid.Tip[:], "KnobVol")
		pShellNotifyIcon.Call(nimAdd, up(&nid))
	}

	func removeTray() { pShellNotifyIcon.Call(nimDelete, up(&nid)) }

	func balloon(title, text string) {
		n := nid
		n.Flags = nifInfo
		copyU16(n.Info[:], text)
		copyU16(n.InfoTitle[:], title)
		n.InfoFlags = 1
		pShellNotifyIcon.Call(nimModify, up(&n))
	}

	func openWindow() {
		refreshApps()
		pShowWindow.Call(hwnd, 9) // SW_RESTORE
		pSetForegroundWin.Call(hwnd)
		invalidate()
	}

	func trayMenu() {
		menu, _, _ := pCreatePopupMenu.Call()
		defer pDestroyMenu.Call(menu)
		pAppendMenu.Call(menu, mfString, 1, uintptr(unsafe.Pointer(u16("Abrir"))))
		pAppendMenu.Call(menu, mfSeparator, 0, 0)
		pAppendMenu.Call(menu, mfString, 2, uintptr(unsafe.Pointer(u16("Sair"))))
		var pt point
		pGetCursorPos.Call(up(&pt))
		pSetForegroundWin.Call(hwnd)
		cmd, _, _ := pTrackPopupMenu.Call(menu, 0x100|0x2|0x20, uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0)
		pPostMessage.Call(hwnd, 0, 0, 0)
		switch cmd {
		case 1:
			openWindow()
		case 2:
			quitting = true
			pDestroyWindow.Call(hwnd)
		}
	}

	// ================================================================ captura / interceptacao do botao

	var (
		hook          uintptr
		hookCallback  = syscall.NewCallback(hookProc)
		capturing     int // 0 = nao, 1 = diminuir, 2 = aumentar
		capturePosted bool
		swallowed     = map[uint32]bool{}
	)

	func isModifier(vk uint32) bool {
		switch vk {
		case 0x10, 0x11, 0x12, 0xA0, 0xA1, 0xA2, 0xA3, 0xA4, 0xA5, 0x5B, 0x5C:
			return true
		}
		return false
	}

	func currentMods() uint32 {
		down := func(vk uintptr) bool {
			r, _, _ := pGetAsyncKeyState.Call(vk)
			return r&0x8000 != 0
		}
		var m uint32
		if down(0x12) {
			m |= 1
		}
		if down(0x11) {
			m |= 2
		}
		if down(0x10) {
			m |= 4
		}
		if down(0x5B) || down(0x5C) {
			m |= 8
		}
		return m
	}

	// hookProc roda a cada tecla. Quando o botao configurado e acionado, a tecla e
	// "engolida": o Windows nunca recebe, entao o volume geral do PC nao muda.
	func hookProc(code, wp, lp uintptr) uintptr {
		if int32(code) == 0 {
			k := (*kbdll)(unsafe.Pointer(lp))
			vk := k.VkCode
			isDown := wp == 0x100 || wp == 0x104
			isUp := wp == 0x101 || wp == 0x105
			if capturing != 0 {
				if isDown && !isModifier(vk) {
					if !capturePosted {
						capturePosted = true
						mods := currentMods()
						if vk == 0x1B && mods == 0 { // Esc cancela
							vk = 0
						}
						pPostMessage.Call(hwnd, wmCaptured, uintptr(vk), uintptr(mods))
					}
					return 1
				}
			} else if cfg.Enabled && cfg.Target != "" {
				if isDown {
					mods := currentMods()
					act := 0
					if vk == cfg.DownVK && mods == cfg.DownMods {
						act = 1
					} else if vk == cfg.UpVK && mods == cfg.UpMods {
						act = 2
					}
					if act != 0 {
						swallowed[vk] = true
						pPostMessage.Call(hwnd, wmAction, uintptr(act), 0)
						return 1
					}
				} else if isUp && swallowed[vk] {
					delete(swallowed, vk)
					return 1
				}
			}
		}
		r, _, _ := pCallNextHook.Call(hook, code, wp, lp)
		return r
	}

	func notice(s string) {
		noticeText = s
		pSetTimer.Call(hwnd, timerNotice, 4000, 0)
		invalidate()
	}

	func startCapture(which int) {
		if capturing != 0 {
			return
		}
		capturing = which
		capturePosted = false
		noticeText = ""
		pSetTimer.Call(hwnd, timerCapture, 10000, 0)
		invalidate()
	}

	func stopCapture() {
		pKillTimer.Call(hwnd, timerCapture)
		capturing = 0
		capturePosted = false
	}

	func finishCapture(vk, mods uint32) {
		which := capturing
		stopCapture()
		if vk == 0 || which == 0 {
			invalidate()
			return
		}
		if which == 1 {
			if vk == cfg.UpVK && mods == cfg.UpMods {
				notice("Esse botão já está em AUMENTAR.")
				return
			}
			cfg.DownVK, cfg.DownMods = vk, mods
		} else {
			if vk == cfg.DownVK && mods == cfg.DownMods {
				notice("Esse botão já está em DIMINUIR.")
				return
			}
			cfg.UpVK, cfg.UpMods = vk, mods
		}
		saveConfig()
		invalidate()
	}

	// ================================================================ iniciar com o Windows

	const runKey = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`

	func regCmd(args ...string) *exec.Cmd {
		c := exec.Command("reg", args...)
		c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		return c
	}

	func autostartOn() bool { return regCmd("query", runKey, "/v", "VolumePorApp").Run() == nil }

	func setAutostart(on bool) {
		if on {
			exe, err := os.Executable()
			if err != nil {
				return
			}
			_ = regCmd("add", runKey, "/v", "VolumePorApp", "/t", "REG_SZ", "/d", `"`+exe+`" -tray`, "/f").Run()
		} else {
			_ = regCmd("delete", runKey, "/v", "VolumePorApp", "/f").Run()
		}
		autostart = autostartOn()
	}

	// ================================================================ mouse

	func hitAt(x, y int) int {
		for i := len(cur.hits) - 1; i >= 0; i-- {
			h := cur.hits[i]
			if x >= h.x && x < h.x+h.w && y >= h.y && y < h.y+h.h {
				return h.id
			}
		}
		return 0
	}

	func sliderTo(x int) {
		if cfg.Target == "" {
			return
		}
		left := float64(36) * scale
		width := float64(288) * scale
		v := clamp01(float32((float64(x) - left) / width))
		setAppVolume(cfg.Target, v)
		refreshApps()
		invalidate()
	}

	func onMouseMove(x, y int) {
		if dragging {
			sliderTo(x)
			return
		}
		id := hitAt(x, y)
		if id != hoverID {
			hoverID = id
			invalidate()
		}
	}

	func onMouseDown(x, y int) {
		id := hitAt(x, y)
		switch {
		case id >= idDel0:
			if i := id - idDel0; i < len(shown) {
				removeApp(shown[i].exe)
			}
		case id >= idApp0:
			i := id - idApp0
			if i < len(shown) {
				cfg.Target = shown[i].exe
				saveConfig()
				refreshApps()
				invalidate()
			}
		case id == idToggle:
			cfg.Enabled = !cfg.Enabled
			saveConfig()
			invalidate()
		case id == idSlider:
			dragging = true
			pSetCapture.Call(hwnd)
			sliderTo(x)
		case id == idAdd:
			pickExe()
		case id == idKeyDn:
			startCapture(1)
		case id == idKeyUp:
			startCapture(2)
		case id == idStep:
			switch cfg.Step {
			case 2:
				cfg.Step = 5
			case 5:
				cfg.Step = 10
			default:
				cfg.Step = 2
			}
			saveConfig()
			invalidate()
		case id == idAuto:
			setAutostart(!autostart)
			invalidate()
		}
	}

	// ================================================================ janela

	func wndProc(h, m, wp, lp uintptr) uintptr {
		switch uint32(m) {
		case wmPaint:
			onPaint()
			return 0
		case wmEraseBkgnd:
			return 1
		case wmMouseMove:
			onMouseMove(int(int16(lp&0xFFFF)), int(int16((lp>>16)&0xFFFF)))
			return 0
		case wmLButtonDown:
			onMouseDown(int(int16(lp&0xFFFF)), int(int16((lp>>16)&0xFFFF)))
			return 0
		case wmLButtonUp:
			if dragging {
				dragging = false
				pReleaseCapture.Call()
			}
			return 0
		case wmSetCursor:
			if lp&0xFFFF == 1 { // HTCLIENT
				if hoverID != 0 || dragging {
					pSetCursor.Call(hHand)
				} else {
					pSetCursor.Call(hArrow)
				}
				return 1
			}
		case wmClose:
			if !quitting {
				pShowWindow.Call(hwnd, 0) // esconde: continua rodando na bandeja
				if !shownTrayHint {
					shownTrayHint = true
					balloon("KnobVol", "Continua rodando aqui na bandeja. Clique no ícone para abrir.")
				}
				return 0
			}
		case wmAction:
			if wp == 1 {
				adjust(-1)
			} else {
				adjust(+1)
			}
			if v, _, _ := pIsWindowVisible.Call(hwnd); v != 0 {
				refreshApps()
				invalidate()
			}
			return 0
		case wmCaptured:
			finishCapture(uint32(wp), uint32(lp))
			return 0
		case wmShowMain:
			openWindow()
			return 0
		case wmTimer:
			switch wp {
			case timerCapture:
				if capturing != 0 {
					stopCapture()
					invalidate()
				}
			case timerNotice:
				pKillTimer.Call(hwnd, timerNotice)
				noticeText = ""
				invalidate()
			case timerRefresh:
				v, _, _ := pIsWindowVisible.Call(hwnd)
				ic, _, _ := pIsIconic.Call(hwnd)
				if v != 0 && ic == 0 && !dragging {
					refreshApps()
					invalidate()
				}
			}
			return 0
		case wmTray:
			switch lp {
			case wmLButtonUp:
				openWindow()
			case wmRButtonUp:
				trayMenu()
			}
			return 0
		case wmDestroy:
			stopCapture()
			if hook != 0 {
				pUnhookWindowsHook.Call(hook)
				hook = 0
			}
			removeTray()
			pPostQuitMessage.Call(0)
			return 0
		}
		if taskbarMsg != 0 && uint32(m) == taskbarMsg {
			addTray() // o Explorer reiniciou: recria o icone
			return 0
		}
		r, _, _ := pDefWindowProc.Call(h, m, wp, lp)
		return r
	}

	func main() {
		className := u16("VolumePorAppWnd")

		// instancia unica: se ja esta rodando, so traz a janela existente para a frente
		_, _, e := pCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(u16("Local\\VolumePorApp_SingleInstance"))))
		if e == syscall.Errno(183) { // ERROR_ALREADY_EXISTS
			if other, _, _ := pFindWindow.Call(uintptr(unsafe.Pointer(className)), 0); other != 0 {
				pPostMessage.Call(other, wmShowMain, 0, 0)
			}
			return
		}

		startHidden := false
		for _, a := range os.Args[1:] {
			if a == "-tray" {
				startHidden = true
			}
		}

		pSetProcessDPIAw.Call()
		dc, _, _ := pGetDC.Call(0)
		dpi, _, _ := pGetDeviceCaps.Call(dc, 88) // LOGPIXELSX
		pReleaseDC.Call(0, dc)
		if dpi >= 96 {
			scale = float64(dpi) / 96
		}

		existed := loadConfig()
		_ = existed

		pCoInitializeEx.Call(0, 2) // COINIT_APARTMENTTHREADED
		defer pCoUninitialize.Call()

		var token uintptr
		gin := gdiplusInput{Version: 1}
		pGdiplusStartup.Call(up(&token), up(&gin), 0)

		hInst, _, _ = pGetModuleHandle.Call(0)
		hIcon = makeIcon()
		if hIcon == 0 {
			hIcon, _, _ = pLoadIcon.Call(0, 32512)
		}
		hArrow, _, _ = pLoadCursor.Call(0, 32512)
		hHand, _, _ = pLoadCursor.Call(0, 32649)
		createFonts()

		wc := wndClassEx{
			WndProc:   syscall.NewCallback(wndProc),
			Instance:  hInst,
			Icon:      hIcon,
			IconSm:    hIcon,
			Cursor:    hArrow,
			ClassName: className,
		}
		wc.Size = uint32(unsafe.Sizeof(wc))
		pRegisterClassEx.Call(up(&wc))

		const style = 0x00CA0000 // WS_OVERLAPPED | WS_CAPTION | WS_SYSMENU | WS_MINIMIZEBOX
		outer := rect{0, 0, int32(math.Round(logicalW * scale)), int32(math.Round(logicalH * scale))}
		pAdjustWindowRect.Call(up(&outer), style, 0, 0)

		hwnd, _, _ = pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(className)),
			uintptr(unsafe.Pointer(u16("KnobVol"))), style,
			0x80000000, 0x80000000, uintptr(outer.R-outer.L), uintptr(outer.B-outer.T), 0, 0, hInst, 0)
		if hwnd == 0 {
			return
		}

		// barra de titulo escura e na cor do fundo (Windows 10 recente / 11; ignorado se nao suportado)
		dark := int32(1)
		pDwmSetWindowAttribute.Call(hwnd, 20, up(&dark), 4)
		capColor := uint32(colorref(cBg))
		pDwmSetWindowAttribute.Call(hwnd, 35, up(&capColor), 4)
		txtColor := uint32(colorref(cText))
		pDwmSetWindowAttribute.Call(hwnd, 36, up(&txtColor), 4)

		r, _, _ := pRegisterWinMsg.Call(uintptr(unsafe.Pointer(u16("TaskbarCreated"))))
		taskbarMsg = uint32(r)

		addTray()
		autostart = autostartOn()

		hook, _, _ = pSetWindowsHookEx.Call(13, hookCallback, hInst, 0) // WH_KEYBOARD_LL
		if hook == 0 {
			notice("Não consegui monitorar o botão do teclado.")
		}

		pSetTimer.Call(hwnd, timerRefresh, 1000, 0)
		refreshApps()
		if !startHidden {
			openWindow()
		}

		var m msg
		for {
			r, _, _ := pGetMessage.Call(up(&m), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
			pTranslateMessage.Call(up(&m))
			pDispatchMessage.Call(up(&m))
		}
	}

	// ================================================================ escolher um programa (.exe)

	type openFileName struct {
		StructSize    uint32
		Owner         uintptr
		Instance      uintptr
		Filter        *uint16
		CustomFilter  *uint16
		MaxCustFilter uint32
		FilterIndex   uint32
		File          *uint16
		MaxFile       uint32
		FileTitle     *uint16
		MaxFileTitle  uint32
		InitialDir    *uint16
		Title         *uint16
		Flags         uint32
		FileOffset    uint16
		FileExtension uint16
		DefExt        *uint16
		CustData      uintptr
		FnHook        uintptr
		TemplateName  *uint16
		PvReserved    uintptr
		DwReserved    uint32
		FlagsEx       uint32
	}

	func pickExe() {
		buf := make([]uint16, 520)
		filter := utf16.Encode([]rune("Programas (*.exe)\x00*.exe\x00\x00"))
		ofn := openFileName{
			Owner:   hwnd,
			Filter:  &filter[0],
			File:    &buf[0],
			MaxFile: uint32(len(buf)),
			Title:   u16("Escolha o programa que você quer controlar"),
			Flags:   0x1000 | 0x800 | 0x8, // arquivo deve existir, caminho deve existir, nao mudar a pasta atual
		}
		ofn.StructSize = uint32(unsafe.Sizeof(ofn))
		r, _, _ := pGetOpenFileName.Call(up(&ofn))
		if r == 0 {
			return
		}
		exe := filepath.Base(syscall.UTF16ToString(buf))
		if exe == "" || exe == "." {
			return
		}
		var hid []string
		for _, h := range cfg.Hidden {
			if norm(h) != norm(exe) {
				hid = append(hid, h)
			}
		}
		cfg.Hidden = hid
		found := false
		for _, e := range cfg.Extra {
			if norm(e) == norm(exe) {
				found = true
			}
		}
		if !found {
			cfg.Extra = append(cfg.Extra, exe)
		}
		cfg.Target = exe
		saveConfig()
		refreshApps()
		invalidate()
	}
