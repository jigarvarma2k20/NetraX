// This file is part of NetraX.
// Repository: https://github.com/jigarvarma2k20/NetraX
//
// Copyright (c) 2026 NetraX Contributors
//
// SPDX-License-Identifier: GPL-3.0

package ui

import (
	"fmt"
	backend "github.com/jigarvarma2k20/netrax/internal/app"
	"image/color"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/jigarvarma2k20/netrax/internal/core/domain"
)

type historyPage struct {
	ui   *NetraXUI
	app  *backend.App
	root *fyne.Container

	search    *widget.Entry
	countLbl  *widget.Label
	list      *widget.List
	split     *container.Split
	loadBtn   *toneButton
	filterBtn *widget.Button
	idHdr     *tableHeader
	methodHdr *tableHeader
	statusHdr *tableHeader
	urlHdr    *tableHeader
	sizeHdr   *tableHeader

	txns        []domain.HTTPTransactionDTO
	filters     domain.FilterOptions
	offset      int
	limit       int
	hasMore     bool
	total       int
	selected    *domain.HTTPTransactionDTO
	selectedRow int

	reqPanel  *requestPanel
	respPanel *responsePanel
	inspector *fyne.Container

	started     bool
	searchTimer *time.Timer
	unsubReq    func()
	unsubResp   func()
}

func newHistoryPage(ui *NetraXUI) *historyPage {
	p := &historyPage{
		ui:          ui,
		app:         ui.app,
		limit:       100,
		selectedRow: -1,
		filters:     domain.FilterOptions{SortBy: "id", SortDesc: true},
	}
	p.search = newSearchEntry("Filter requests (url, host, method, status)...")
	p.search.OnChanged = func(string) {
		if p.searchTimer != nil {
			p.searchTimer.Stop()
		}
		p.searchTimer = time.AfterFunc(400*time.Millisecond, func() {
			p.filters.SearchQuery = p.search.Text
			p.reload()
		})
	}

	p.countLbl = dimLabel("0/0")

	p.filterBtn = widget.NewButtonWithIcon("", theme.SettingsIcon(), func() {
		showMenuAt(p.filterBtn, p.filterMenu())
	})
	p.filterBtn.Importance = widget.LowImportance

	actionsBtn := widget.NewButtonWithIcon("", theme.MoreHorizontalIcon(), func() {
		if p.selected == nil {
			return
		}
		showMenuAt(p.filterBtn, p.actionsMenu(*p.selected))
	})
	actionsBtn.Importance = widget.LowImportance

	clearBtn := newToneButton("Clear", nColor(theme.ColorNamePlaceHolder), buttonOutlined, func() {
		p.txns = nil
		p.offset = 0
		p.hasMore = true
		p.selected = nil
		p.clearInspector()
		p.reload()
	})

	searchBox := container.NewBorder(nil, nil,
		widget.NewIcon(theme.SearchIcon()),
		container.NewHBox(p.filterBtn),
		p.search,
	)
	topBar := container.NewBorder(nil, nil,
		nil,
		container.NewHBox(p.countLbl, hgap(12), actionsBtn, hgap(12), clearBtn),
		searchBox,
	)

	p.idHdr = newTableHeader()
	p.idHdr.Set("Id", func() { p.toggleSort("id") })
	p.methodHdr = newTableHeader()
	p.methodHdr.Set("Method", func() { p.toggleSort("method") })
	p.statusHdr = newTableHeader()
	p.statusHdr.Set("Status", func() { p.toggleSort("status") })
	p.urlHdr = newTableHeader()
	p.urlHdr.Set("URL", func() { p.toggleSort("url") })
	p.sizeHdr = newTableHeader()
	p.sizeHdr.Set("Size", nil)
	p.sizeHdr.SetAlignment(fyne.TextAlignTrailing)
	headerRow := container.New(trafficLayout{},
		p.idHdr, p.methodHdr, p.statusHdr, p.urlHdr, p.sizeHdr,
	)

	p.list = widget.NewList(
		func() int { return len(p.txns) },
		func() fyne.CanvasObject { return newTrafficRowWidget(p) },
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if int(id) < 0 || int(id) >= len(p.txns) {
				return
			}
			obj.(*trafficRowWidget).SetData(int(id), p.txns[id])
		},
	)
	p.list.HideSeparators = true
	p.list.OnSelected = func(id widget.ListItemID) {
		if int(id) < 0 || int(id) >= len(p.txns) {
			return
		}
		p.selectedRow = int(id)
		p.selectTransaction(p.txns[id])
	}

	p.loadBtn = newToneButton("Load more", accent(), buttonOutlined, func() {
		p.loadMore()
	})
	tableFooter := container.NewHBox(dimLabel("Scroll or load more to fetch older traffic."), spacer(), p.loadBtn)

	tableBody := container.NewBorder(container.NewVBox(headerRow, widget.NewSeparator()), nil, nil, nil, p.list)
	tableArea := container.NewBorder(topBar, container.NewPadded(tableFooter), nil, nil, tableBody)

	p.reqPanel = newRequestPanel(false)
	p.respPanel = newResponsePanel(false)
	p.respPanel.editor.SetAction(newIconTap(theme.CancelIcon(), func() { p.clearSelection() }))
	p.inspector = container.NewStack(container.NewHSplit(p.reqPanel.object(), p.respPanel.object()))

	p.split = container.NewVSplit(tableArea, p.inspector)
	p.split.SetOffset(0.55)
	p.inspector.Hide()
	p.root = container.NewStack(pagePad(p.split))

	return p
}

func (p *historyPage) object() fyne.CanvasObject { return p.root }

func (p *historyPage) OnShow() {
	if !p.started {
		p.started = true
		p.unsubReq = backend.Events.Subscribe("newRequestRecived", func(data any) {
			id, ok := data.(int64)
			if !ok {
				return
			}
			p.handleNewRequest(id)
		})
		p.unsubResp = backend.Events.Subscribe("requestWithResponse", func(data any) {
			id, ok := data.(int64)
			if !ok {
				return
			}
			p.handleNewResponse(id)
		})
		p.reload()
	}
}

func (p *historyPage) OnRefresh() { p.reload() }

func (p *historyPage) isFiltered() bool {
	f := p.filters
	return f.SearchQuery != "" || len(f.StatusCodes) > 0 || f.HideMedia || f.HideCSS || f.HideJS ||
		(f.SortBy != "" && f.SortBy != "id") || !f.SortDesc
}

func (p *historyPage) reload() {
	if !p.started {
		return
	}
	p.offset = 0
	p.hasMore = true
	go func() {
		count, _ := p.app.GetFilteredRequestsCount(p.filters)
		txns, err := p.app.GetFilteredRequests(p.filters, p.limit, 0)
		if err != nil {
			return
		}
		uiDo(func() {
			p.txns = txns
			p.total = count
			p.offset = len(txns)
			p.hasMore = len(txns) == p.limit
			p.selectedRow = -1
			p.clearSelection()
			p.refreshTable()
		})
	}()
}

func (p *historyPage) loadMore() {
	if !p.hasMore {
		return
	}
	go func() {
		txns, err := p.app.GetFilteredRequests(p.filters, p.limit, p.offset)
		if err != nil {
			return
		}
		uiDo(func() {
			if len(txns) == 0 {
				p.hasMore = false
			} else {
				seen := map[int64]bool{}
				for _, t := range p.txns {
					seen[t.Index] = true
				}
				for _, t := range txns {
					if !seen[t.Index] {
						p.txns = append(p.txns, t)
					}
				}
				p.offset += len(txns)
				p.hasMore = len(txns) == p.limit
			}
			p.refreshTable()
		})
	}()
}

func (p *historyPage) refreshTable() {
	p.list.Refresh()
	p.refreshHeader()
	p.countLbl.SetText(fmt.Sprintf("%d/%d", len(p.txns), p.total))
	p.loadBtn.SetDisabled(!p.hasMore)
}

func (p *historyPage) refreshHeader() {
	p.idHdr.SetText(headerLabel("Id", "id", p.filters))
	p.methodHdr.SetText(headerLabel("Method", "method", p.filters))
	p.statusHdr.SetText(headerLabel("Status", "status", p.filters))
	p.urlHdr.SetText(headerLabel("URL", "url", p.filters))
}

func headerLabel(base, col string, filters domain.FilterOptions) string {
	if filters.SortBy != col {
		return base
	}
	if filters.SortDesc {
		return base + " ▼"
	}
	return base + " ▲"
}

func (p *historyPage) toggleSort(col string) {
	if p.filters.SortBy == col {
		p.filters.SortDesc = !p.filters.SortDesc
	} else {
		p.filters.SortBy = col
		p.filters.SortDesc = false
	}
	p.reload()
}

func (p *historyPage) handleNewRequest(id int64) {
	if p.isFiltered() {
		return
	}
	txn, err := p.app.GetRequestByID(id, true)
	if err != nil || txn == nil {
		return
	}
	uiDo(func() {
		for _, t := range p.txns {
			if t.Index == id {
				return
			}
		}
		p.txns = append([]domain.HTTPTransactionDTO{*txn}, p.txns...)
		if len(p.txns) > 1000 {
			p.txns = p.txns[:1000]
		}
		if p.selectedRow >= 0 {
			p.selectedRow++
			p.list.Select(p.selectedRow)
		}
		p.total++
		p.refreshTable()
	})
}

func (p *historyPage) handleNewResponse(id int64) {
	if p.isFiltered() {
		return
	}
	txn, err := p.app.GetRequestByID(id, true)
	if err != nil || txn == nil {
		return
	}
	uiDo(func() {
		for i := range p.txns {
			if p.txns[i].Index == id {
				p.txns[i].Response = txn.Response
				p.list.Refresh()
				return
			}
		}
	})
}

func (p *historyPage) selectTransaction(txn domain.HTTPTransactionDTO) {
	p.selected = &txn
	p.reqPanel.SetDTO(txn.Request)
	p.respPanel.SetDTO(nil)
	p.inspector.Show()
	p.split.SetOffset(0.57)
	p.split.Refresh()

	id := txn.Index
	go func() {
		full, err := p.app.GetRequestByID(id, false)
		if err != nil || full == nil {
			return
		}
		uiDo(func() {
			p.reqPanel.SetDTO(full.Request)
			resp := full.Response
			p.respPanel.SetDTO(&resp)
		})
	}()
}

func (p *historyPage) clearSelection() {
	p.selected = nil
	p.selectedRow = -1
	p.list.UnselectAll()
	p.split.SetOffset(1)
	p.inspector.Hide()
	p.split.Refresh()
}

func (p *historyPage) clearInspector() {
	p.reqPanel.SetDTO(domain.HTTPRequestDTO{})
	p.respPanel.SetDTO(nil)
}

func (p *historyPage) filterMenu() *fyne.Menu {
	statusItem := func(code string) *fyne.MenuItem {
		mi := fyne.NewMenuItem(code, func() {
			found := false
			for i, s := range p.filters.StatusCodes {
				if s == code {
					p.filters.StatusCodes = append(p.filters.StatusCodes[:i], p.filters.StatusCodes[i+1:]...)
					found = true
					break
				}
			}
			if !found {
				p.filters.StatusCodes = append(p.filters.StatusCodes, code)
			}
			p.reload()
		})
		for _, s := range p.filters.StatusCodes {
			if s == code {
				mi.Checked = true
			}
		}
		return mi
	}

	hideItem := func(label string, value *bool) *fyne.MenuItem {
		mi := fyne.NewMenuItem(label, func() {
			*value = !*value
			p.reload()
		})
		mi.Checked = *value
		return mi
	}

	return fyne.NewMenu("Filter Settings",
		fyne.NewMenuItem("Status Codes", nil),
		statusItem("1xx"),
		statusItem("2xx"),
		statusItem("3xx"),
		statusItem("4xx"),
		statusItem("5xx"),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Hide Noise", nil),
		hideItem("Hide Media (Images/Video)", &p.filters.HideMedia),
		hideItem("Hide CSS", &p.filters.HideCSS),
		hideItem("Hide JS", &p.filters.HideJS),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Clear Filters", func() {
			p.filters = domain.FilterOptions{SortBy: "id", SortDesc: true}
			p.search.SetText("")
			p.reload()
		}),
	)
}

func (p *historyPage) actionsMenu(txn domain.HTTPTransactionDTO) *fyne.Menu {
	return fyne.NewMenu("Actions",
		fyne.NewMenuItem("Copy URL", func() { copyText(txn.Request.URL) }),
		fyne.NewMenuItem("Copy as cURL", func() { copyText(buildCurlFromRequest(txn.Request)) }),
		fyne.NewMenuItem("Copy as requests (Python)", func() { copyText(buildPythonRequestsFromRequest(txn.Request)) }),
		fyne.NewMenuItem("Copy as fetch", func() { copyText(buildFetchFromRequest(txn.Request)) }),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Send to Repeater", func() {
			if p.ui.repeaterPage != nil {
				p.ui.repeaterPage.addFromTransaction(txn)
				p.ui.showPage("repeater")
			}
		}),
		fyne.NewMenuItem("Send to Comparer", func() {
			if cp, ok := p.ui.pages["comparer"].(*comparerPage); ok {
				cp.pushSelection(txn.Index)
				p.ui.showPage("comparer")
			}
		}),
		fyne.NewMenuItem("Send to AI Agent", func() {
			if p.ui.agentPage != nil {
				p.ui.agentPage.setDraft(fmt.Sprintf("Analyze #%d", txn.Index))
				p.ui.showPage("agent")
			}
		}),
	)
}

func compactURL(url string) string {
	if len(url) > 120 {
		return url[:117] + "..."
	}
	return strings.TrimSpace(url)
}

const (
	trafficIDWidth     float32 = 70
	trafficMethodWidth float32 = 100
	trafficStatusWidth float32 = 80
	trafficSizeWidth   float32 = 100
)

type trafficLayout struct{}

func (trafficLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	height := float32(0)
	for _, o := range objects {
		if m := o.MinSize(); m.Height > height {
			height = m.Height
		}
	}
	return fyne.NewSize(
		trafficIDWidth+trafficMethodWidth+trafficStatusWidth+trafficSizeWidth+220,
		height+2*theme.Padding(),
	)
}

func (trafficLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) < 5 {
		return
	}
	pad := theme.Padding()
	x := pad
	widths := []float32{trafficIDWidth, trafficMethodWidth, trafficStatusWidth}
	for i := 0; i < 3; i++ {
		objects[i].Move(fyne.NewPos(x, 0))
		objects[i].Resize(fyne.NewSize(widths[i], size.Height))
		x += widths[i]
	}
	urlW := size.Width - (trafficIDWidth + trafficMethodWidth + trafficStatusWidth + trafficSizeWidth) - 2*pad
	if urlW < 80 {
		urlW = 80
	}
	objects[3].Move(fyne.NewPos(x, 0))
	objects[3].Resize(fyne.NewSize(urlW, size.Height))
	x += urlW
	objects[4].Move(fyne.NewPos(x, 0))
	objects[4].Resize(fyne.NewSize(size.Width-x-pad, size.Height))
}

type trafficRowWidget struct {
	widget.BaseWidget
	page   *historyPage
	index  int
	bg     *canvas.Rectangle
	id     *widget.Label
	method *chip
	status *widget.Label
	url    *widget.Label
	size   *widget.Label
}

func newTrafficRowWidget(page *historyPage) *trafficRowWidget {
	r := &trafficRowWidget{page: page, bg: canvas.NewRectangle(color.Transparent)}
	mono := fyne.TextStyle{Monospace: true}

	r.id = widget.NewLabel("")
	r.id.TextStyle = mono
	r.id.Importance = widget.LowImportance

	r.method = newChip("GET", accent())
	r.status = widget.NewLabel("")
	r.status.TextStyle = mono

	r.url = widget.NewLabel("")
	r.url.TextStyle = mono
	r.url.Truncation = fyne.TextTruncateEllipsis

	r.size = widget.NewLabel("")
	r.size.TextStyle = mono
	r.size.Alignment = fyne.TextAlignTrailing
	r.size.Importance = widget.LowImportance

	r.ExtendBaseWidget(r)
	return r
}

func (r *trafficRowWidget) SetData(index int, txn domain.HTTPTransactionDTO) {
	r.index = index
	if index%2 == 1 {
		r.bg.FillColor = withAlpha(nColor(theme.ColorNameForeground), 0x08)
	} else {
		r.bg.FillColor = color.Transparent
	}
	r.bg.Refresh()
	r.id.SetText(fmt.Sprintf("%d", txn.Index))

	r.method.Set(txn.Request.Method, methodColor(txn.Request.Method))

	if txn.Response.StatusCode != 0 {
		r.status.SetText(fmt.Sprintf("%d", txn.Response.StatusCode))
		r.status.Importance = statusImportance(txn.Response.StatusCode)
		r.size.SetText(fmt.Sprintf("%dB", txn.Response.ContentLength))
	} else {
		r.status.SetText("...")
		r.status.Importance = widget.LowImportance
		r.size.SetText("-")
	}
	r.url.SetText(txn.Request.URL)
	r.url.Importance = widget.MediumImportance
}

func (r *trafficRowWidget) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(r.bg, container.New(trafficLayout{},
		r.id, container.NewHBox(r.method), r.status, r.url, r.size,
	)))
}

func (r *trafficRowWidget) Tapped(*fyne.PointEvent) {
	r.selectRow()
}

func (r *trafficRowWidget) DoubleTapped(*fyne.PointEvent) {
	r.selectRow()
}

func (r *trafficRowWidget) selectRow() {
	if r.page == nil || r.index < 0 || r.index >= len(r.page.txns) {
		return
	}
	// Force OnSelected even when this row was already selected.
	r.page.list.Unselect(r.index)
	r.page.list.Select(r.index)
}

func (r *trafficRowWidget) TappedSecondary(*fyne.PointEvent) {
	if r.page == nil || r.index < 0 || r.index >= len(r.page.txns) {
		return
	}
	showMenuAt(r, r.page.actionsMenu(r.page.txns[r.index]))
}
