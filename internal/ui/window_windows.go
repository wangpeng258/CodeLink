// Package ui owns a single native window. All widget, history and clipboard
// state lives on its message thread. Workers only post immutable deliveries.
package ui

import (
	"context"
	"errors"
	"os"
	"runtime"
	"slices"
	"sync"
	"time"
	"unsafe"

	"github.com/wangpeng258/CodeLink/internal/app"
	"github.com/wangpeng258/CodeLink/internal/config"
	"github.com/wangpeng258/CodeLink/internal/history"
	"github.com/wangpeng258/CodeLink/internal/i18n"
	"github.com/wangpeng258/CodeLink/internal/notify"
	"github.com/wangpeng258/CodeLink/internal/startup"
	"github.com/wangpeng258/CodeLink/internal/storage"
	"golang.org/x/sys/windows"
)

const className = "CodeLink.WP258.NativeWindow"

type window struct {
	hwnd, instance, icon                          uintptr
	brandIcon, smallIcon                          uintptr
	taskbar                                       uint32
	dpi, width, height                            int
	page                                          int
	layoutBusy, tray, toasts, dark, paused, dirty bool
	dir, lang, theme, feedback                    string
	updates                                       updateState
	feedbackColor                                 uintptr
	t                                             i18n.Text
	cfg                                           config.Config
	log                                           *storage.Logger
	history                                       *history.Store
	entries                                       []history.Entry
	latest                                        history.Entry
	receiver                                      app.Receiver
	generation, sourceIndex                       int
	heartbeats                                    map[string]time.Time
	states                                        []string
	clipSeq                                       uint32
	ctx                                           context.Context
	cancel, stop                                  context.CancelFunc
	inbox                                         chan delivery
	workers                                       sync.WaitGroup
	controls                                      map[int]*control
	menuText                                      map[int]string
	labels                                        []label
	blocks                                        []block
	rows                                          []row
	fonts                                         [fontCount]uintptr
	switches                                      map[switchStyle][]uint32
	brushes, pens                                 map[uintptr]uintptr
	p                                             palette
}

var active *window
var callback = windows.NewCallback(windowProc)

func newWindow(dir string, c config.Config, h *history.Store) *window {
	a := &window{dir: dir, cfg: c, theme: c.Theme, history: h, log: &storage.Logger{Dir: dir}, sourceIndex: -1, t: i18n.Load(c.Language), inbox: make(chan delivery, 128)}
	a.ctx, a.cancel = context.WithCancel(context.Background())
	if c.Topic != "" {
		a.sourceIndex = 0
	}
	for _, entry := range h.Search("") {
		if entry.Code != "" {
			a.latest = entry
			a.latest.Body = ""
			break
		}
	}
	a.receiver.Parser, _ = c.Rules.Compile()
	return a
}

func Run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if setProcessDpiAwarenessContext.Find() == nil {
		setProcessDpiAwarenessContext.Call(n(-4))
	}
	mutex, err := windows.CreateMutex(nil, false, wide(`Local\CodeLink.WP258.Single`))
	if slices.Contains(os.Args, "--after-update") {
		for attempts := 0; attempts < 150 && errors.Is(err, windows.ERROR_ALREADY_EXISTS); attempts++ {
			if mutex != 0 {
				windows.CloseHandle(mutex)
			}
			time.Sleep(100 * time.Millisecond)
			mutex, err = windows.CreateMutex(nil, false, wide(`Local\CodeLink.WP258.Single`))
		}
	}
	if mutex != 0 {
		defer windows.CloseHandle(mutex)
	}
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		existing, _, _ := findWindow.Call(uintptr(unsafe.Pointer(wide(className))), 0)
		if existing != 0 && !slices.Contains(os.Args, "--tray") {
			post(existing, wmReveal)
		}
		return
	}
	if err != nil {
		box(0, "CodeLink could not start.", 0x10)
		return
	}
	dir, err := storage.Directory()
	if err != nil {
		box(0, i18n.Load("zh-CN")["storage_error"], 0x10)
		return
	}
	c, cerr := config.Load(dir)
	enabled, serr := startup.Enabled()
	if serr == nil && enabled != c.AutoStart {
		c.AutoStart = enabled
		if cerr == nil {
			cerr = c.Save(dir)
		}
	}
	h, herr := history.Open(dir, c.Limit)
	a := newWindow(dir, c, h)
	if notify.Initialize() {
		defer notify.Close()
		a.toasts = notify.Register()
	}
	if err := a.create(); err != nil {
		box(0, "CodeLink could not create its window.", 0x10)
		return
	}
	a.installTray()
	if c.Topic == "" {
		a.change(pageSources)
		a.show()
	} else {
		a.change(pageHome)
		if slices.Contains(os.Args, "--show") {
			a.show()
		}
	}
	if cerr != nil {
		a.log.Record(storage.ConfigReset)
		a.warn("config_error")
	}
	if herr != nil {
		a.log.Record(storage.HistoryReset)
		a.warn("history_error")
	}
	if serr != nil {
		a.log.Record(storage.StartupFailed)
		a.warn("startup_error")
	}
	a.restart()
	a.scheduleUpdates()
	a.loop()
	a.cancel()
	a.workers.Wait()
	a.dropTheme()
	active = nil
}
func (a *window) create() error {
	active = a
	a.instance, _, _ = getModuleHandle.Call(0)
	// Use the matching resource for the tray and the larger About mark.
	a.icon, _, _ = loadImage.Call(a.instance, 1, 1, 48, 48, 0x8000)
	a.brandIcon, _, _ = loadImage.Call(a.instance, 1, 1, 128, 128, 0x8000)
	a.smallIcon, _, _ = loadImage.Call(a.instance, 1, 1, 16, 16, 0x8000)
	if a.icon == 0 {
		a.icon, _, _ = loadIcon.Call(0, 32512)
	}
	if a.brandIcon == 0 {
		a.brandIcon = a.icon
	}
	if a.smallIcon == 0 {
		a.smallIcon = a.icon
	}
	cursor, _, _ := loadCursor.Call(0, 32512)
	wc := windowClass{Style: 3, Proc: callback, Instance: a.instance, Icon: a.icon, SmallIcon: a.smallIcon, Cursor: cursor, Name: wide(className)}
	wc.Size = uint32(unsafe.Sizeof(wc))
	if ok, _, err := registerClassEx.Call(uintptr(unsafe.Pointer(&wc))); ok == 0 && !errors.Is(err, windows.ERROR_CLASS_ALREADY_EXISTS) {
		return err
	}
	taskbar, _, _ := registerWindowMessage.Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	a.taskbar = uint32(taskbar)
	a.dpi = 96
	if getDpiForSystem.Find() == nil {
		d, _, _ := getDpiForSystem.Call()
		a.dpi = max(96, int(d))
	}
	work := workArea()
	ww, wh := int(work.R-work.L), int(work.B-work.T)
	a.dpi = max(72, min(a.dpi, ww*96/850, wh*96/676))
	w, h := min(ww, a.px(948)), min(wh, a.px(728))
	hwnd, _, err := createWindowEx.Call(0, uintptr(unsafe.Pointer(wc.Name)), uintptr(unsafe.Pointer(wide("CodeLink"))),
		wsOverlappedWindow|wsClipChildren, n(int(work.L)+(ww-w)/2), n(int(work.T)+(wh-h)/2), n(w), n(h), 0, 0, a.instance, 0)
	if hwnd == 0 {
		return err
	}
	a.hwnd = hwnd
	a.newTheme()
	a.measure()
	return nil
}
func (a *window) measure() {
	var r rect
	getClientRect.Call(a.hwnd, uintptr(unsafe.Pointer(&r)))
	if r.R == 0 || r.B == 0 {
		return
	}
	a.width = int(r.R) * 96 / a.dpi
	a.height = int(r.B) * 96 / a.dpi
	a.layout()
}
func (a *window) show() {
	mode := uintptr(5)
	if minimized, _, _ := isIconic.Call(a.hwnd); minimized != 0 {
		mode = 9
	}
	showWindow.Call(a.hwnd, mode)
	setForegroundWindow.Call(a.hwnd)
	updateWindow.Call(a.hwnd)
	if a.page == pageSources {
		focus(a.hw(idTitle))
	}
}
func (a *window) hide() {
	if a.tray {
		showWindow.Call(a.hwnd, 0)
		a.autoRestart()
	} else {
		destroyWindow.Call(a.hwnd)
	}
}
func (a *window) loop() {
	var m message
	for {
		ok, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ok) <= 0 {
			return
		}
		if m.ID == 0x100 {
			if m.W == 27 {
				a.hide()
				continue
			}
			if m.W == 13 {
				id, _, _ := getDlgCtrlID.Call(m.Wnd)
				switch int(id) {
				case idAliases, idExtract:
					translateMessage.Call(uintptr(unsafe.Pointer(&m)))
					dispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
					continue
				case idList:
					if a.page != pageSources {
						a.copyRow()
					}
				case idTrial:
					// Enter in the sample field must not save unfinished rules.
					a.layout()
				default:
					if c := a.controls[int(id)]; c != nil && c.kind != field {
						a.command(int(id), 0)
					} else if a.hw(idSave) != 0 {
						a.save()
					}
				}
				continue
			}
		}
		if consumed, _, _ := isDialogMessage.Call(a.hwnd, uintptr(unsafe.Pointer(&m))); consumed != 0 {
			continue
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&m)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}
func windowProc(h uintptr, msg uint32, w, l uintptr) uintptr {
	a := active
	if a != nil {
		if msg == wmMinMax && l != 0 {
			param[minMax](l).MinTrack = point{int32(a.px(840)), int32(a.px(666))}
			return 0
		}
		if a.hwnd != 0 && a.hwnd == h {
			if a.taskbar != 0 && msg == a.taskbar {
				a.installTray()
				return 0
			}
			switch msg {
			case wmErase:
				return 1
			case wmPaint:
				a.paint()
				return 0
			case wmClose:
				a.hide()
				return 0
			case wmSize:
				if w == 1 {
					a.hide()
				} else {
					a.measure()
				}
				return 0
			case wmDpiChanged:
				a.dpi = int(w & 0xffff)
				r := param[rect](l)
				a.dropTheme()
				a.newTheme()
				setWindowPos.Call(h, 0, uintptr(r.L), uintptr(r.T), uintptr(r.R-r.L), uintptr(r.B-r.T), 0x14)
				a.measure()
				return 0
			case wmDrawItem:
				if l != 0 {
					a.drawItem(param[drawItem](l))
				}
				return 1
			case wmMeasureItem:
				if l != 0 {
					d := param[measureItem](l)
					if d.Kind == 1 {
						d.Width = uint32(a.px(208))
						d.Height = uint32(a.px(33))
					} else {
						d.Height = uint32(a.px(rowHeight))
					}
				}
				return 1
			case wmCtlEdit, wmCtlStatic, wmCtlList:
				setTextColor.Call(w, rgb(a.p.text))
				setBkColor.Call(w, rgb(a.p.surface))
				return a.brush(a.p.surface)
			case wmCommand:
				a.command(int(w&0xffff), int((w>>16)&0xffff))
				return 0
			case wmSettingChange, wmThemeChange:
				if a.theme == config.ThemeAuto && a.brushes != nil {
					a.refreshTheme()
				}
			case wmTray:
				a.trayClick(l)
				return 0
			case wmReveal:
				if !a.dirty {
					a.change(pageHome)
				}
				a.show()
				return 0
			case wmTimer:
				a.timer(w)
				return 0
			case wmEvent:
				a.drain()
				return 0
			case wmDestroy:
				a.cancel()
				if a.tray {
					a.removeTray()
				}
				postQuitMessage.Call(0)
				return 0
			}
		}
	}
	r, _, _ := defWindowProc.Call(h, uintptr(msg), w, l)
	return r
}
