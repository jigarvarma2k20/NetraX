// This file is part of NetraX.
// Repository: https://github.com/jigarvarma2k20/NetraX
//
// Copyright (c) 2026 NetraX Contributors
//
// SPDX-License-Identifier: GPL-3.0

package ui

import (
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

var uiLightMode bool

var (
	darkBackground = color.NRGBA{R: 0x05, G: 0x05, B: 0x05, A: 0xff}
	darkPanel      = color.NRGBA{R: 0x0f, G: 0x0f, B: 0x0f, A: 0xff}
	darkSurface    = color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff}
	darkBorder     = color.NRGBA{R: 0x30, G: 0x30, B: 0x30, A: 0xff}
	darkText       = color.NRGBA{R: 0xf8, G: 0xfa, B: 0xfc, A: 0xff}
	darkTextDim    = color.NRGBA{R: 0xa1, G: 0xa1, B: 0xaa, A: 0xff}
	darkHover      = color.NRGBA{R: 0x24, G: 0x24, B: 0x24, A: 0xff}

	lightBackground = color.NRGBA{R: 0xf8, G: 0xfa, B: 0xfc, A: 0xff}
	lightPanel      = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	lightSurface    = color.NRGBA{R: 0xf1, G: 0xf5, B: 0xf9, A: 0xff}
	lightBorder     = color.NRGBA{R: 0xe2, G: 0xe8, B: 0xf0, A: 0xff}
	lightText       = color.NRGBA{R: 0x0f, G: 0x17, B: 0x2a, A: 0xff}
	lightTextDim    = color.NRGBA{R: 0x64, G: 0x74, B: 0x8b, A: 0xff}
	lightHover      = color.NRGBA{R: 0xe2, G: 0xe8, B: 0xf0, A: 0xff}

	sizeMetricValue fyne.ThemeSizeName  = "netraxMetricValue"
	cardBorderColor fyne.ThemeColorName = "netraxCardBorder"

	amber      = color.NRGBA{R: 0xf5, G: 0x9e, B: 0x0b, A: 0xff}
	amberHover = color.NRGBA{R: 0xd9, G: 0x77, B: 0x06, A: 0xff}
	green      = color.NRGBA{R: 0x34, G: 0xd3, B: 0x99, A: 0xff}
	greenLight = color.NRGBA{R: 0x05, G: 0x96, B: 0x69, A: 0xff}
	red        = color.NRGBA{R: 0xf8, G: 0x71, B: 0x71, A: 0xff}
	redLight   = color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0xff}
	yellow     = color.NRGBA{R: 0xfb, G: 0xbf, B: 0x24, A: 0xff}
)

type netraxTheme struct{}

func nColor(name fyne.ThemeColorName) color.Color {
	return netraxTheme{}.Color(name, theme.VariantDark)
}

func (netraxTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	bg := darkBackground
	panel := darkPanel
	surface := darkSurface
	border := darkBorder
	fore := darkText
	dim := darkTextDim
	hover := darkHover
	accGreen := green
	accRed := red
	accYellow := yellow

	if uiLightMode {
		bg = lightBackground
		panel = lightPanel
		surface = lightSurface
		border = lightBorder
		fore = lightText
		dim = lightTextDim
		hover = lightHover
		accGreen = greenLight
		accRed = redLight
		accYellow = amberHover
	}

	switch name {
	case theme.ColorNameBackground:
		return bg
	case theme.ColorNameOverlayBackground:
		if uiLightMode {
			return color.NRGBA{R: 0x0f, G: 0x17, B: 0x2a, A: 0x80}
		}
		return color.NRGBA{R: 0, G: 0, B: 0, A: 0xc0}
	case theme.ColorNameButton, theme.ColorNameMenuBackground, theme.ColorNameHeaderBackground:
		return panel
	case theme.ColorNameInputBackground:
		return surface
	case theme.ColorNameInputBorder, theme.ColorNameSeparator, theme.ColorNameInnerWindowBorder:
		return border
	case cardBorderColor:
		if uiLightMode {
			return color.NRGBA{R: 0xe8, G: 0xed, B: 0xf3, A: 0xff}
		}
		return color.NRGBA{R: 0x22, G: 0x22, B: 0x24, A: 0xff}
	case theme.ColorNameForeground:
		return fore
	case theme.ColorNamePlaceHolder:
		return dim
	case theme.ColorNameDisabled, theme.ColorNameDisabledButton:
		return dim
	case theme.ColorNamePrimary, theme.ColorNameHyperlink, theme.ColorNameFocus:
		return amber
	case theme.ColorNameForegroundOnPrimary:
		return color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	case theme.ColorNameHover, theme.ColorNamePressed:
		return hover
	case theme.ColorNameSelection:
		return color.NRGBA{R: 0xf5, G: 0x9e, B: 0x0b, A: 0x33}
	case theme.ColorNameScrollBar:
		return color.NRGBA{R: 0xf5, G: 0x9e, B: 0x0b, A: 0x40}
	case theme.ColorNameScrollBarBackground:
		return color.NRGBA{A: 0}
	case theme.ColorNameShadow:
		return color.NRGBA{R: 0, G: 0, B: 0, A: 0x66}
	case theme.ColorNameSuccess:
		return accGreen
	case theme.ColorNameWarning:
		return accYellow
	case theme.ColorNameError:
		return accRed
	case theme.ColorNameForegroundOnSuccess, theme.ColorNameForegroundOnWarning, theme.ColorNameForegroundOnError:
		return color.NRGBA{R: 0x05, G: 0x05, B: 0x05, A: 0xff}
	default:
		return fore
	}
}

func (netraxTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (netraxTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (netraxTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return 13
	case theme.SizeNameHeadingText:
		return 20
	case theme.SizeNameSubHeadingText:
		return 16
	case theme.SizeNameCaptionText:
		return 11
	case theme.SizeNamePadding:
		return 4
	case sizeMetricValue:
		return 30
	default:
		return theme.DefaultTheme().Size(name)
	}
}

// themeRect is a background rectangle that re-reads its colour whenever the
// active theme changes.
type themeRect struct {
	widget.BaseWidget
	rect         *canvas.Rectangle
	name         fyne.ThemeColorName
	strokeName   fyne.ThemeColorName
	strokeWidth  float32
	cornerRadius float32
}

var (
	themeRectsMu sync.Mutex
	themeRects   []*themeRect
)

func newThemeRect(name fyne.ThemeColorName) *themeRect {
	r := &themeRect{rect: canvas.NewRectangle(nColor(name)), name: name}
	r.ExtendBaseWidget(r)
	themeRectsMu.Lock()
	themeRects = append(themeRects, r)
	themeRectsMu.Unlock()
	return r
}

func newPanelRect(fill, stroke fyne.ThemeColorName, radius, strokeWidth float32) *themeRect {
	r := &themeRect{
		rect:         canvas.NewRectangle(nColor(fill)),
		name:         fill,
		strokeName:   stroke,
		strokeWidth:  strokeWidth,
		cornerRadius: radius,
	}
	r.rect.CornerRadius = radius
	r.rect.StrokeWidth = strokeWidth
	r.ExtendBaseWidget(r)
	themeRectsMu.Lock()
	themeRects = append(themeRects, r)
	themeRectsMu.Unlock()
	r.apply()
	return r
}

func (r *themeRect) apply() {
	r.rect.FillColor = nColor(r.name)
	r.rect.StrokeWidth = r.strokeWidth
	if r.strokeName != "" && r.strokeWidth > 0 {
		r.rect.StrokeColor = nColor(r.strokeName)
	} else {
		r.rect.StrokeColor = color.Transparent
	}
	r.clampRadius()
	r.rect.Refresh()
}

func (r *themeRect) Resize(size fyne.Size) {
	r.BaseWidget.Resize(size)
	r.clampRadius()
}

func (r *themeRect) clampRadius() {
	radius := r.cornerRadius
	minDim := r.Size().Width
	if r.Size().Height < minDim {
		minDim = r.Size().Height
	}
	if minDim < 0 {
		minDim = 0
	}
	if radius > minDim/2 {
		radius = minDim / 2
	}
	if radius < 0 {
		radius = 0
	}
	if r.rect.CornerRadius != radius {
		r.rect.CornerRadius = radius
		r.rect.Refresh()
	}
}

func (r *themeRect) Refresh() {
	r.apply()
	r.BaseWidget.Refresh()
}

func (r *themeRect) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(r.rect)
}

func refreshThemeRects() {
	themeRectsMu.Lock()
	list := append([]*themeRect{}, themeRects...)
	themeRectsMu.Unlock()
	for _, r := range list {
		r.apply()
	}
}

func accent() color.Color {
	if uiLightMode {
		return amberHover
	}
	return amber
}

func successColor() color.Color {
	if uiLightMode {
		return greenLight
	}
	return green
}

func dangerColor() color.Color {
	if uiLightMode {
		return redLight
	}
	return red
}

func warningColor() color.Color {
	return yellow
}

// Theme returns the NetraX Fyne theme.
func Theme() fyne.Theme { return netraxTheme{} }

// SetLightMode switches the theme variant used by Theme.
func SetLightMode(light bool) { uiLightMode = light }
