// This file is part of NetraX.
// Repository: https://github.com/jigarvarma2k20/NetraX
//
// Copyright (c) 2026 NetraX Contributors
//
// SPDX-License-Identifier: GPL-3.0

package ui

import (
	"fmt"
	"image/color"
	"sort"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	backend "github.com/jigarvarma2k20/netrax/internal/app"
	"github.com/jigarvarma2k20/netrax/internal/core/domain"
)

type pendingItem struct {
	id     int64
	kind   string
	method string
	status int
	url    string
}

type interceptPage struct {
	ui   *NetraXUI
	app  *backend.App
	root *fyne.Container

	reqs  []domain.HTTPTransactionDTO
	resps []domain.HTTPTransactionDTO

	listBox   *fyne.Container
	editorBox *fyne.Container
	headerLbl *widget.Label
	toggleBtn *toneButton
	barBg     *themeRect

	reqPanel  *requestPanel
	respPanel *responsePanel

	selectedID   int64
	selectedKind string
	editReq      domain.HTTPRequestDTO
	editResp     domain.HTTPResponseDTO

	interceptOn bool
	started     bool
}

func newInterceptPage(ui *NetraXUI) *interceptPage {
	p := &interceptPage{ui: ui, app: ui.app}

	p.toggleBtn = newToneButton("INTERCEPT IS OFF", nColor(theme.ColorNamePlaceHolder), buttonOutlined, func() { p.toggleIntercept() })

	forwardAll := newToneButton("FORWARD ALL PENDING", successColor(), buttonOutlined, func() {
		p.app.ForwardAll()
		p.reqs = nil
		p.resps = nil
		p.clearSelection()
		p.rebuildList()
	})

	p.listBox = container.NewVBox()
	listScroll := container.NewVScroll(p.listBox)
	leftHeader := container.NewVBox(
		container.NewPadded(container.NewGridWithColumns(1, p.toggleBtn)),
		container.NewPadded(container.NewGridWithColumns(1, forwardAll)),
		widget.NewSeparator(),
	)
	left := container.NewBorder(leftHeader, nil, nil, nil, listScroll)
	leftBg := newThemeRect(theme.ColorNameMenuBackground)
	leftPane := container.NewStack(leftBg, left)
	leftPane.Resize(fyne.NewSize(320, 600))

	p.barBg = newThemeRect(theme.ColorNameMenuBackground)
	p.headerLbl = titleLabel("No intercepted item selected")
	p.reqPanel = newRequestPanel(true)
	p.respPanel = newResponsePanel(true)
	p.reqPanel.onChange = func(dto domain.HTTPRequestDTO) { p.editReq = dto }
	p.respPanel.onChange = func(dto domain.HTTPResponseDTO) { p.editResp = dto }

	p.editorBox = container.NewStack()
	p.showEmptyState()

	split := container.NewHSplit(leftPane, p.editorBox)
	split.SetOffset(0.24)
	p.root = container.NewStack(split)
	return p
}

func (p *interceptPage) object() fyne.CanvasObject { return p.root }

func (p *interceptPage) OnShow() {
	p.refreshPending()
	if p.started {
		return
	}
	p.started = true
	backend.Events.Subscribe("interceptedRequest", func(data any) {
		id, ok := data.(int64)
		if !ok {
			return
		}
		p.addPending(id, "request")
	})
	backend.Events.Subscribe("interceptedResponse", func(data any) {
		id, ok := data.(int64)
		if !ok {
			return
		}
		p.addPending(id, "response")
	})
	backend.Events.Subscribe("interceptStatus", func(data any) {
		on, ok := data.(bool)
		if !ok {
			return
		}
		uiDo(func() {
			p.interceptOn = on
			p.syncToggle()
		})
	})
}

func (p *interceptPage) OnRefresh() { p.refreshPending() }

func (p *interceptPage) Reload() {
	p.reqs = nil
	p.resps = nil
	p.clearSelection()
	p.refreshPending()
}

func (p *interceptPage) syncToggle() {
	if p.interceptOn {
		p.toggleBtn.SetText("INTERCEPT IS ON")
		p.toggleBtn.SetTone(accent())
	} else {
		p.toggleBtn.SetText("INTERCEPT IS OFF")
		p.toggleBtn.SetTone(nColor(theme.ColorNamePlaceHolder))
	}
}

func (p *interceptPage) toggleIntercept() {
	p.interceptOn = !p.interceptOn
	p.app.SetIntercept(p.interceptOn)
	p.syncToggle()
	if !p.interceptOn {
		p.reqs = nil
		p.resps = nil
		p.clearSelection()
		p.rebuildList()
	}
}

func (p *interceptPage) refreshPending() {
	go func() {
		reqs, _ := p.app.GetInterceptedRequests()
		resps, _ := p.app.GetInterceptedResponses()
		uiDo(func() {
			p.reqs = reqs
			p.resps = resps
			p.rebuildList()
			if len(p.combined()) == 0 {
				p.clearSelection()
			} else if p.selectedID == 0 {
				p.selectItem(p.combined()[0])
			}
		})
	}()
}

func (p *interceptPage) addPending(id int64, kind string) {
	go func() {
		txn, err := p.app.GetRequestByID(id, false)
		if err != nil || txn == nil {
			return
		}
		uiDo(func() {
			if kind == "request" {
				p.reqs = appendUniqueTxn(p.reqs, *txn)
			} else {
				p.resps = appendUniqueTxn(p.resps, *txn)
			}
			p.rebuildList()
			if p.selectedID == 0 {
				p.selectItem(p.combined()[0])
			}
		})
	}()
}

func appendUniqueTxn(list []domain.HTTPTransactionDTO, txn domain.HTTPTransactionDTO) []domain.HTTPTransactionDTO {
	for _, t := range list {
		if t.Index == txn.Index {
			return list
		}
	}
	return append(list, txn)
}

func (p *interceptPage) combined() []pendingItem {
	items := make([]pendingItem, 0, len(p.reqs)+len(p.resps))
	for _, t := range p.reqs {
		items = append(items, pendingItem{id: t.Index, kind: "request", method: t.Request.Method, url: t.Request.URL})
	}
	for _, t := range p.resps {
		items = append(items, pendingItem{id: t.Index, kind: "response", status: t.Response.StatusCode, url: t.Request.URL})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].id < items[j].id })
	return items
}

func (p *interceptPage) rebuildList() {
	p.listBox.Objects = nil
	items := p.combined()
	if len(items) == 0 {
		p.listBox.Add(container.NewPadded(dimLabel("No intercepted items.")))
	}
	for _, item := range items {
		item := item
		var content fyne.CanvasObject
		if item.kind == "request" {
			method := widget.NewLabel(item.method)
			method.Importance = methodImportance(item.method)
			method.TextStyle = fyne.TextStyle{Bold: true}
			id := dimLabel(fmt.Sprintf("#%d", item.id))
			url := dimLabel(compactURL(item.url))
			url.Truncation = fyne.TextTruncateEllipsis
			content = container.NewVBox(
				container.NewHBox(widget.NewIcon(theme.NavigateNextIcon()), method, id),
				url,
			)
		} else {
			status := widget.NewLabel(fmt.Sprintf("%d", item.status))
			status.Importance = statusImportance(item.status)
			status.TextStyle = fyne.TextStyle{Bold: true}
			id := dimLabel(fmt.Sprintf("#%d", item.id))
			url := dimLabel("Response to " + compactURL(item.url))
			url.Truncation = fyne.TextTruncateEllipsis
			content = container.NewVBox(
				container.NewHBox(widget.NewIcon(theme.NavigateBackIcon()), status, id),
				url,
			)
		}
		row := newPendingRow(content, func() { p.selectItem(item) })
		row.SetSelected(p.selectedID == item.id && p.selectedKind == item.kind)
		p.listBox.Add(row)
	}
	p.listBox.Refresh()
}

type pendingRow struct {
	widget.BaseWidget
	bg      *canvas.Rectangle
	content fyne.CanvasObject
	onTap   func()
}

func newPendingRow(content fyne.CanvasObject, onTap func()) *pendingRow {
	r := &pendingRow{
		bg:      canvas.NewRectangle(color.Transparent),
		content: content,
		onTap:   onTap,
	}
	r.ExtendBaseWidget(r)
	return r
}

func (r *pendingRow) SetSelected(selected bool) {
	if selected {
		r.bg.FillColor = withAlpha(accent(), 0x1c)
	} else {
		r.bg.FillColor = color.Transparent
	}
	r.bg.Refresh()
}

func (r *pendingRow) Tapped(*fyne.PointEvent) {
	if r.onTap != nil {
		r.onTap()
	}
}

func (r *pendingRow) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(r.bg, container.NewPadded(r.content)))
}

func (p *interceptPage) selectItem(item pendingItem) {
	p.selectedID = item.id
	p.selectedKind = item.kind
	if item.kind == "request" {
		for _, t := range p.reqs {
			if t.Index == item.id {
				p.editReq = t.Request
				p.reqPanel.lastSig = ""
				p.reqPanel.SetDTO(t.Request)
				p.headerLbl.SetText(fmt.Sprintf("REQUEST  #%d  %s", item.id, compactURL(item.url)))
				p.setEditor(p.reqPanel.object(), true)
				break
			}
		}
	} else {
		for _, t := range p.resps {
			if t.Index == item.id {
				p.editResp = t.Response
				p.respPanel.lastSig = ""
				p.respPanel.SetDTO(&t.Response)
				p.headerLbl.SetText(fmt.Sprintf("RESPONSE  #%d  %d", item.id, t.Response.StatusCode))
				p.setEditor(p.respPanel.object(), false)
				break
			}
		}
	}
	p.rebuildList()
}

func (p *interceptPage) setEditor(panel fyne.CanvasObject, isRequest bool) {
	dropBtn := newToneButton("Drop", dangerColor(), buttonOutlined, func() { p.drop() })

	forwardBtn := newToneButton("Forward", accent(), buttonFilled, func() { p.forward() })

	buttons := container.NewHBox(dropBtn)
	if isRequest {
		interceptResp := newToneButton("Intercept Response", warningColor(), buttonOutlined, func() { p.forwardAndInterceptResponse() })
		buttons.Add(interceptResp)
	}
	buttons.Add(forwardBtn)

	bar := container.NewStack(p.barBg, container.NewPadded(container.NewBorder(nil, nil, p.headerLbl, buttons)))
	p.editorBox.Objects = []fyne.CanvasObject{
		container.NewBorder(bar, nil, nil, nil, panel),
	}
	p.editorBox.Refresh()
}

func (p *interceptPage) showEmptyState() {
	p.headerLbl.SetText("No intercepted item selected")
	state := container.NewCenter(container.NewVBox(
		widget.NewLabelWithStyle("Interceptor is Empty", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		dimLabel("Turn on intercept to capture traffic."),
	))
	p.editorBox.Objects = []fyne.CanvasObject{state}
	p.editorBox.Refresh()
}

func (p *interceptPage) clearSelection() {
	p.selectedID = 0
	p.selectedKind = ""
	p.headerLbl.SetText("No intercepted item selected")
	p.showEmptyState()
	p.rebuildList()
}

func (p *interceptPage) removeSelected() {
	if p.selectedKind == "request" {
		p.reqs = removeTxn(p.reqs, p.selectedID)
	} else {
		p.resps = removeTxn(p.resps, p.selectedID)
	}
	next := p.combined()
	p.selectedID = 0
	p.selectedKind = ""
	p.rebuildList()
	if len(next) > 0 {
		p.selectItem(next[0])
	} else {
		p.clearSelection()
	}
}

func removeTxn(list []domain.HTTPTransactionDTO, id int64) []domain.HTTPTransactionDTO {
	out := list[:0]
	for _, t := range list {
		if t.Index != id {
			out = append(out, t)
		}
	}
	return out
}

func (p *interceptPage) forward() {
	if p.selectedID == 0 {
		return
	}
	id := p.selectedID
	if p.selectedKind == "request" {
		p.app.ForwardRequest(id, p.editReq)
	} else {
		p.app.ForwardResponse(id, p.editResp)
	}
	p.removeSelected()
}

func (p *interceptPage) drop() {
	if p.selectedID == 0 {
		return
	}
	id := p.selectedID
	if p.selectedKind == "request" {
		p.app.DropRequest(id)
	} else {
		p.app.DropResponse(id)
	}
	p.removeSelected()
}

func (p *interceptPage) forwardAndInterceptResponse() {
	if p.selectedID == 0 || p.selectedKind != "request" {
		return
	}
	p.app.ForwardAndInterceptResponse(p.selectedID, p.editReq)
	p.removeSelected()
}
