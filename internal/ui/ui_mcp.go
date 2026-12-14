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
)

type mcpPage struct {
	ui   *NetraXUI
	app  *backend.App
	root *fyne.Container

	address *widget.Entry
	port    *widget.Entry
	status  *widget.Label
	toggle  *toneButton
	config  *widget.Label
	running bool
	started bool
	busy    bool
}

func newMCPPage(ui *NetraXUI) *mcpPage {
	p := &mcpPage{ui: ui, app: ui.app}

	p.address = widget.NewEntry()
	p.address.SetText("127.0.0.1")
	p.port = widget.NewEntry()
	p.port.SetText("8085")
	p.address.OnChanged = func(string) { p.updateConfig() }
	p.port.OnChanged = func(string) { p.updateConfig() }

	p.status = widget.NewLabel("STOPPED")
	p.status.Importance = widget.LowImportance

	p.toggle = newToneButton("Start Server", accent(), buttonFilled, func() { p.toggleServer() })

	p.config = widget.NewLabel("")
	p.config.TextStyle = fyne.TextStyle{Monospace: true}
	p.config.Selectable = true

	p.updateConfig()

	statusRow := container.NewBorder(nil, nil,
		container.NewHBox(titleLabel("Model Context Protocol"), p.status),
		nil,
	)
	desc := wrappedLabel("Expose NetraX's captured traffic to AI agents like Claude to automate debugging.")

	inputs := container.NewBorder(nil, nil,
		nil,
		p.toggle,
		container.NewGridWithColumns(2,
			widget.NewForm(
				widget.NewFormItem("MCP Host Address", p.address),
			),
			widget.NewForm(
				widget.NewFormItem("MCP SSE Port", p.port),
			),
		),
	)

	serverCard := panelCard("", "", container.NewVBox(statusRow, desc, widget.NewSeparator(), inputs))

	copyBtn := newToneButton("Copy Configuration", accent(), buttonOutlined, func() {
		copyText(p.config.Text)
	})
	configCard := panelCard("How to connect", "",
		container.NewVBox(
			dimLabel("1. Start the MCP server using the button above."),
			dimLabel("2. Add the following configuration to your AI agent config file:"),
			container.NewHBox(spacer(), copyBtn),
			container.NewPadded(p.config),
		),
	)

	body := container.NewVBox(serverCard, configCard)
	p.root = container.NewBorder(
		container.NewVBox(
			headerPad(newPageHeader("MCP Server", "Bridge captured traffic to external AI agents.")),
			widget.NewSeparator(),
		),
		nil, nil, nil,
		vscroll(pagePad(body)),
	)
	return p
}

func (p *mcpPage) object() fyne.CanvasObject { return p.root }

func (p *mcpPage) OnShow() {
	p.refresh()
	if p.started {
		return
	}
	p.started = true
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if !uiAlive() {
				return
			}
			p.refresh()
		}
	}()
}

func (p *mcpPage) OnRefresh() { p.refresh() }

func (p *mcpPage) refresh() {
	running := p.app.GetMCPStatus()
	uiDo(func() {
		p.running = running
		p.sync()
	})
}

func (p *mcpPage) sync() {
	if p.running {
		p.status.SetText("RUNNING")
		p.status.Importance = widget.SuccessImportance
		p.toggle.SetText("Stop Server")
		p.toggle.SetTone(dangerColor())
		p.toggle.SetVariant(buttonOutlined)
		p.address.Disable()
		p.port.Disable()
	} else {
		p.status.SetText("STOPPED")
		p.status.Importance = widget.LowImportance
		p.toggle.SetText("Start Server")
		p.toggle.SetTone(accent())
		p.toggle.SetVariant(buttonFilled)
		p.address.Enable()
		p.port.Enable()
	}
	p.status.Refresh()
	p.toggle.Refresh()
}

func (p *mcpPage) toggleServer() {
	if p.busy {
		return
	}
	p.busy = true
	defer func() { p.busy = false }()

	if p.running {
		if err := p.app.StopMCPServer(); err != nil {
			showError("MCP stop failed", err)
			return
		}
		p.running = false
		p.sync()
		p.updateConfig()
		return
	}

	port, err := strconv.Atoi(strings.TrimSpace(p.port.Text))
	if err != nil || port <= 0 {
		showInfo("Invalid Port", "Please enter a valid MCP SSE port.")
		return
	}
	if err := p.app.StartMCPServer(strings.TrimSpace(p.address.Text), port); err != nil {
		showError("MCP start failed", err)
		return
	}
	p.running = true
	p.sync()
	p.updateConfig()
}

func (p *mcpPage) updateConfig() {
	addr := strings.TrimSpace(p.address.Text)
	port := strings.TrimSpace(p.port.Text)
	p.config.SetText(fmt.Sprintf("\"mcpServers\": {\n  \"netrax\": {\n    \"command\": \"mcp-proxy\",\n    \"args\": [\"http://%s:%s/sse\"]\n  }\n}", addr, port))
}
