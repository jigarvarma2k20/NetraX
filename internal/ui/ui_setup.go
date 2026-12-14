// This file is part of NetraX.
// Repository: https://github.com/jigarvarma2k20/NetraX
//
// Copyright (c) 2026 NetraX Contributors
//
// SPDX-License-Identifier: GPL-3.0

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	backend "github.com/jigarvarma2k20/netrax/internal/app"
)

type setupPage struct {
	ui   *NetraXUI
	app  *backend.App
	root *fyne.Container
}

func newSetupPage(ui *NetraXUI) *setupPage {
	p := &setupPage{ui: ui, app: ui.app}

	desc := wrappedLabel("Configure the local proxy and install the CA certificate so NetraX can inspect HTTPS traffic.")
	desc.Wrapping = fyne.TextWrapWord
	desc.Alignment = fyne.TextAlignCenter
	descBox := container.NewGridWrap(fyne.NewSize(720, 64), container.NewCenter(desc))

	proxyCard := panelCardIcon("1. Setup your proxy", "", theme.ComputerIcon(),
		container.NewVBox(
			wrappedLabel("Route HTTP/HTTPS traffic through the NetraX proxy. By default NetraX binds to 127.0.0.1:8080."),
			wrappedLabel("You can change bindings under Settings."),
		),
	)

	exportBtn := newToneButton("Download Root Certificate", successColor(), buttonSoft, func() {
		go func() {
			if err := p.app.ExportCACertificate(); err != nil {
				showError("Certificate export failed", err)
			}
		}()
	})

	caCard := panelCardIcon("2. Install CA certificate", "", theme.DocumentIcon(),
		container.NewVBox(
			wrappedLabel("To inspect encrypted HTTPS traffic seamlessly, install and trust the NetraX Root Certificate in your browser or system keychain."),
			container.NewGridWithColumns(1, exportBtn),
		),
	)

	warnTitle := titleLabel("Security warning")
	warnTitle.Importance = widget.WarningImportance
	warnBg := canvas.NewRectangle(withAlpha(amber, 0x12))
	warnBg.CornerRadius = 12
	warnBg.StrokeWidth = 1
	warnBg.StrokeColor = withAlpha(amber, 0x40)
	warning := container.NewStack(warnBg, cardPadding(container.NewVBox(
		container.NewHBox(widget.NewIcon(theme.WarningIcon()), warnTitle),
		wrappedLabel("The NetraX Root CA is generated dynamically and securely for your machine. Never share your private keys, and only trust this certificate for local debugging."),
	)))

	heroTitle := widget.NewRichText(
		&widget.TextSegment{Text: "Setup ", Style: widget.RichTextStyle{Inline: true, SizeName: sizeMetricValue, TextStyle: fyne.TextStyle{Bold: true}}},
		&widget.TextSegment{Text: "NetraX", Style: widget.RichTextStyle{Inline: true, SizeName: sizeMetricValue, TextStyle: fyne.TextStyle{Bold: true}, ColorName: theme.ColorNamePrimary}},
	)
	heroIcon := widget.NewIcon(theme.ComputerIcon())
	heroIconBg := canvas.NewRectangle(withAlpha(accent(), 0x1f))
	heroIconBg.CornerRadius = 18
	heroIconBg.StrokeWidth = 2
	heroIconBg.StrokeColor = withAlpha(accent(), 0x55)
	heroIconBox := container.NewStack(heroIconBg, container.NewPadded(heroIcon))
	hero := container.NewVBox(
		container.NewCenter(container.NewGridWrap(fyne.NewSize(72, 72), heroIconBox)),
		vgap(10),
		container.NewCenter(heroTitle),
		vgap(4),
		container.NewCenter(descBox),
	)

	cards := container.NewGridWithColumns(2,
		container.NewPadded(proxyCard),
		container.NewPadded(caCard),
	)

	body := container.NewVBox(
		hero,
		vgap(20),
		cards,
		vgap(8),
		warning,
	)

	p.root = container.NewBorder(nil, nil, nil, nil,
		vscroll(pagePad(body)),
	)
	return p
}

func (p *setupPage) object() fyne.CanvasObject { return p.root }
func (p *setupPage) OnShow()                   {}
func (p *setupPage) OnRefresh()                {}
