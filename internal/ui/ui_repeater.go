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
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/jigarvarma2k20/netrax/internal/core/domain"
)

type repeaterPage struct {
	ui   *NetraXUI
	app  *backend.App
	root *fyne.Container
	tabs *container.DocTabs

	byItem         map[*container.TabItem]*repeaterTab
	current        *repeaterTab
	started        bool
	suppressDelete bool
}

type repeaterTab struct {
	page      *repeaterPage
	id        int64
	name      string
	req       domain.HTTPRequestDTO
	resp      *domain.HTTPResponseDTO
	reqPanel  *requestPanel
	respPanel *responsePanel
	item      *container.TabItem
	sendBtn   *toneButton
	statusLbl *widget.Label
	saveTimer *time.Timer
	loading   bool
}

func newRepeaterPage(ui *NetraXUI) *repeaterPage {
	p := &repeaterPage{
		ui:     ui,
		app:    ui.app,
		byItem: map[*container.TabItem]*repeaterTab{},
	}
	p.tabs = container.NewDocTabs()
	p.tabs.CreateTab = func() *container.TabItem {
		tab := p.createTab("", nilRequest(), nil)
		if id, err := p.app.SaveRepeater(tab.name, tab.req, nil); err == nil {
			tab.id = id
		}
		return tab.item
	}
	p.tabs.OnSelected = func(item *container.TabItem) {
		if tab, ok := p.byItem[item]; ok {
			p.current = tab
		}
	}
	p.tabs.OnClosed = func(item *container.TabItem) {
		tab, ok := p.byItem[item]
		if !ok {
			return
		}
		delete(p.byItem, item)
		if p.current == tab {
			p.current = nil
		}
		if tab.id != 0 && !p.suppressDelete {
			go p.app.DeleteRepeater(tab.id)
		}
	}
	p.root = container.NewStack(p.tabs)
	return p
}

func (p *repeaterPage) object() fyne.CanvasObject { return p.root }

func (p *repeaterPage) OnShow() {
	if p.started {
		return
	}
	p.started = true
	go func() {
		list, err := p.app.GetRepeaters()
		uiDo(func() {
			if err == nil {
				for _, r := range list {
					if p.hasTabID(r.ID) {
						continue
					}
					resp := r.Response
					tab := p.createTab(r.Name, r.Request, resp)
					tab.id = r.ID
					p.tabs.Append(tab.item)
				}
			}
			if len(p.tabs.Items) == 0 {
				tab := p.createTab("", nilRequest(), nil)
				if id, saveErr := p.app.SaveRepeater(tab.name, tab.req, nil); saveErr == nil {
					tab.id = id
				}
				p.tabs.Append(tab.item)
			}
			if len(p.tabs.Items) > 0 {
				p.tabs.SelectIndex(0)
			}
		})
	}()
}

func (p *repeaterPage) OnRefresh() {
	if len(p.tabs.Items) == 0 {
		p.started = false
		p.OnShow()
	}
}

func (p *repeaterPage) Reload() {
	p.suppressDelete = true
	for _, item := range append([]*container.TabItem{}, p.tabs.Items...) {
		p.tabs.Remove(item)
	}
	p.suppressDelete = false
	p.byItem = map[*container.TabItem]*repeaterTab{}
	p.current = nil
	p.started = false
	if !p.root.Visible() {
		return
	}
	p.OnShow()
}

func nilRequest() domain.HTTPRequestDTO {
	return domain.HTTPRequestDTO{
		Method: "GET",
		URL:    "https://example.com",
		Proto:  "HTTP/1.1",
		Header: `{"Accept":["*/*"],"User-Agent":["NetraX/1.0"]}`,
	}
}

func (p *repeaterPage) createTab(name string, req domain.HTTPRequestDTO, resp *domain.HTTPResponseDTO) *repeaterTab {
	if name == "" {
		name = fmt.Sprintf("Tab %d", len(p.tabs.Items)+1)
	}
	tab := &repeaterTab{
		page: p,
		name: name,
		req:  req,
		resp: resp,
	}

	tab.reqPanel = newRequestPanel(true)
	tab.reqPanel.onChange = func(dto domain.HTTPRequestDTO) {
		tab.req = dto
		tab.scheduleSave()
	}
	tab.respPanel = newResponsePanel(true)
	tab.respPanel.onChange = func(dto domain.HTTPResponseDTO) {
		tab.resp = &dto
		tab.scheduleSave()
	}

	tab.sendBtn = newToneButton("Send", accent(), buttonFilled, func() { tab.send() })
	renameBtn := newToneButton("Rename", nColor(theme.ColorNamePlaceHolder), buttonOutlined, func() {
		showPrompt("Rename Tab", tab.name, func(newName string) {
			if newName == "" {
				return
			}
			tab.name = newName
			tab.item.Text = newName
			p.tabs.Refresh()
			go tab.persist()
		})
	})
	tab.statusLbl = dimLabel("")

	toolbar := container.NewBorder(nil, nil,
		container.NewHBox(
			container.NewGridWrap(fyne.NewSize(92, 38), tab.sendBtn),
			container.NewGridWrap(fyne.NewSize(92, 38), renameBtn),
		),
		tab.statusLbl,
	)
	toolBg := newThemeRect(theme.ColorNameMenuBackground)
	toolbar = container.NewStack(toolBg, container.NewPadded(toolbar))

	split := container.NewHSplit(tab.reqPanel.object(), tab.respPanel.object())
	split.SetOffset(0.5)
	content := container.NewBorder(toolbar, nil, nil, nil, split)
	tab.item = container.NewTabItem(name, content)
	p.byItem[tab.item] = tab

	tab.reqPanel.SetDTO(req)
	if resp != nil {
		tab.respPanel.SetDTO(resp)
	}

	if len(p.tabs.Items) == 0 {
		p.current = tab
	}

	return tab
}

func (p *repeaterPage) addFromTransaction(txn domain.HTTPTransactionDTO) {
	req := txn.Request
	name := fmt.Sprintf("History #%d", txn.Index)
	var resp *domain.HTTPResponseDTO
	if txn.Response.StatusCode != 0 {
		r := txn.Response
		resp = &r
	}
	id, err := p.app.SaveRepeater(name, req, resp)
	if !p.started {
		p.OnShow()
		return
	}
	tab := p.createTab(name, req, resp)
	if err == nil {
		tab.id = id
	}
	uiDo(func() {
		p.tabs.Append(tab.item)
		p.tabs.SelectIndex(itemIndex(p.tabs, tab.item))
		p.current = tab
	})
}

func (p *repeaterPage) hasTabID(id int64) bool {
	for _, tab := range p.byItem {
		if tab.id == id {
			return true
		}
	}
	return false
}

func itemIndex(tabs *container.DocTabs, item *container.TabItem) int {
	for i, it := range tabs.Items {
		if it == item {
			return i
		}
	}
	return 0
}

func (t *repeaterTab) scheduleSave() {
	if t.saveTimer != nil {
		t.saveTimer.Stop()
	}
	t.saveTimer = time.AfterFunc(2*time.Second, func() {
		t.persist()
	})
}

func (t *repeaterTab) persist() {
	if t.id == 0 {
		return
	}
	_ = t.page.app.UpdateRepeater(t.id, t.name, t.req, t.resp)
}

func (t *repeaterTab) send() {
	if t.loading {
		return
	}
	t.loading = true
	t.sendBtn.SetDisabled(true)
	t.statusLbl.SetText("Sending...")
	t.persist()

	go func() {
		result, err := t.page.app.ExecuteRequest(t.req)
		uiDo(func() {
			t.loading = false
			t.sendBtn.SetDisabled(false)
			if err != nil {
				t.statusLbl.SetText("Error: " + err.Error())
				return
			}
			resp := result.Response
			t.resp = &resp
			t.respPanel.lastSig = ""
			t.respPanel.SetDTO(&resp)
			t.statusLbl.SetText(fmt.Sprintf("%d · %s", resp.StatusCode, formatBytes(int64(resp.ContentLength))))
			go t.persist()
		})
	}()
}

func (p *repeaterPage) deleteTab(id int64) {
	for item, tab := range p.byItem {
		if tab.id == id {
			p.tabs.Remove(item)
			delete(p.byItem, item)
			if p.current == tab {
				p.current = nil
			}
			return
		}
	}
}
