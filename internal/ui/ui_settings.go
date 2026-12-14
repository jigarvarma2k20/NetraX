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
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/jigarvarma2k20/netrax/internal/config"
	"github.com/jigarvarma2k20/netrax/internal/core/ports"
)

type settingsPage struct {
	ui   *NetraXUI
	app  *backend.App
	root *fyne.Container

	bindingsBox *fyne.Container
	rows        []*bindingRow
	addBtn      *toneButton
	saveBtn     *toneButton
	statusLbl   *widget.Label
	caStatusLbl *widget.Label
	caPathLbl   *widget.Label

	checkTimer *time.Timer
	loading    bool
}

type bindingRow struct {
	page    *settingsPage
	address *widget.Entry
	port    *widget.Entry
	status  *widget.Label
	remove  *toneButton
	box     *fyne.Container
}

func newSettingsPage(ui *NetraXUI) *settingsPage {
	p := &settingsPage{ui: ui, app: ui.app}
	p.bindingsBox = container.NewVBox()
	p.statusLbl = dimLabel("")
	p.caStatusLbl = widget.NewLabel("Checking...")
	p.caPathLbl = dimLabel("")

	p.addBtn = newToneButton("+ Add Binding", accent(), buttonOutlined, func() {
		p.addRow(ports.ProxyBinding{Address: "127.0.0.1", Port: 8080})
		p.renderRows()
		p.scheduleCheck()
	})

	p.saveBtn = newToneButton("Save Settings", accent(), buttonFilled, func() { p.save() })

	addRowBar := container.NewBorder(nil, nil,
		dimLabel("Add multiple address:port listeners. Use 0.0.0.0 to listen on all interfaces."),
		p.addBtn,
	)

	saveBar := container.NewBorder(nil, nil, p.statusLbl, p.saveBtn)

	bindingsCard := panelCard("Proxy Bindings", "", container.NewVBox(
		p.bindingsBox,
		addRowBar,
		widget.NewSeparator(),
		saveBar,
	))

	regenBtn := newToneButton("Regenerate CA", dangerColor(), buttonOutlined, func() {
		showConfirm("Regenerate Root Certificate?", "Generating a new CA will instantly break trust for any clients that installed the old certificate. You will have to export and install the new certificate again.", "Yes, Regenerate", func() {
			go func() {
				if err := p.app.RegenerateCA(); err != nil {
					showError("CA regeneration failed", err)
					return
				}
				p.load()
			}()
		})
	})

	exportBtn := newToneButton("Export Cert", accent(), buttonOutlined, func() {
		go func() {
			if err := p.app.ExportCACertificate(); err != nil {
				showError("Certificate export failed", err)
			}
		}()
	})

	caCard := panelCard("CA Certificate Management", "", container.NewVBox(
		container.NewVBox(
			titleLabel("Current Root Certificate"),
			p.caStatusLbl,
			p.caPathLbl,
		),
		widget.NewSeparator(),
		container.NewHBox(regenBtn, exportBtn),
		dimLabel("Regenerating the CA will break trust for any apps or browsers that have installed the current certificate."),
	))

	body := container.NewVBox(bindingsCard, caCard)
	p.root = container.NewBorder(
		container.NewVBox(
			headerPad(newPageHeader("Settings", "Configure proxy bindings and manage the CA certificate.")),
			widget.NewSeparator(),
		),
		nil, nil, nil,
		vscroll(pagePad(body)),
	)

	p.load()
	return p
}

func (p *settingsPage) object() fyne.CanvasObject { return p.root }
func (p *settingsPage) OnShow()                   { p.load() }
func (p *settingsPage) OnRefresh()                { p.load() }

func (p *settingsPage) load() {
	p.loading = true
	settings := p.app.GetSettings()
	bindings := settings.ProxyBindings
	if len(bindings) == 0 {
		bindings = []ports.ProxyBinding{{Address: settings.ProxyAddr, Port: settings.ProxyPort}}
	}
	uiDo(func() {
		p.rows = nil
		for _, b := range bindings {
			if b.Address == "" {
				b.Address = "127.0.0.1"
			}
			if b.Port == 0 {
				b.Port = 8080
			}
			p.addRow(b)
		}
		p.renderRows()

		ca := p.app.GetCAInfo()
		if ca.Exists {
			p.caStatusLbl.SetText("Installed and actively used")
			p.caStatusLbl.Importance = widget.SuccessImportance
			p.caPathLbl.SetText(ca.Path)
		} else {
			p.caStatusLbl.SetText("Certificate missing or inaccessible: " + ca.ErrorMsg)
			p.caStatusLbl.Importance = widget.DangerImportance
			p.caPathLbl.SetText(ca.Path)
		}
		p.loading = false
		p.scheduleCheck()
	})
}

func (p *settingsPage) addRow(binding ports.ProxyBinding) {
	row := &bindingRow{page: p}
	row.address = widget.NewEntry()
	row.address.SetText(binding.Address)
	row.port = widget.NewEntry()
	row.port.SetText(strconv.Itoa(binding.Port))
	row.status = dimLabel("unknown")

	row.address.OnChanged = func(string) { p.scheduleCheck() }
	row.port.OnChanged = func(string) { p.scheduleCheck() }

	row.remove = newToneButton("Remove", dangerColor(), buttonOutlined, func() {
		p.removeRow(row)
	})

	addressField := widget.NewForm(widget.NewFormItem("Bind Address", row.address))
	portField := widget.NewForm(widget.NewFormItem("Listening Port", container.NewGridWrap(fyne.NewSize(180, 40), row.port)))
	row.box = container.NewBorder(nil, nil,
		nil,
		container.NewHBox(portField, row.remove, row.status),
		addressField,
	)
	p.rows = append(p.rows, row)
}

func (p *settingsPage) removeRow(row *bindingRow) {
	if len(p.rows) <= 1 {
		return
	}
	out := p.rows[:0]
	for _, r := range p.rows {
		if r != row {
			out = append(out, r)
		}
	}
	p.rows = out
	p.renderRows()
	p.scheduleCheck()
}

func (p *settingsPage) renderRows() {
	p.bindingsBox.Objects = nil
	for _, row := range p.rows {
		p.bindingsBox.Add(row.box)
	}
	if len(p.rows) <= 1 {
		for _, row := range p.rows {
			row.remove.Hide()
		}
	} else {
		for _, row := range p.rows {
			row.remove.Show()
			row.remove.SetDisabled(false)
		}
	}
	p.bindingsBox.Refresh()
}

func (p *settingsPage) collect() ([]ports.ProxyBinding, bool) {
	bindings := make([]ports.ProxyBinding, 0, len(p.rows))
	valid := true
	seen := map[string]bool{}
	for _, row := range p.rows {
		addr := strings.TrimSpace(row.address.Text)
		port, err := strconv.Atoi(strings.TrimSpace(row.port.Text))
		if addr == "" || err != nil || port < 1 || port > 65535 {
			valid = false
			row.status.SetText("invalid")
			row.status.Importance = widget.DangerImportance
			continue
		}
		key := fmt.Sprintf("%s:%d", addr, port)
		if seen[key] {
			valid = false
			row.status.SetText("duplicate")
			row.status.Importance = widget.DangerImportance
			continue
		}
		seen[key] = true
		bindings = append(bindings, ports.ProxyBinding{Address: addr, Port: port})
	}
	return bindings, valid
}

func (p *settingsPage) scheduleCheck() {
	if p.loading {
		return
	}
	if p.checkTimer != nil {
		p.checkTimer.Stop()
	}
	p.checkTimer = time.AfterFunc(300*time.Millisecond, func() {
		uiDo(func() { p.checkAvailability() })
	})
}

func (p *settingsPage) checkAvailability() {
	bindings, valid := p.collect()
	if !valid {
		p.statusLbl.SetText("Fix invalid binding values to save settings.")
		return
	}
	go func() {
		results := p.app.CheckProxyBindingsAvailability(bindings)
		uiDo(func() {
			for _, res := range results {
				key := fmt.Sprintf("%s:%d", res.Address, res.Port)
				for _, row := range p.rows {
					addr := strings.TrimSpace(row.address.Text)
					port, _ := strconv.Atoi(strings.TrimSpace(row.port.Text))
					if fmt.Sprintf("%s:%d", addr, port) != key {
						continue
					}
					if res.Available {
						row.status.SetText("available")
						row.status.Importance = widget.SuccessImportance
					} else {
						row.status.SetText("unavailable")
						row.status.Importance = widget.DangerImportance
					}
					row.status.Refresh()
				}
			}
		})
	}()
}

func (p *settingsPage) save() {
	bindings, valid := p.collect()
	if !valid || len(bindings) == 0 {
		p.statusLbl.SetText("Cannot save: fix invalid bindings first.")
		p.statusLbl.Importance = widget.DangerImportance
		return
	}
	primary := bindings[0]
	settings := config.Settings{
		ProxyAddr:     primary.Address,
		ProxyPort:     primary.Port,
		ProxyBindings: bindings,
	}
	p.statusLbl.SetText("Saving...")
	p.statusLbl.Importance = widget.MediumImportance
	go func() {
		err := p.app.SaveSettings(settings)
		uiDo(func() {
			if err != nil {
				p.statusLbl.SetText("Save failed: " + err.Error())
				p.statusLbl.Importance = widget.DangerImportance
				return
			}
			p.statusLbl.SetText("Saved & Restarted")
			p.statusLbl.Importance = widget.SuccessImportance
		})
	}()
}
