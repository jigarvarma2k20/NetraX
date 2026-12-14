// This file is part of NetraX.
// Repository: https://github.com/jigarvarma2k20/NetraX
//
// Copyright (c) 2026 NetraX Contributors
//
// SPDX-License-Identifier: GPL-3.0

package ui

import (
	"encoding/json"
	"fmt"
	"image/color"
	"sync"
	"sync/atomic"
	"time"

	backend "github.com/jigarvarma2k20/netrax/internal/app"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

var mainWindow fyne.Window

var (
	uiRunning atomic.Bool
	uiMu      sync.RWMutex
	uiDriver  fyne.Driver
	uiClip    fyne.Clipboard
)

func uiDo(fn func()) {
	uiMu.RLock()
	defer uiMu.RUnlock()
	if uiRunning.Load() {
		fyne.Do(fn)
	}
}

func uiAlive() bool { return uiRunning.Load() }

type page interface {
	object() fyne.CanvasObject
	OnShow()
}

type navItem struct {
	key   string
	label string
	icon  fyne.Resource
}

// navItems is built lazily so that theme icon resources are resolved after the
// Fyne application has started. Referencing theme icons in a package-level var
// triggers "Attempt to access current Fyne app when none is started" warnings.
func navItems() []navItem {
	return []navItem{
		{"dashboard", "Dashboard", theme.HomeIcon()},
		{"agent", "Agent Chat", theme.InfoIcon()},
		{"history", "History", theme.HistoryIcon()},
		{"intercept", "Interceptor", theme.WarningIcon()},
		{"repeater", "Repeater", theme.MediaReplayIcon()},
		{"decoder", "Decoder", theme.DocumentIcon()},
		{"comparer", "Comparer", theme.ListIcon()},
		{"mcp", "MCP Server", theme.ComputerIcon()},
		{"setup", "Setup", theme.HelpIcon()},
	}
}

type NetraXUI struct {
	app     *backend.App
	fyneApp fyne.App
	win     fyne.Window

	root    *fyne.Container
	content *fyne.Container
	navRow  *fyne.Container

	uptimeLbl *widget.Label
	themeBtn  *widget.Button

	pages        map[string]page
	navTabs      map[string]*navTab
	fileBtnRef   *widget.Button
	viewBtnRef   *widget.Button
	visible      map[string]bool
	current      string
	light        bool
	started      time.Time
	stopTicker   chan struct{}
	historyPage  *historyPage
	repeaterPage *repeaterPage
	agentPage    *agentPage
}

func New(app *backend.App, fyneApp fyne.App, win fyne.Window) *NetraXUI {
	uiDriver = fyneApp.Driver()
	uiClip = fyneApp.Clipboard()
	uiRunning.Store(true)
	mainWindow = win
	u := &NetraXUI{
		app:        app,
		fyneApp:    fyneApp,
		win:        win,
		pages:      map[string]page{},
		navTabs:    map[string]*navTab{},
		visible:    map[string]bool{},
		started:    time.Now(),
		stopTicker: make(chan struct{}),
	}
	for _, item := range navItems() {
		u.visible[item.key] = true
	}
	// Settings is reachable from the header gear rather than the tab bar.
	u.visible["settings"] = true
	if raw := fyneApp.Preferences().String("visible_sections"); raw != "" {
		_ = json.Unmarshal([]byte(raw), &u.visible)
	}
	u.visible["settings"] = true
	u.light = uiLightMode

	u.buildPages()
	u.buildRoot()
	u.showPage("dashboard")
	u.startTicker()
	return u
}

func (u *NetraXUI) buildPages() {
	u.historyPage = newHistoryPage(u)
	u.repeaterPage = newRepeaterPage(u)
	u.agentPage = newAgentPage(u)

	u.pages["dashboard"] = newDashboardPage(u)
	u.pages["agent"] = u.agentPage
	u.pages["history"] = u.historyPage
	u.pages["intercept"] = newInterceptPage(u)
	u.pages["repeater"] = u.repeaterPage
	u.pages["decoder"] = newDecoderPage(u)
	u.pages["comparer"] = newComparerPage(u)
	u.pages["mcp"] = newMCPPage(u)
	u.pages["setup"] = newSetupPage(u)
	u.pages["settings"] = newSettingsPage(u)
}

func (u *NetraXUI) buildRoot() {
	u.content = container.NewStack(u.pages["dashboard"].object())
	u.navRow = container.NewHBox()
	u.rebuildNavRow()

	u.themeBtn = widget.NewButtonWithIcon("", theme.ColorPaletteIcon(), func() { u.toggleTheme() })
	u.themeBtn.Importance = widget.LowImportance
	settingsBtn := widget.NewButtonWithIcon("", theme.SettingsIcon(), func() { u.showPage("settings") })
	settingsBtn.Importance = widget.LowImportance

	fileBtn := widget.NewButton("File", func() {
		showMenuAt(u.fileBtnRef, u.fileMenu())
	})
	fileBtn.Importance = widget.LowImportance
	u.fileBtnRef = fileBtn

	viewBtn := widget.NewButton("View", func() {
		showMenuAt(u.viewBtnRef, u.viewMenu())
	})
	viewBtn.Importance = widget.LowImportance
	u.viewBtnRef = viewBtn

	logo := canvas.NewImageFromResource(netraxLogo)
	logo.FillMode = canvas.ImageFillContain
	logo.SetMinSize(fyne.NewSize(170, 28))

	topRow := container.NewBorder(nil, nil,
		container.NewHBox(logo, fileBtn, viewBtn),
		container.NewHBox(u.themeBtn, settingsBtn),
	)
	topBg := newThemeRect(theme.ColorNameBackground)

	navScroll := container.NewHScroll(u.navRow)
	navBg := newThemeRect(theme.ColorNameBackground)

	header := container.NewVBox(
		container.NewStack(topBg, container.NewPadded(topRow)),
		widget.NewSeparator(),
		container.NewStack(navBg, container.NewPadded(navScroll)),
		widget.NewSeparator(),
	)

	status := u.buildStatusBar()

	contentBg := newThemeRect(theme.ColorNameBackground)
	body := container.NewBorder(header, status, nil, nil,
		container.NewStack(contentBg, u.content),
	)

	rootBg := newThemeRect(theme.ColorNameBackground)
	u.root = container.NewStack(rootBg, body)
}

func (u *NetraXUI) buildStatusBar() fyne.CanvasObject {
	ready := widget.NewLabel("● Ready")
	ready.Importance = widget.SuccessImportance
	version := dimLabel("NetraX v1.0.0")
	u.uptimeLbl = dimLabel("Up: 0s")

	left := container.NewHBox(ready, version)
	right := container.NewHBox(u.uptimeLbl)
	bar := container.NewBorder(nil, nil, left, right)
	bg := newThemeRect(theme.ColorNameMenuBackground)
	return container.NewVBox(widget.NewSeparator(), container.NewStack(bg, container.NewPadded(bar)))
}

func (u *NetraXUI) rebuildNavRow() {
	u.navRow.Objects = nil
	u.navTabs = map[string]*navTab{}
	for _, item := range navItems() {
		if !u.visible[item.key] {
			continue
		}
		key := item.key
		tab := newNavTab(item.label, item.icon, func() { u.showPage(key) })
		u.navTabs[key] = tab
		u.navRow.Add(container.NewPadded(tab))
	}
	u.navRow.Refresh()

	if u.current != "" && !u.visible[u.current] {
		for _, item := range navItems() {
			if u.visible[item.key] {
				u.showPage(item.key)
				break
			}
		}
	}
}

func (u *NetraXUI) showPage(key string) {
	if !u.visible[key] {
		return
	}
	p, ok := u.pages[key]
	if !ok {
		return
	}
	u.current = key
	u.content.Objects = []fyne.CanvasObject{p.object()}
	u.content.Refresh()

	for k, tab := range u.navTabs {
		tab.SetActive(k == key)
	}

	if p != nil {
		p.OnShow()
	}
}

func (u *NetraXUI) refreshAllPages() {
	for _, p := range u.pages {
		if r, ok := p.(interface{ OnRefresh() }); ok {
			r.OnRefresh()
		}
	}
}

func (u *NetraXUI) reloadAllPages() {
	for _, p := range u.pages {
		if r, ok := p.(interface{ Reload() }); ok {
			r.Reload()
			continue
		}
		if r, ok := p.(interface{ OnRefresh() }); ok {
			r.OnRefresh()
		}
	}
}

func (u *NetraXUI) fileMenu() *fyne.Menu {
	return fyne.NewMenu("File",
		fyne.NewMenuItem("Save Project...", func() {
			go func() {
				if err := u.app.ExportProject(); err != nil {
					showError("Export failed", err)
				} else {
					showInfo("Success", "Project exported successfully!")
				}
			}()
		}),
		fyne.NewMenuItem("Open Project...", func() {
			showConfirm("Import Project", "This will overwrite your current session. Do you want to continue?", "Import", func() {
				go func() {
					if err := u.app.ImportProject(); err != nil {
						showError("Import failed", err)
						return
					}
					uiDo(func() { u.reloadAllPages() })
				}()
			})
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("New Project (Reset)", func() {
			showConfirm("New Project", "Are you sure you want to start a new project? All unsaved data will be lost.", "Create New", func() {
				u.app.ResetProject()
				u.reloadAllPages()
			})
		}),
	)
}

func (u *NetraXUI) viewMenu() *fyne.Menu {
	items := make([]*fyne.MenuItem, 0, len(navItems()))
	for _, item := range navItems() {
		item := item
		mi := fyne.NewMenuItem(item.label, func() {
			u.visible[item.key] = !u.visible[item.key]
			if raw, err := json.Marshal(u.visible); err == nil {
				u.fyneApp.Preferences().SetString("visible_sections", string(raw))
			}
			u.rebuildNavRow()
		})
		mi.Checked = u.visible[item.key]
		items = append(items, mi)
	}
	return fyne.NewMenu("View", items...)
}

func (u *NetraXUI) MainMenu() *fyne.MainMenu {
	file := fyne.NewMenu("File",
		fyne.NewMenuItem("Save Project...", func() {
			go func() {
				if err := u.app.ExportProject(); err != nil {
					showError("Export failed", err)
				} else {
					showInfo("Success", "Project exported successfully!")
				}
			}()
		}),
		fyne.NewMenuItem("Open Project...", func() {
			showConfirm("Import Project", "This will overwrite your current session. Do you want to continue?", "Import", func() {
				go func() {
					if err := u.app.ImportProject(); err != nil {
						showError("Import failed", err)
						return
					}
					uiDo(func() { u.reloadAllPages() })
				}()
			})
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Quit NetraX", func() {
			if u.app.Quit != nil {
				u.app.Quit()
			}
		}),
	)

	view := fyne.NewMenu("View",
		fyne.NewMenuItem("Toggle Theme", func() { u.toggleTheme() }),
		fyne.NewMenuItem("Refresh", func() { u.refreshAllPages() }),
	)

	help := fyne.NewMenu("Help",
		fyne.NewMenuItem("About NetraX", func() {
			showInfo("About NetraX", "NetraX v1.0.0\nHTTP traffic interception and security analysis toolkit.")
		}),
	)

	return fyne.NewMainMenu(file, view, help)
}

func (u *NetraXUI) toggleTheme() {
	u.light = !u.light
	uiLightMode = u.light
	if u.light {
		u.fyneApp.Preferences().SetString("theme", "light")
	} else {
		u.fyneApp.Preferences().SetString("theme", "dark")
	}
	u.fyneApp.Settings().SetTheme(netraxTheme{})
	refreshThemeRects()
	u.refreshAllPages()
	if c := u.win.Content(); c != nil {
		c.Refresh()
	}
}

func (u *NetraXUI) startTicker() {
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-u.stopTicker:
				return
			case <-ticker.C:
				if !uiAlive() {
					return
				}
				elapsed := int(time.Since(u.started).Seconds())
				var text string
				switch {
				case elapsed < 60:
					text = fmt.Sprintf("Up: %ds", elapsed)
				case elapsed < 3600:
					text = fmt.Sprintf("Up: %dm %ds", elapsed/60, elapsed%60)
				default:
					text = fmt.Sprintf("Up: %dh %dm", elapsed/3600, (elapsed%3600)/60)
				}
				uiDo(func() {
					if u.uptimeLbl != nil {
						u.uptimeLbl.SetText(text)
					}
				})
			}
		}
	}()
}

func (u *NetraXUI) Root() fyne.CanvasObject {
	return u.root
}

func (u *NetraXUI) Stop() {
	uiMu.Lock()
	uiRunning.Store(false)
	uiMu.Unlock()
	select {
	case <-u.stopTicker:
	default:
		close(u.stopTicker)
	}
}

// navTab is a tab-style navigation control with a subtle active highlight.
type navTab struct {
	widget.BaseWidget
	label   *widget.Label
	bg      *canvas.Rectangle
	icon    fyne.Resource
	onTap   func()
	active  bool
	hovered bool
}

func newNavTab(text string, icon fyne.Resource, onTap func()) *navTab {
	n := &navTab{onTap: onTap, icon: icon}
	n.label = widget.NewLabel(text)
	n.label.TextStyle = fyne.TextStyle{Bold: true}
	n.bg = canvas.NewRectangle(color.Transparent)
	n.bg.CornerRadius = 8
	n.ExtendBaseWidget(n)
	n.SetActive(false)
	return n
}

func (n *navTab) SetActive(active bool) {
	n.active = active
	n.apply()
}

func (n *navTab) apply() {
	switch {
	case n.active:
		n.bg.FillColor = withAlpha(nColor(theme.ColorNamePrimary), 0x24)
		n.label.Importance = widget.HighImportance
	case n.hovered:
		n.bg.FillColor = withAlpha(nColor(theme.ColorNameForeground), 0x12)
		n.label.Importance = widget.MediumImportance
	default:
		n.bg.FillColor = color.Transparent
		n.label.Importance = widget.LowImportance
	}
	n.bg.Refresh()
	n.label.Refresh()
}

func (n *navTab) Tapped(*fyne.PointEvent) {
	if n.onTap != nil {
		n.onTap()
	}
}

func (n *navTab) MouseIn(*desktop.MouseEvent)    { n.hovered = true; n.apply() }
func (n *navTab) MouseMoved(*desktop.MouseEvent) {}
func (n *navTab) MouseOut()                      { n.hovered = false; n.apply() }
func (n *navTab) Cursor() desktop.Cursor         { return desktop.PointerCursor }

func (n *navTab) CreateRenderer() fyne.WidgetRenderer {
	content := container.NewHBox()
	if n.icon != nil {
		content.Add(widget.NewIcon(n.icon))
	}
	content.Add(n.label)
	return widget.NewSimpleRenderer(container.NewStack(n.bg, container.NewPadded(content)))
}
