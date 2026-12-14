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
	"sort"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/jigarvarma2k20/netrax/internal/core/domain"
)

type metricValueCard struct {
	root  fyne.CanvasObject
	value *widget.Label
}

type dashboardPage struct {
	ui   *NetraXUI
	app  *backend.App
	root *fyne.Container

	metricsBox *fyne.Container
	recentBox  *fyne.Container
	methodBox  *fyne.Container
	hostBox    *fyne.Container

	metrics []*metricValueCard

	lastSig string
	started bool
}

func newDashboardPage(ui *NetraXUI) *dashboardPage {
	p := &dashboardPage{ui: ui, app: ui.app}

	p.metricsBox = container.NewGridWithColumns(3)
	p.recentBox = container.NewVBox()
	p.methodBox = container.NewVBox()
	p.hostBox = container.NewVBox()

	specs := []struct {
		label      string
		importance widget.Importance
		icon       fyne.Resource
	}{
		{"REQUESTS CAPTURED", widget.HighImportance, theme.ComputerIcon()},
		{"PENDING INTERCEPTS", widget.WarningImportance, theme.CalendarIcon()},
		{"UNIQUE HOSTS", widget.HighImportance, theme.DesktopIcon()},
		{"ERROR RESPONSES", widget.DangerImportance, theme.WarningIcon()},
		{"TOTAL DATA OBSERVED", widget.SuccessImportance, theme.StorageIcon()},
		{"AVERAGE RESPONSE SIZE", widget.MediumImportance, theme.ListIcon()},
	}
	for _, s := range specs {
		card := newMetricValueCard(s.label, s.importance, s.icon)
		p.metrics = append(p.metrics, card)
		p.metricsBox.Add(container.NewPadded(card.root))
	}

	recentScroll := container.NewVScroll(p.recentBox)
	recentScroll.Direction = container.ScrollVerticalOnly
	recentCard := panelCard("Recent requests", "Latest traffic captured in the history store.", recentScroll)
	methodCard := panelCard("Method breakdown", "Request distribution by HTTP verb.", p.methodBox)
	hostCard := panelCard("Top hosts", "Most active destinations in the current session.", p.hostBox)

	right := container.NewVScroll(container.NewVBox(methodCard, hostCard))
	right.Direction = container.ScrollVerticalOnly
	body := container.NewHSplit(recentCard, right)
	body.SetOffset(0.62)

	inner := container.NewBorder(container.NewPadded(p.metricsBox), nil, nil, nil, body)
	p.root = container.NewStack(pagePad(inner))
	p.render(&domain.AppStats{MethodCounts: map[string]int{}, HostCounts: map[string]int{}}, nil, 0)
	return p
}

func (p *dashboardPage) object() fyne.CanvasObject { return p.root }

func (p *dashboardPage) OnShow() {
	p.refresh()
	if p.started {
		return
	}
	p.started = true
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if !uiAlive() {
				return
			}
			p.refresh()
		}
	}()
}

func (p *dashboardPage) OnRefresh() { p.refresh() }

func (p *dashboardPage) refresh() {
	stats, err := p.app.GetAppStats()
	if err != nil {
		stats = &domain.AppStats{MethodCounts: map[string]int{}, HostCounts: map[string]int{}}
	}
	reqs, _ := p.app.GetRequests(10, 0)
	pendingReqs, _ := p.app.GetInterceptedRequests()
	pendingResps, _ := p.app.GetInterceptedResponses()
	pending := len(pendingReqs) + len(pendingResps)
	uiDo(func() {
		p.render(stats, reqs, pending)
	})
}

func (p *dashboardPage) render(stats *domain.AppStats, recent []domain.HTTPTransactionDTO, pending int) {
	avg := int64(0)
	if stats.ResponsesCaptured > 0 {
		avg = stats.TotalResponseBytes / int64(stats.ResponsesCaptured)
	}

	sigBuilder := fmt.Sprintf("%d|%d|%d|%d|%d|%d|%v|%v",
		stats.TotalRequests, stats.UniqueHosts, stats.ErrorResponses,
		stats.TotalResponseBytes, pending, len(recent), stats.MethodCounts, stats.HostCounts)
	for _, txn := range recent {
		sigBuilder += fmt.Sprintf("|%d:%d", txn.Index, txn.Response.StatusCode)
	}
	if sigBuilder == p.lastSig {
		return
	}
	p.lastSig = sigBuilder

	values := []string{
		fmt.Sprintf("%d", stats.TotalRequests),
		fmt.Sprintf("%d", pending),
		fmt.Sprintf("%d", stats.UniqueHosts),
		fmt.Sprintf("%d", stats.ErrorResponses),
		formatBytes(stats.TotalResponseBytes),
		formatBytes(avg),
	}
	for i, card := range p.metrics {
		if i < len(values) {
			card.SetValue(values[i])
		}
	}

	p.recentBox.Objects = nil
	if len(recent) == 0 {
		p.recentBox.Add(container.NewPadded(dimLabel("No traffic captured yet. Finish setup to start monitoring.")))
	} else {
		for i, txn := range recent {
			p.recentBox.Add(p.recentRow(txn))
			if i < len(recent)-1 {
				p.recentBox.Add(widget.NewSeparator())
			}
		}
	}
	p.recentBox.Refresh()

	p.methodBox.Objects = nil
	methods := make([]string, 0, len(stats.MethodCounts))
	for method := range stats.MethodCounts {
		methods = append(methods, method)
	}
	sort.Slice(methods, func(i, j int) bool {
		return stats.MethodCounts[methods[i]] > stats.MethodCounts[methods[j]]
	})
	if len(methods) == 0 {
		p.methodBox.Add(dimLabel("Method statistics will appear here once traffic is captured."))
	}
	for _, method := range methods {
		count := stats.MethodCounts[method]
		share := 0.0
		if stats.TotalRequests > 0 {
			share = float64(count) / float64(stats.TotalRequests)
		}
		p.methodBox.Add(container.NewVBox(
			container.NewBorder(nil, nil, widget.NewLabel(method), dimLabel(fmt.Sprintf("%d requests", count))),
			newMeter(share),
			vgap(4),
		))
	}
	p.methodBox.Refresh()

	p.hostBox.Objects = nil
	hosts := make([]string, 0, len(stats.HostCounts))
	for host := range stats.HostCounts {
		hosts = append(hosts, host)
	}
	sort.Slice(hosts, func(i, j int) bool {
		return stats.HostCounts[hosts[i]] > stats.HostCounts[hosts[j]]
	})
	if len(hosts) > 5 {
		hosts = hosts[:5]
	}
	if len(hosts) == 0 {
		p.hostBox.Add(dimLabel("Host activity will show up here as requests are observed."))
	}
	for _, host := range hosts {
		count := stats.HostCounts[host]
		share := 0.0
		if stats.TotalRequests > 0 {
			share = float64(count) / float64(stats.TotalRequests)
		}
		hostLbl := widget.NewLabel(host)
		p.hostBox.Add(container.NewVBox(
			container.NewBorder(nil, nil, hostLbl, dimLabel(fmt.Sprintf("%d hits", count))),
			newMeter(share),
			vgap(4),
		))
	}
	p.hostBox.Refresh()
}

func newMetricValueCard(label string, importance widget.Importance, icon fyne.Resource) *metricValueCard {
	lbl := dimLabel(label)
	lbl.TextStyle = fyne.TextStyle{Bold: true}

	val := widget.NewLabel("—")
	val.SizeName = sizeMetricValue
	val.TextStyle = fyne.TextStyle{Bold: true}
	val.Importance = importance

	badgeBg := newPanelRect(theme.ColorNameInputBackground, cardBorderColor, 10, 1)
	badge := container.NewGridWrap(fyne.NewSize(44, 44),
		container.NewStack(badgeBg, container.NewCenter(widget.NewIcon(icon))))

	content := container.NewBorder(nil, nil, nil, badge, container.NewVBox(lbl, val))
	return &metricValueCard{root: panelCard("", "", content), value: val}
}

func (c *metricValueCard) SetValue(value string) {
	if c.value.Text == value {
		return
	}
	c.value.SetText(value)
}

func (p *dashboardPage) recentRow(txn domain.HTTPTransactionDTO) fyne.CanvasObject {
	method := newChip(txn.Request.Method, methodColor(txn.Request.Method))

	status := widget.NewLabel("...")
	if txn.Response.StatusCode != 0 {
		status.SetText(fmt.Sprintf("%d", txn.Response.StatusCode))
		status.Importance = statusImportance(txn.Response.StatusCode)
	}

	size := dimLabel("no body")
	if txn.Response.ContentLength > 0 {
		size.SetText(fmt.Sprintf("%dB", txn.Response.ContentLength))
	}

	url := widget.NewLabel(txn.Request.URL)
	url.Truncation = fyne.TextTruncateEllipsis
	host := dimLabel(hostOf(txn.Request))

	center := container.NewVBox(url, host)
	return container.NewBorder(nil, nil,
		container.NewCenter(method),
		container.NewHBox(status, size),
		center,
	)
}
