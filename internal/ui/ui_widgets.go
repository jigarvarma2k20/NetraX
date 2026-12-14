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
	"regexp"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/jigarvarma2k20/netrax/internal/core/domain"
)

func dimLabel(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Importance = widget.LowImportance
	return l
}

func monoLabel(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.TextStyle = fyne.TextStyle{Monospace: true}
	return l
}

func titleLabel(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.TextStyle = fyne.TextStyle{Bold: true}
	l.SizeName = theme.SizeNameSubHeadingText
	return l
}

func newPageHeader(title, subtitle string) fyne.CanvasObject {
	titleLbl := widget.NewLabel(title)
	titleLbl.TextStyle = fyne.TextStyle{Bold: true}
	titleLbl.SizeName = theme.SizeNameHeadingText
	items := []fyne.CanvasObject{titleLbl}
	if subtitle != "" {
		items = append(items, dimLabel(subtitle))
	}
	return container.NewVBox(items...)
}

func panelCard(title, subtitle string, content fyne.CanvasObject) fyne.CanvasObject {
	return panelCardIcon(title, subtitle, nil, content)
}

func panelCardIcon(title, subtitle string, icon fyne.Resource, content fyne.CanvasObject) fyne.CanvasObject {
	header := container.NewVBox()
	if icon != nil {
		header.Add(container.NewHBox(widget.NewIcon(icon)))
	}
	if title != "" {
		header.Add(titleLabel(title))
	}
	if subtitle != "" {
		sub := dimLabel(subtitle)
		sub.Wrapping = fyne.TextWrapWord
		header.Add(sub)
	}
	if len(header.Objects) > 0 {
		header.Add(widget.NewSeparator())
	}
	bg := newPanelRect(theme.ColorNameMenuBackground, cardBorderColor, 12, 1)
	if len(header.Objects) == 0 {
		return container.NewStack(bg, cardPadding(content))
	}
	return container.NewStack(bg, cardPadding(container.NewBorder(header, nil, nil, nil, content)))
}

func cardPadding(content fyne.CanvasObject) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedLayout(12, 12, 16, 16), content)
}

func editorPad(content fyne.CanvasObject) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedLayout(8, 8, 14, 14), content)
}

func vscroll(content fyne.CanvasObject) *container.Scroll {
	s := container.NewVScroll(content)
	s.Direction = container.ScrollVerticalOnly
	return s
}

func pagePad(content fyne.CanvasObject) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedLayout(14, 14, 18, 18), content)
}

func headerPad(content fyne.CanvasObject) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedLayout(16, 10, 18, 18), content)
}

func hpad(content fyne.CanvasObject) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedLayout(0, 0, 18, 18), content)
}

func wrappedLabel(text string) *widget.Label {
	l := dimLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}

func newSection(title, subtitle string, content fyne.CanvasObject) fyne.CanvasObject {
	return panelCard(title, subtitle, content)
}

func spacer() fyne.CanvasObject {
	return layout.NewSpacer()
}

func copyText(text string) {
	if !uiAlive() || uiClip == nil {
		return
	}
	uiClip.SetContent(text)
}

func newSearchEntry(placeholder string) *widget.Entry {
	e := widget.NewEntry()
	e.SetPlaceHolder(placeholder)
	return e
}

// ---------------------------------------------------------------------------
// Message editor
// ---------------------------------------------------------------------------

type messageEditor struct {
	root     *fyne.Container
	data     string
	editable bool
	onChange func(string)
	lastSet  string

	mode         string
	contentStack *fyne.Container
	tabButtons   map[string]*underlineTab
	barRow       *fyne.Container
	barActions   *fyne.Container

	rawEntry  *widget.Entry
	rawLabel  *widget.Label
	hexGrid   *widget.TextGrid
	renderLbl *widget.Label
	renderBox fyne.CanvasObject

	search       *widget.Entry
	caseSens     bool
	useRegex     bool
	matchLbl     *widget.Label
	matches      [][]int
	matchIdx     int
	searchStatus *widget.Label
}

func newMessageEditor(editable bool, title, placeholder string, onChange func(string)) *messageEditor {
	m := &messageEditor{
		editable: editable,
		onChange: onChange,
		mode:     "Raw",
	}

	m.rawEntry = widget.NewMultiLineEntry()
	m.rawEntry.SetPlaceHolder(placeholder)
	m.rawEntry.Wrapping = fyne.TextWrapWord
	m.rawEntry.TextStyle = fyne.TextStyle{Monospace: true}
	m.rawEntry.OnChanged = func(s string) {
		if m.lastSet == s {
			return
		}
		m.data = s
		if m.onChange != nil {
			m.onChange(s)
		}
		m.updateSearch()
	}
	m.rawEntry.OnCursorChanged = func() { m.updateSearch() }

	m.rawLabel = widget.NewLabel("")
	m.rawLabel.TextStyle = fyne.TextStyle{Monospace: true}
	m.rawLabel.Wrapping = fyne.TextWrapWord
	m.rawLabel.Selectable = true

	m.hexGrid = widget.NewTextGrid()
	m.hexGrid.ShowLineNumbers = true

	m.renderLbl = widget.NewLabel("")
	m.renderLbl.Wrapping = fyne.TextWrapWord
	m.renderLbl.Selectable = true
	renderBg := newThemeRect(theme.ColorNameInputBackground)
	m.renderBox = container.NewStack(renderBg, container.NewVScroll(container.NewPadded(m.renderLbl)))

	m.contentStack = container.NewStack()

	m.tabButtons = map[string]*underlineTab{}
	m.barRow = container.NewHBox()
	if title != "" {
		titleLbl := widget.NewLabel(title)
		titleLbl.TextStyle = fyne.TextStyle{Bold: true}
		titleLbl.SizeName = theme.SizeNameText
		m.barRow.Add(titleLbl)
		m.barRow.Add(hgap(14))
	}
	for _, mode := range []string{"Raw", "Hex", "Render"} {
		mode := mode
		tab := newUnderlineTab(mode, func() { m.setMode(mode) })
		m.tabButtons[mode] = tab
		m.barRow.Add(tab)
	}
	m.barActions = container.NewStack()
	barInner := container.NewBorder(nil, nil, nil, m.barActions, m.barRow)
	tabBg := newThemeRect(theme.ColorNameMenuBackground)
	tabBar := container.NewBorder(nil, nil, nil, nil,
		container.NewStack(tabBg, container.New(layout.NewCustomPaddedLayout(2, 2, 14, 4), barInner)))

	m.search = widget.NewEntry()
	m.search.SetPlaceHolder("Search...")
	m.search.OnChanged = func(string) {
		m.matchIdx = 0
		m.updateSearch()
	}
	m.search.OnSubmitted = func(string) {
		m.jump(1)
	}

	caseBtn := widget.NewButton("Aa", nil)
	caseBtn.Importance = widget.LowImportance
	caseBtn.OnTapped = func() {
		m.caseSens = !m.caseSens
		if m.caseSens {
			caseBtn.Importance = widget.HighImportance
		} else {
			caseBtn.Importance = widget.LowImportance
		}
		caseBtn.Refresh()
		m.updateSearch()
	}

	regexBtn := widget.NewButton(".*", nil)
	regexBtn.Importance = widget.LowImportance
	regexBtn.OnTapped = func() {
		m.useRegex = !m.useRegex
		if m.useRegex {
			regexBtn.Importance = widget.HighImportance
		} else {
			regexBtn.Importance = widget.LowImportance
		}
		regexBtn.Refresh()
		m.updateSearch()
	}

	prevBtn := widget.NewButtonWithIcon("", theme.MoveUpIcon(), func() { m.jump(-1) })
	prevBtn.Importance = widget.LowImportance
	nextBtn := widget.NewButtonWithIcon("", theme.MoveDownIcon(), func() { m.jump(1) })
	nextBtn.Importance = widget.LowImportance
	m.matchLbl = widget.NewLabel("0/0")
	m.matchLbl.TextStyle = fyne.TextStyle{Monospace: true}
	m.matchLbl.Importance = widget.LowImportance
	clearBtn := widget.NewButtonWithIcon("", theme.CancelIcon(), func() { m.search.SetText("") })
	clearBtn.Importance = widget.LowImportance

	searchIcon := widget.NewIcon(theme.SearchIcon())
	searchBar := container.NewBorder(
		nil, nil,
		container.New(layout.NewCustomPaddedLayout(0, 0, 10, 2), searchIcon),
		container.NewHBox(caseBtn, regexBtn, prevBtn, nextBtn, m.matchLbl, clearBtn),
		m.search,
	)
	searchBg := newThemeRect(theme.ColorNameMenuBackground)
	searchBar = container.NewStack(searchBg, container.New(layout.NewCustomPaddedLayout(5, 5, 8, 8), searchBar))

	m.root = container.NewBorder(tabBar, searchBar, nil, nil, m.contentStack)
	m.setMode("Raw")
	return m
}

func (m *messageEditor) object() fyne.CanvasObject {
	return m.root
}

// SetAction places a compact control at the far right of the editor header row.
func (m *messageEditor) SetAction(obj fyne.CanvasObject) {
	if obj == nil || m.barActions == nil {
		return
	}
	m.barActions.Objects = []fyne.CanvasObject{obj}
	m.barActions.Refresh()
}

func (m *messageEditor) setMode(mode string) {
	m.mode = mode
	for name, tab := range m.tabButtons {
		tab.SetActive(name == mode)
	}

	switch mode {
	case "Raw":
		var raw fyne.CanvasObject
		if m.editable {
			raw = m.rawEntry
		} else {
			raw = m.rawLabel
		}
		m.contentStack.Objects = []fyne.CanvasObject{vscroll(editorPad(raw))}
	case "Hex":
		m.hexGrid.SetText(hexDump(m.data))
		m.contentStack.Objects = []fyne.CanvasObject{container.NewVScroll(editorPad(m.hexGrid))}
	case "Render":
		m.renderLbl.SetText(renderBody(m.data))
		m.contentStack.Objects = []fyne.CanvasObject{m.renderBox}
	}
	m.contentStack.Refresh()
}

func (m *messageEditor) SetData(data string) {
	data = normalizeNewlines(data)
	if data == m.data {
		return
	}
	m.data = data
	m.lastSet = data
	if m.rawEntry != nil {
		m.rawEntry.SetText(data)
	}
	if m.rawLabel != nil {
		m.rawLabel.SetText(data)
	}
	if m.hexGrid != nil && m.mode == "Hex" {
		m.hexGrid.SetText(hexDump(data))
	}
	if m.renderLbl != nil && m.mode == "Render" {
		m.renderLbl.SetText(renderBody(data))
	}
	m.updateSearch()
}

func (m *messageEditor) Data() string { return m.data }

func (m *messageEditor) updateSearch() {
	term := m.search.Text
	m.matches = nil
	if term != "" && m.data != "" {
		pattern := regexp.QuoteMeta(term)
		if m.useRegex {
			pattern = term
		}
		flags := ""
		if !m.caseSens {
			flags = "(?i)"
		}
		re, err := regexp.Compile(flags + pattern)
		if err == nil {
			m.matches = re.FindAllStringIndex(m.data, -1)
		}
	}
	if len(m.matches) == 0 {
		m.matchIdx = 0
		m.matchLbl.SetText("0/0")
	} else {
		if m.matchIdx >= len(m.matches) {
			m.matchIdx = 0
		}
		m.matchLbl.SetText(fmt.Sprintf("%d/%d", m.matchIdx+1, len(m.matches)))
	}
	m.matchLbl.Refresh()
}

func (m *messageEditor) jump(dir int) {
	if len(m.matches) == 0 {
		return
	}
	m.matchIdx = (m.matchIdx + dir + len(m.matches)) % len(m.matches)
	m.matchLbl.SetText(fmt.Sprintf("%d/%d", m.matchIdx+1, len(m.matches)))
	if m.editable {
		moveEntryCursorTo(m.rawEntry, m.matches[m.matchIdx][0])
	}
}

func moveEntryCursorTo(entry *widget.Entry, offset int) {
	row, col := entry.CursorRow, entry.CursorColumn
	_ = row
	_ = col
	text := entry.Text
	if offset > len(text) {
		offset = len(text)
	}
	rows := strings.Split(text[:offset], "\n")
	r := len(rows) - 1
	c := len([]rune(rows[r]))
	entry.CursorRow = r
	entry.CursorColumn = c
	entry.Refresh()
}

// renderBody provides a lightweight text representation of a rendered body.
func renderBody(raw string) string {
	_, body := splitMessage(raw)
	if body == "" {
		body = raw
	}
	if strings.TrimSpace(body) == "" {
		return ""
	}
	stripped := stripHTMLTags(body)
	stripped = htmlUnescape(stripped)
	if strings.TrimSpace(stripped) == "" {
		return body
	}
	return stripped
}

func stripHTMLTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch r {
		case '<':
			inTag = true
		case '>':
			inTag = false
		default:
			if !inTag {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

func htmlUnescape(s string) string {
	replacer := strings.NewReplacer(
		"&nbsp;", " ",
		"&amp;", "&",
		"&lt;", "<",
		"&gt;", ">",
		"&quot;", `"`,
		"&#39;", "'",
	)
	return replacer.Replace(s)
}

// ---------------------------------------------------------------------------
// Request / Response panels
// ---------------------------------------------------------------------------

type requestPanel struct {
	root     *fyne.Container
	editor   *messageEditor
	dto      domain.HTTPRequestDTO
	editable bool
	onChange func(domain.HTTPRequestDTO)
	lastSig  string
}

func newRequestPanel(editable bool) *requestPanel {
	p := &requestPanel{editable: editable}
	p.editor = newMessageEditor(editable, "Request", "GET / HTTP/1.1", func(raw string) {
		if !p.editable || p.onChange == nil {
			return
		}
		headerBlock, body := splitMessage(raw)
		lines := strings.Split(headerBlock, "\n")
		firstLine := ""
		if len(lines) > 0 {
			firstLine = lines[0]
		}
		method, url, proto := parseRequestLine(firstLine)
		headers := map[string][]string{}
		if len(lines) > 1 {
			headers = parseHeaderBlockToJSON(strings.Join(lines[1:], "\n"))
		}
		headerJSON, _ := json.Marshal(headers)
		newDTO := p.dto
		newDTO.Method = method
		newDTO.URL = url
		newDTO.Proto = proto
		newDTO.Header = string(headerJSON)
		newDTO.Body = body
		p.lastSig = dtoSignature(newDTO)
		p.onChange(newDTO)
	})

	p.root = container.NewStack(p.editor.object())
	return p
}

func (p *requestPanel) object() fyne.CanvasObject { return p.root }

func (p *requestPanel) SetDTO(dto domain.HTTPRequestDTO) {
	sig := dtoSignature(dto)
	if sig == p.lastSig {
		return
	}
	p.dto = dto
	p.lastSig = sig
	statusLine := dto.Method + " " + dto.URL + " " + defaultProto(dto.Proto)
	raw := statusLine + "\n" + formatHeaders(parseHeaders(dto.Header)) + "\n\n" + dto.Body
	p.editor.SetData(raw)
}

type responsePanel struct {
	root     *fyne.Container
	editor   *messageEditor
	dto      domain.HTTPResponseDTO
	editable bool
	onChange func(domain.HTTPResponseDTO)
	lastSig  string
}

func newResponsePanel(editable bool) *responsePanel {
	p := &responsePanel{editable: editable}
	p.editor = newMessageEditor(editable, "Response", "No response yet", func(raw string) {
		if !p.editable || p.onChange == nil {
			return
		}
		headerBlock, body := splitMessage(raw)
		lines := strings.Split(headerBlock, "\n")
		firstLine := ""
		if len(lines) > 0 {
			firstLine = lines[0]
		}
		proto, statusCode, statusText := parseResponseLine(firstLine)
		headers := map[string][]string{}
		if len(lines) > 1 {
			headers = parseHeaderBlockToJSON(strings.Join(lines[1:], "\n"))
		}
		headerJSON, _ := json.Marshal(headers)
		newDTO := p.dto
		if proto != "" {
			newDTO.Proto = proto
		}
		if statusCode != 0 {
			newDTO.StatusCode = statusCode
		}
		if statusText != "" {
			newDTO.Status = statusText
		}
		newDTO.Header = string(headerJSON)
		newDTO.Body = body
		p.lastSig = dtoSignature(newDTO)
		p.onChange(newDTO)
	})

	p.root = container.NewStack(p.editor.object())
	return p
}

func (p *responsePanel) object() fyne.CanvasObject { return p.root }

func (p *responsePanel) SetDTO(dto *domain.HTTPResponseDTO) {
	if dto == nil {
		p.dto = domain.HTTPResponseDTO{}
		p.lastSig = ""
		p.editor.SetData("")
		return
	}
	sig := dtoSignature(*dto)
	if sig == p.lastSig {
		return
	}
	p.dto = *dto
	p.lastSig = sig
	statusText := dto.Status
	if statusText == "" {
		statusText = "OK"
	}
	statusLine := defaultProto(dto.Proto) + " " + strconv.Itoa(dto.StatusCode) + " " + statusText
	raw := statusLine + "\n" + formatHeaders(parseHeaders(dto.Header)) + "\n\n" + dto.Body
	p.editor.SetData(raw)
}

func defaultProto(proto string) string {
	if proto == "" {
		return "HTTP/1.1"
	}
	return proto
}

func dtoSignature(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}

// tableHeader is a clickable column header without button chrome.
type tableHeader struct {
	widget.BaseWidget
	label *widget.Label
	bg    *themeRect
	onTap func()
}

func newTableHeader() *tableHeader {
	h := &tableHeader{label: widget.NewLabel("")}
	h.label.TextStyle = fyne.TextStyle{Bold: true}
	h.label.Importance = widget.LowImportance
	h.bg = newThemeRect(theme.ColorNameMenuBackground)
	h.ExtendBaseWidget(h)
	return h
}

func (h *tableHeader) Set(text string, onTap func()) {
	h.label.SetText(text)
	h.onTap = onTap
}

func (h *tableHeader) SetText(text string) {
	h.label.SetText(text)
}

func (h *tableHeader) SetAlignment(align fyne.TextAlign) {
	h.label.Alignment = align
	h.label.Refresh()
}

func (h *tableHeader) Tapped(*fyne.PointEvent) {
	if h.onTap != nil {
		h.onTap()
	}
}

func (h *tableHeader) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(h.bg, container.NewPadded(h.label)))
}

// ---------------------------------------------------------------------------
// Tone buttons
// ---------------------------------------------------------------------------

type buttonVariant int

const (
	buttonOutlined buttonVariant = iota
	buttonFilled
	buttonSoft
)

type toneButton struct {
	widget.BaseWidget
	text     string
	tone     color.Color
	variant  buttonVariant
	onTap    func()
	hovered  bool
	disabled bool
	label    *canvas.Text
	bg       *canvas.Rectangle
}

func newToneButton(text string, tone color.Color, variant buttonVariant, onTap func()) *toneButton {
	b := &toneButton{text: text, tone: tone, variant: variant, onTap: onTap}
	b.label = canvas.NewText(text, tone)
	b.label.TextStyle = fyne.TextStyle{Bold: true}
	b.label.Alignment = fyne.TextAlignCenter
	b.bg = canvas.NewRectangle(color.Transparent)
	b.bg.CornerRadius = 7
	b.ExtendBaseWidget(b)
	b.apply()
	return b
}

func (b *toneButton) SetText(text string) {
	b.text = text
	b.label.Text = text
	b.label.Refresh()
	b.Refresh()
}

func (b *toneButton) SetTone(tone color.Color) {
	b.tone = tone
	b.apply()
}

func (b *toneButton) SetVariant(variant buttonVariant) {
	b.variant = variant
	b.apply()
}

func (b *toneButton) SetDisabled(disabled bool) {
	b.disabled = disabled
	b.apply()
}

func (b *toneButton) apply() {
	tone := b.tone
	if b.disabled {
		tone = nColor(theme.ColorNameDisabled)
	}
	switch b.variant {
	case buttonFilled:
		b.bg.FillColor = tone
		b.bg.StrokeColor = color.Transparent
		b.bg.StrokeWidth = 0
		b.label.Color = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	case buttonSoft:
		b.bg.FillColor = withAlpha(tone, 0x22)
		b.bg.StrokeColor = withAlpha(tone, 0x55)
		b.bg.StrokeWidth = 1
		b.label.Color = tone
	default:
		if b.hovered && !b.disabled {
			b.bg.FillColor = withAlpha(tone, 0x1c)
		} else {
			b.bg.FillColor = color.Transparent
		}
		if b.disabled {
			b.bg.StrokeColor = withAlpha(tone, 0x55)
		} else {
			b.bg.StrokeColor = withAlpha(tone, 0xaa)
		}
		b.bg.StrokeWidth = 1
		b.label.Color = tone
	}
	b.bg.Refresh()
	b.label.Refresh()
}

func (b *toneButton) Tapped(*fyne.PointEvent) {
	if !b.disabled && b.onTap != nil {
		b.onTap()
	}
}

func (b *toneButton) MouseIn(*desktop.MouseEvent)    { b.hovered = true; b.apply() }
func (b *toneButton) MouseMoved(*desktop.MouseEvent) {}
func (b *toneButton) MouseOut()                      { b.hovered = false; b.apply() }
func (b *toneButton) Cursor() desktop.Cursor         { return desktop.PointerCursor }

func (b *toneButton) CreateRenderer() fyne.WidgetRenderer {
	return &toneButtonRenderer{button: b, bg: b.bg, label: b.label}
}

type toneButtonRenderer struct {
	button *toneButton
	bg     *canvas.Rectangle
	label  *canvas.Text
}

func (r *toneButtonRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	min := r.label.MinSize()
	r.label.Resize(min)
	r.label.Move(fyne.NewPos((size.Width-min.Width)/2, (size.Height-min.Height)/2))
}

func (r *toneButtonRenderer) MinSize() fyne.Size {
	m := r.label.MinSize()
	pad := theme.Padding()
	return fyne.NewSize(m.Width+4*pad, m.Height+2*pad)
}

func (r *toneButtonRenderer) Refresh() {
	r.bg.Refresh()
	r.label.Refresh()
}

func (r *toneButtonRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.label}
}

func (r *toneButtonRenderer) Destroy() {}

func withAlpha(c color.Color, alpha uint8) color.Color {
	r, g, b, _ := c.RGBA()
	return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: alpha}
}

func methodColor(method string) color.Color {
	switch strings.ToUpper(method) {
	case "GET", "HEAD":
		return accent()
	case "POST":
		return successColor()
	case "PUT", "PATCH":
		return warningColor()
	case "DELETE":
		return dangerColor()
	default:
		return nColor(theme.ColorNameForeground)
	}
}

func statusColor(code int) color.Color {
	switch {
	case code >= 200 && code < 300:
		return successColor()
	case code >= 300 && code < 400:
		return warningColor()
	case code >= 400:
		return dangerColor()
	default:
		return nColor(theme.ColorNamePlaceHolder)
	}
}

// ---------------------------------------------------------------------------
// Chips (compact tinted method / status badges)
// ---------------------------------------------------------------------------

type chip struct {
	widget.BaseWidget
	bg    *canvas.Rectangle
	label *canvas.Text
	tone  color.Color
}

func newChip(text string, tone color.Color) *chip {
	c := &chip{tone: tone}
	c.label = canvas.NewText(strings.ToUpper(text), tone)
	c.label.TextStyle = fyne.TextStyle{Bold: true, Monospace: true}
	c.label.TextSize = 11
	c.label.Alignment = fyne.TextAlignCenter
	c.bg = canvas.NewRectangle(color.Transparent)
	c.bg.CornerRadius = 6
	c.ExtendBaseWidget(c)
	c.apply()
	return c
}

func (c *chip) Set(text string, tone color.Color) {
	c.tone = tone
	c.label.Text = strings.ToUpper(text)
	c.apply()
}

func (c *chip) apply() {
	c.bg.FillColor = withAlpha(c.tone, 0x1f)
	c.bg.StrokeColor = withAlpha(c.tone, 0x55)
	c.bg.StrokeWidth = 1
	c.label.Color = c.tone
	c.bg.Refresh()
	c.label.Refresh()
}

func (c *chip) CreateRenderer() fyne.WidgetRenderer {
	return &chipRenderer{chip: c, bg: c.bg, label: c.label}
}

type chipRenderer struct {
	chip  *chip
	bg    *canvas.Rectangle
	label *canvas.Text
}

func (r *chipRenderer) Layout(size fyne.Size) {
	min := r.label.MinSize()
	pad := theme.Padding()
	h := min.Height + pad
	if h > size.Height {
		h = size.Height
	}
	r.bg.Move(fyne.NewPos(0, (size.Height-h)/2))
	r.bg.Resize(fyne.NewSize(size.Width, h))
	r.label.Resize(min)
	r.label.Move(fyne.NewPos((size.Width-min.Width)/2, (size.Height-min.Height)/2))
}

func (r *chipRenderer) MinSize() fyne.Size {
	m := r.label.MinSize()
	pad := theme.Padding()
	return fyne.NewSize(m.Width+4*pad, m.Height+pad)
}

func (r *chipRenderer) Refresh() {
	r.bg.Refresh()
	r.label.Refresh()
}

func (r *chipRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.label}
}

func (r *chipRenderer) Destroy() {}

// iconTap is a compact, frameless icon button with a hover highlight.
type iconTap struct {
	widget.BaseWidget
	bg    *canvas.Rectangle
	icon  *widget.Icon
	onTap func()
}

func newIconTap(icon fyne.Resource, onTap func()) *iconTap {
	t := &iconTap{onTap: onTap, bg: canvas.NewRectangle(color.Transparent), icon: widget.NewIcon(icon)}
	t.bg.CornerRadius = 6
	t.ExtendBaseWidget(t)
	return t
}

func (t *iconTap) Tapped(*fyne.PointEvent) {
	if t.onTap != nil {
		t.onTap()
	}
}

func (t *iconTap) MouseIn(*desktop.MouseEvent) {
	t.bg.FillColor = nColor(theme.ColorNameHover)
	t.bg.Refresh()
}

func (t *iconTap) MouseMoved(*desktop.MouseEvent) {}

func (t *iconTap) MouseOut() {
	t.bg.FillColor = color.Transparent
	t.bg.Refresh()
}

func (t *iconTap) Cursor() desktop.Cursor { return desktop.PointerCursor }

func (t *iconTap) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(t.bg,
		container.NewGridWrap(fyne.NewSize(20, 20), container.NewCenter(t.icon))))
}

// ---------------------------------------------------------------------------
// Underline tabs (Raw / Hex / Render)
// ---------------------------------------------------------------------------

type underlineTab struct {
	widget.BaseWidget
	label  *widget.Label
	line   *canvas.Rectangle
	active bool
	onTap  func()
}

func newUnderlineTab(text string, onTap func()) *underlineTab {
	t := &underlineTab{onTap: onTap}
	t.label = widget.NewLabel(text)
	t.label.TextStyle = fyne.TextStyle{Bold: true}
	t.line = canvas.NewRectangle(color.Transparent)
	t.ExtendBaseWidget(t)
	t.SetActive(false)
	return t
}

func (t *underlineTab) SetActive(active bool) {
	t.active = active
	if active {
		t.label.Importance = widget.HighImportance
		t.line.FillColor = nColor(theme.ColorNamePrimary)
	} else {
		t.label.Importance = widget.LowImportance
		t.line.FillColor = color.Transparent
	}
	t.label.Refresh()
	t.line.Refresh()
}

func (t *underlineTab) Tapped(*fyne.PointEvent) {
	if t.onTap != nil {
		t.onTap()
	}
}

func (t *underlineTab) CreateRenderer() fyne.WidgetRenderer {
	return &underlineTabRenderer{tab: t, label: t.label, line: t.line}
}

type underlineTabRenderer struct {
	tab   *underlineTab
	label *widget.Label
	line  *canvas.Rectangle
}

func (r *underlineTabRenderer) Layout(size fyne.Size) {
	pad := theme.Padding()
	r.label.Move(fyne.NewPos(2*pad, 0))
	r.label.Resize(fyne.NewSize(size.Width-4*pad, size.Height-2))
	r.line.Move(fyne.NewPos(2*pad, size.Height-2))
	r.line.Resize(fyne.NewSize(size.Width-4*pad, 2))
}

func (r *underlineTabRenderer) MinSize() fyne.Size {
	m := r.label.MinSize()
	pad := theme.Padding()
	return fyne.NewSize(m.Width+4*pad, m.Height+2)
}

func (r *underlineTabRenderer) Refresh() {
	r.label.Refresh()
	r.line.Refresh()
}

func (r *underlineTabRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.label, r.line}
}

func (r *underlineTabRenderer) Destroy() {}

func hgap(width float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	return container.NewGridWrap(fyne.NewSize(width, 1), r)
}

func vgap(height float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	return container.NewGridWrap(fyne.NewSize(1, height), r)
}

// meterLayout draws a slim progress track with a solid accent fill over it.
type meterLayout struct {
	share float64
}

func (meterLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(120, 9) }

func (m meterLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) < 2 {
		return
	}
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(size)
	width := float32(m.share) * size.Width
	if m.share > 0 && width < 8 {
		width = 8
	}
	if width > size.Width {
		width = size.Width
	}
	objects[1].Move(fyne.NewPos(0, 0))
	objects[1].Resize(fyne.NewSize(width, size.Height))
}

func newMeter(share float64) fyne.CanvasObject {
	track := newPanelRect(theme.ColorNameInputBackground, "", 5, 0)
	fill := canvas.NewRectangle(nColor(theme.ColorNamePrimary))
	fill.CornerRadius = 5
	return container.New(meterLayout{share: share}, track, fill)
}
