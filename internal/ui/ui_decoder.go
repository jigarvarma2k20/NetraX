// This file is part of NetraX.
// Repository: https://github.com/jigarvarma2k20/NetraX
//
// Copyright (c) 2026 NetraX Contributors
//
// SPDX-License-Identifier: GPL-3.0

package ui

import (
	"encoding/base64"
	"fmt"
	backend "github.com/jigarvarma2k20/netrax/internal/app"
	"net/url"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type decoderPage struct {
	ui   *NetraXUI
	app  *backend.App
	root *fyne.Container

	mode   string
	method string

	input    *widget.Entry
	output   *widget.Label
	modeBtns map[string]*toneButton
}

func newDecoderPage(ui *NetraXUI) *decoderPage {
	p := &decoderPage{ui: ui, app: ui.app, mode: "Encode", method: "Base64"}

	p.input = widget.NewMultiLineEntry()
	p.input.SetPlaceHolder("Enter text to process...")
	p.input.TextStyle = fyne.TextStyle{Monospace: true}
	p.input.Wrapping = fyne.TextWrapOff

	p.output = widget.NewLabel("")
	p.output.TextStyle = fyne.TextStyle{Monospace: true}
	p.output.Wrapping = fyne.TextWrapWord
	p.output.Selectable = true

	encodeBtn := newToneButton("Encode", accent(), buttonFilled, func() { p.setMode("Encode") })
	decodeBtn := newToneButton("Decode", accent(), buttonOutlined, func() { p.setMode("Decode") })
	p.modeBtns = map[string]*toneButton{"Encode": encodeBtn, "Decode": decodeBtn}
	modeGroup := container.NewHBox(encodeBtn, decodeBtn)

	methodSelect := widget.NewSelect([]string{"Base64", "URL", "Hex", "Binary"}, func(v string) {
		p.method = v
	})
	methodSelect.SetSelected("Base64")

	executeBtn := newToneButton("Execute", accent(), buttonFilled, func() {
		result, err := p.compute()
		if err != nil {
			p.output.SetText("Error: " + err.Error())
			p.output.Importance = widget.DangerImportance
		} else {
			p.output.SetText(result)
			p.output.Importance = widget.SuccessImportance
		}
	})

	toolbar := container.NewHBox(modeGroup, widget.NewSeparator(), methodSelect, spacer(), executeBtn)

	clearBtn := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() { p.input.SetText("") })
	clearBtn.Importance = widget.LowImportance
	inputCopy := widget.NewButtonWithIcon("", theme.ContentCopyIcon(), func() { copyText(p.input.Text) })
	inputCopy.Importance = widget.LowImportance
	outputCopy := widget.NewButtonWithIcon("", theme.ContentCopyIcon(), func() { copyText(p.output.Text) })
	outputCopy.Importance = widget.LowImportance

	inputCard := panelCard("Input", "", container.NewBorder(
		container.NewHBox(clearBtn, inputCopy), nil, nil, nil,
		p.input,
	))
	outputCard := panelCard("Output", "", container.NewBorder(
		container.NewHBox(outputCopy), nil, nil, nil,
		container.NewVScroll(container.NewPadded(p.output)),
	))

	split := container.NewHSplit(inputCard, outputCard)
	split.SetOffset(0.5)

	p.root = container.NewBorder(container.NewVBox(
		headerPad(newPageHeader("Decoder", "Encode and decode Base64, URL, Hex and binary payloads.")),
		hpad(toolbar),
		widget.NewSeparator(),
	),
		nil, nil, nil,
		pagePad(split),
	)
	return p
}

func (p *decoderPage) object() fyne.CanvasObject { return p.root }
func (p *decoderPage) OnShow()                   {}
func (p *decoderPage) OnRefresh()                {}

func (p *decoderPage) setMode(mode string) {
	p.mode = mode
	for name, btn := range p.modeBtns {
		if name == mode {
			btn.SetVariant(buttonFilled)
			btn.SetTone(accent())
		} else {
			btn.SetVariant(buttonOutlined)
			btn.SetTone(accent())
		}
	}
}

func (p *decoderPage) compute() (string, error) {
	input := p.input.Text
	if p.mode == "Encode" {
		switch p.method {
		case "Base64":
			return base64.StdEncoding.EncodeToString([]byte(input)), nil
		case "URL":
			return strings.ReplaceAll(url.QueryEscape(input), "+", "%20"), nil
		case "Hex":
			var b strings.Builder
			for i := 0; i < len(input); i++ {
				fmt.Fprintf(&b, "%02x", input[i])
			}
			return b.String(), nil
		case "Binary":
			parts := make([]string, 0, len(input))
			for i := 0; i < len(input); i++ {
				parts = append(parts, fmt.Sprintf("%08b", input[i]))
			}
			return strings.Join(parts, " "), nil
		}
		return "", fmt.Errorf("unknown method %s", p.method)
	}

	switch p.method {
	case "Base64":
		data, err := base64.StdEncoding.DecodeString(strings.TrimSpace(input))
		if err != nil {
			return "", err
		}
		return string(data), nil
	case "URL":
		return url.QueryUnescape(input)
	case "Hex":
		hex := strings.Join(strings.Fields(input), "")
		if len(hex)%2 != 0 {
			return "", fmt.Errorf("invalid hex length")
		}
		var b strings.Builder
		for i := 0; i < len(hex); i += 2 {
			v, err := strconv.ParseUint(hex[i:i+2], 16, 8)
			if err != nil {
				return "", err
			}
			b.WriteByte(byte(v))
		}
		return b.String(), nil
	case "Binary":
		fields := strings.Fields(input)
		var b strings.Builder
		for _, f := range fields {
			v, err := strconv.ParseUint(f, 2, 8)
			if err != nil {
				return "", err
			}
			b.WriteByte(byte(v))
		}
		return b.String(), nil
	}
	return "", fmt.Errorf("unknown method %s", p.method)
}
