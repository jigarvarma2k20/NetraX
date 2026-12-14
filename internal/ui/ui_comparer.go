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
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/jigarvarma2k20/netrax/internal/core/domain"
)

type diffLine struct {
	kind string
	a    string
	b    string
	numA int
	numB int
}

type comparerPage struct {
	ui   *NetraXUI
	app  *backend.App
	root *fyne.Container

	idA *widget.Entry
	idB *widget.Entry

	dataA *domain.HTTPTransactionDTO
	dataB *domain.HTTPTransactionDTO

	viewType string
	diffBox  *fyne.Container
	statsLbl *widget.Label
	holder   *fyne.Container

	selA int64
	selB int64
}

func newComparerPage(ui *NetraXUI) *comparerPage {
	p := &comparerPage{ui: ui, app: ui.app, viewType: "request"}

	p.idA = widget.NewEntry()
	p.idA.SetPlaceHolder("Request ID")
	p.idB = widget.NewEntry()
	p.idB.SetPlaceHolder("Request ID")

	loadA := newToneButton("Load", accent(), buttonOutlined, func() { p.load("a") })
	loadB := newToneButton("Load", successColor(), buttonOutlined, func() { p.load("b") })

	p.idA.OnSubmitted = func(string) { p.load("a") }
	p.idB.OnSubmitted = func(string) { p.load("b") }

	p.diffBox = container.NewVBox()
	p.holder = container.NewStack()
	p.showEmpty()

	viewGroup := widget.NewRadioGroup([]string{"request", "response"}, func(v string) {
		p.viewType = v
		p.render()
	})
	viewGroup.Horizontal = true
	viewGroup.SetSelected("request")

	p.statsLbl = dimLabel("")

	labelA := widget.NewLabel("A")
	labelA.Importance = widget.HighImportance
	labelA.TextStyle = fyne.TextStyle{Bold: true}
	labelB := widget.NewLabel("B")
	labelB.Importance = widget.SuccessImportance
	labelB.TextStyle = fyne.TextStyle{Bold: true}

	toolbar := container.NewBorder(nil, nil,
		container.NewHBox(
			labelA, container.NewGridWrap(fyne.NewSize(150, 40), p.idA), loadA,
			labelB, container.NewGridWrap(fyne.NewSize(150, 40), p.idB), loadB,
			widget.NewSeparator(), viewGroup,
		),
		p.statsLbl,
	)

	p.root = container.NewBorder(
		container.NewVBox(
			headerPad(newPageHeader("Comparer", "Compare two captured HTTP messages line by line.")),
			hpad(toolbar),
			widget.NewSeparator(),
		),
		nil, nil, nil,
		pagePad(p.holder),
	)
	return p
}

func (p *comparerPage) object() fyne.CanvasObject { return p.root }
func (p *comparerPage) OnShow()                   {}

func (p *comparerPage) OnRefresh() {
	if p.dataA != nil || p.dataB != nil {
		p.render()
	}
}

func (p *comparerPage) Reload() {
	p.dataA = nil
	p.dataB = nil
	p.selA = 0
	p.selB = 0
	p.idA.SetText("")
	p.idB.SetText("")
	p.statsLbl.SetText("")
	p.showEmpty()
}

func (p *comparerPage) showEmpty() {
	p.holder.Objects = []fyne.CanvasObject{container.NewCenter(container.NewVBox(
		widget.NewLabelWithStyle("HTTP Comparer", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		dimLabel("Load two requests by their ID from history to compare them side by side."),
	))}
	p.holder.Refresh()
}

func (p *comparerPage) pushSelection(id int64) {
	switch {
	case p.selA == 0 || p.selA == id:
		p.selA = id
		p.idA.SetText(fmt.Sprintf("%d", id))
		p.load("a")
	case p.selB == 0 || p.selB == id:
		p.selB = id
		p.idB.SetText(fmt.Sprintf("%d", id))
		p.load("b")
	default:
		p.selA, p.selB = p.selB, id
		p.idA.SetText(fmt.Sprintf("%d", p.selA))
		p.idB.SetText(fmt.Sprintf("%d", id))
		p.load("a")
		p.load("b")
	}
}

func (p *comparerPage) load(slot string) {
	entry := p.idA
	if slot == "b" {
		entry = p.idB
	}
	var id int64
	fmt.Sscanf(strings.TrimSpace(entry.Text), "%d", &id)
	if id <= 0 {
		return
	}
	go func() {
		txn, err := p.app.GetRequestByID(id, false)
		if err != nil || txn == nil {
			return
		}
		uiDo(func() {
			if slot == "a" {
				p.dataA = txn
				p.selA = id
			} else {
				p.dataB = txn
				p.selB = id
			}
			p.render()
		})
	}()
}

func (p *comparerPage) render() {
	if p.dataA == nil && p.dataB == nil {
		p.showEmpty()
		return
	}
	textA := p.formatMessage(p.dataA)
	textB := p.formatMessage(p.dataB)
	diff := computeDiff(textA, textB)

	added, removed, modified := 0, 0, 0
	rows := container.NewVBox()
	for _, d := range diff {
		if len(rows.Objects) > 4000 {
			rows.Add(dimLabel("Diff truncated for performance."))
			break
		}
		switch d.kind {
		case "added":
			added++
		case "removed":
			removed++
		case "modified":
			modified++
		}
		rows.Add(p.diffRow(d))
	}
	p.statsLbl.SetText(fmt.Sprintf("+%d  -%d  ~%d", added, removed, modified))

	headerA := fmt.Sprintf("A  %s", p.summary(p.dataA))
	headerB := fmt.Sprintf("B  %s", p.summary(p.dataB))
	hdr := container.NewGridWithColumns(2,
		container.NewPadded(titleLabel(headerA)),
		container.NewPadded(titleLabel(headerB)),
	)

	p.diffBox = rows
	body := container.NewBorder(hdr, nil, nil, nil, container.NewVScroll(container.NewPadded(rows)))
	p.holder.Objects = []fyne.CanvasObject{body}
	p.holder.Refresh()
}

func (p *comparerPage) summary(txn *domain.HTTPTransactionDTO) string {
	if txn == nil {
		return "Not loaded"
	}
	if p.viewType == "request" {
		return fmt.Sprintf("#%d · %s %s", txn.Index, txn.Request.Method, compactURL(txn.Request.URL))
	}
	return fmt.Sprintf("#%d · %d %s", txn.Index, txn.Response.StatusCode, txn.Response.Status)
}

func (p *comparerPage) formatMessage(txn *domain.HTTPTransactionDTO) string {
	if txn == nil {
		return ""
	}
	if p.viewType == "request" {
		return fmt.Sprintf("%s %s %s\n%s\n\n%s", txn.Request.Method, txn.Request.URL, defaultProto(txn.Request.Proto),
			formatHeaders(parseHeaders(txn.Request.Header)), safeBody(txn.Request.Body))
	}
	return fmt.Sprintf("%s %d %s\n%s\n\n%s", defaultProto(txn.Response.Proto), txn.Response.StatusCode, txn.Response.Status,
		formatHeaders(parseHeaders(txn.Response.Header)), safeBody(txn.Response.Body))
}

func safeBody(body string) string {
	if body == "" {
		return ""
	}
	noisy := 0
	for i := 0; i < len(body) && i < 2048; i++ {
		b := body[i]
		if b < 32 && b != '\n' && b != '\r' && b != '\t' {
			noisy++
		}
	}
	if noisy > 100 {
		return "[binary payload omitted]"
	}
	return body
}

func (p *comparerPage) diffRow(d diffLine) fyne.CanvasObject {
	makeCell := func(num int, text string, importance widget.Importance, hidden bool) fyne.CanvasObject {
		if hidden {
			return container.NewPadded(widget.NewLabel(""))
		}
		lbl := widget.NewLabel(fmt.Sprintf("%5d | %s", num, text))
		lbl.TextStyle = fyne.TextStyle{Monospace: true}
		lbl.Importance = importance
		lbl.Wrapping = fyne.TextWrapWord
		return container.NewPadded(lbl)
	}

	aNum, bNum := d.numA, d.numB
	impA := widget.MediumImportance
	impB := widget.MediumImportance
	hideA, hideB := false, false
	switch d.kind {
	case "added":
		impB = widget.SuccessImportance
		hideA = true
	case "removed":
		impA = widget.DangerImportance
		hideB = true
	case "modified":
		impA = widget.WarningImportance
		impB = widget.WarningImportance
	}

	row := container.NewGridWithColumns(2,
		makeCell(aNum, d.a, impA, hideA),
		makeCell(bNum, d.b, impB, hideB),
	)
	return row
}

func (d diffLine) lineNumberA() int {
	if d.a == "" && d.kind == "added" {
		return 0
	}
	return 0
}

func (d diffLine) lineNumberB() int { return 0 }

func computeDiff(a, b string) []diffLine {
	linesA := strings.Split(a, "\n")
	linesB := strings.Split(b, "\n")
	maxLen := len(linesA)
	if len(linesB) > maxLen {
		maxLen = len(linesB)
	}
	result := make([]diffLine, 0, maxLen)
	for i := 0; i < maxLen; i++ {
		var la, lb string
		hasA := i < len(linesA)
		hasB := i < len(linesB)
		if hasA {
			la = linesA[i]
		}
		if hasB {
			lb = linesB[i]
		}
		switch {
		case !hasA:
			result = append(result, diffLine{kind: "added", b: lb, numB: i + 1})
		case !hasB:
			result = append(result, diffLine{kind: "removed", a: la, numA: i + 1})
		case la == lb:
			result = append(result, diffLine{kind: "equal", a: la, b: lb, numA: i + 1, numB: i + 1})
		default:
			result = append(result, diffLine{kind: "modified", a: la, b: lb, numA: i + 1, numB: i + 1})
		}
	}
	return result
}
