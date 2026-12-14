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
	backend "github.com/jigarvarma2k20/netrax/internal/app"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type providerPreset struct {
	label string
	url   string
	model string
}

var providerPresets = []providerPreset{
	{"Ollama Cloud", "https://ollama.com/api/chat", "llama3:latest"},
	{"Ollama (Local)", "http://localhost:11434/v1", "llama3:latest"},
	{"Google (Gemini)", "https://generativelanguage.googleapis.com/v1beta/openai/", "gemini-2.5-flash"},
	{"OpenAI (ChatGPT)", "https://api.openai.com/v1", "gpt-4o"},
	{"Custom URL", "custom", ""},
}

type agentPage struct {
	ui   *NetraXUI
	app  *backend.App
	root *fyne.Container

	messagesBox *fyne.Container
	scroll      *container.Scroll
	emptyBox    *fyne.Container
	input       *widget.Entry
	sendBtn     *widget.Button
	cancelBtn   *widget.Button
	statusLbl   *widget.Label

	messages []backend.ChatMessage
	config   backend.AIModelConfig
	loading  bool
	started  bool

	visibleCount int
	pageSize     int
}

func newAgentPage(ui *NetraXUI) *agentPage {
	p := &agentPage{
		ui:           ui,
		app:          ui.app,
		pageSize:     30,
		visibleCount: 30,
	}
	p.config = p.loadConfig()
	p.input = widget.NewEntry()
	p.input.SetPlaceHolder("Ask the NetraX Assistant...")
	p.input.OnSubmitted = func(string) { p.send() }

	p.sendBtn = widget.NewButtonWithIcon("", theme.MailSendIcon(), func() { p.send() })
	p.sendBtn.Importance = widget.HighImportance
	p.cancelBtn = widget.NewButtonWithIcon("", theme.MediaStopIcon(), func() { p.cancel() })
	p.cancelBtn.Importance = widget.DangerImportance
	p.cancelBtn.Hide()

	p.statusLbl = dimLabel("AI can make mistakes. Verify important traffic interpretations.")

	p.messagesBox = container.NewVBox()
	scroll := vscroll(container.NewPadded(p.messagesBox))
	p.scroll = scroll

	p.emptyBox = container.NewCenter(container.NewVBox(
		widget.NewLabelWithStyle("How can I assist you today?", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		dimLabel("I can analyze traffic, inspect payloads, and help you understand security dynamics caught by NetraX."),
		container.NewCenter(container.NewHBox(
			widget.NewButton("Spot anomalies", func() {
				p.input.SetText("Identify any anomalous requests in the recent traffic.")
			}),
			widget.NewButton("Explain payloads", func() {
				p.input.SetText("Explain the payloads sent to the backend endpoints.")
			}),
		)),
	))

	configBtn := widget.NewButtonWithIcon("", theme.SettingsIcon(), func() { p.openConfig() })
	configBtn.Importance = widget.LowImportance

	clearBtn := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() { p.clearHistory() })
	clearBtn.Importance = widget.LowImportance

	headerIconBg := newPanelRect(theme.ColorNameInputBackground, "", 8, 0)
	headerIcon := container.NewGridWrap(fyne.NewSize(28, 28),
		container.NewStack(headerIconBg, container.NewCenter(widget.NewIcon(theme.InfoIcon()))))
	header := container.NewBorder(nil, nil,
		container.NewHBox(headerIcon, titleLabel("NetraX Assistant")),
		container.NewHBox(clearBtn, configBtn),
	)
	headerBg := newThemeRect(theme.ColorNameMenuBackground)
	header = container.NewStack(headerBg, container.NewPadded(header))

	inputBar := container.NewBorder(nil, nil, nil,
		container.NewHBox(p.cancelBtn, p.sendBtn),
		p.input,
	)
	inputBg := newPanelRect(theme.ColorNameInputBackground, theme.ColorNameSeparator, 12, 1)
	inputWrap := hpad(container.New(layout.NewCustomPaddedLayout(6, 6, 0, 0),
		container.NewStack(inputBg, container.NewPadded(inputBar))))

	footer := container.NewVBox(container.NewPadded(container.NewCenter(p.statusLbl)))
	p.root = container.NewBorder(
		container.NewVBox(header, widget.NewSeparator()),
		container.NewVBox(widget.NewSeparator(), inputWrap, footer),
		nil, nil,
		container.NewStack(scroll, p.emptyBox),
	)

	p.render()
	return p
}

func (p *agentPage) object() fyne.CanvasObject { return p.root }

func (p *agentPage) OnShow() {
	if p.started {
		return
	}
	p.started = true
	go func() {
		history, err := p.app.GetAgentHistory()
		if err == nil && len(history) > 0 {
			uiDo(func() {
				p.messages = history
				p.render()
			})
		}
	}()
	backend.Events.Subscribe("agent_log", func(data any) {
		msg, ok := data.(string)
		if !ok {
			return
		}
		uiDo(func() {
			p.messages = append(p.messages, backend.ChatMessage{Role: "system", Content: "[Agent Action]: " + msg})
			p.render()
		})
	})
}

func (p *agentPage) OnRefresh() { p.render() }

func (p *agentPage) Reload() {
	p.messages = nil
	p.visibleCount = p.pageSize
	p.render()
	go func() {
		history, err := p.app.GetAgentHistory()
		if err != nil {
			return
		}
		uiDo(func() {
			p.messages = history
			p.render()
		})
	}()
}

func (p *agentPage) setDraft(text string) {
	p.input.SetText(text)
}

func (p *agentPage) loadConfig() backend.AIModelConfig {
	cfg := backend.AIModelConfig{BaseURL: "http://localhost:11434/v1", Model: "llama3:latest"}
	if p.ui == nil || p.ui.fyneApp == nil {
		return cfg
	}
	raw := p.ui.fyneApp.Preferences().String("agent_config")
	if raw == "" {
		return cfg
	}
	_ = json.Unmarshal([]byte(raw), &cfg)
	return cfg
}

func (p *agentPage) saveConfig() {
	if p.ui == nil || p.ui.fyneApp == nil {
		return
	}
	b, _ := json.Marshal(p.config)
	p.ui.fyneApp.Preferences().SetString("agent_config", string(b))
}

func (p *agentPage) render() {
	p.messagesBox.Objects = nil

	if len(p.messages) == 0 {
		p.emptyBox.Show()
		p.scroll.Hide()
	} else {
		p.emptyBox.Hide()
		p.scroll.Show()
		hidden := len(p.messages) - p.visibleCount
		if hidden > 0 {
			hidden := hidden
			p.messagesBox.Add(container.NewCenter(widget.NewButton(
				fmt.Sprintf("Load previous messages (%d)", hidden),
				func() {
					p.visibleCount += p.pageSize
					p.render()
				},
			)))
		}
		start := len(p.messages) - p.visibleCount
		if start < 0 {
			start = 0
		}
		for _, msg := range p.messages[start:] {
			p.messagesBox.Add(p.messageWidget(msg))
			p.messagesBox.Add(vgap(10))
		}
	}

	if p.loading {
		loadingLbl := widget.NewLabel("NetraX AI is thinking...")
		loadingLbl.Importance = widget.LowImportance
		p.messagesBox.Add(container.NewPadded(loadingLbl))
	}

	p.sendBtn.Hide()
	p.cancelBtn.Hide()
	if p.loading {
		p.cancelBtn.Show()
	} else {
		p.sendBtn.Show()
	}

	p.messagesBox.Refresh()
	time.AfterFunc(80*time.Millisecond, func() {
		uiDo(func() { p.scroll.ScrollToBottom() })
	})
}

func (p *agentPage) messageWidget(msg backend.ChatMessage) fyne.CanvasObject {
	switch msg.Role {
	case "user":
		return userBubble(msg.Content)
	case "system":
		lbl := widget.NewLabel(msg.Content)
		lbl.Wrapping = fyne.TextWrapWord
		lbl.TextStyle = fyne.TextStyle{Italic: true}
		lbl.Importance = widget.LowImportance
		return container.NewPadded(lbl)
	default:
		return assistantMessage(msg.Content)
	}
}

func userBubble(text string) fyne.CanvasObject {
	rt := widget.NewRichText(&widget.TextSegment{
		Text:  text,
		Style: widget.RichTextStyle{ColorName: theme.ColorNameForegroundOnPrimary},
	})
	rt.Wrapping = fyne.TextWrapWord

	bg := newPanelRect(theme.ColorNamePrimary, "", 16, 0)
	bubble := container.NewStack(bg, container.NewPadded(rt))

	maxWidth := float32(520)
	width := naturalBubbleWidth(text)
	if width > maxWidth {
		width = maxWidth
	}
	height := estimateBubbleHeight(text, width)
	box := container.NewGridWrap(fyne.NewSize(width, height), bubble)
	return container.NewHBox(layout.NewSpacer(), box)
}

func assistantMessage(text string) fyne.CanvasObject {
	rt := widget.NewRichTextFromMarkdown(text)
	avatarBg := newPanelRect(theme.ColorNameInputBackground, "", 16, 0)
	avatar := widget.NewIcon(theme.InfoIcon())
	avatarBox := container.NewGridWrap(fyne.NewSize(32, 32),
		container.NewStack(avatarBg, container.NewCenter(avatar)))
	return container.NewBorder(nil, nil,
		container.NewPadded(avatarBox),
		nil,
		container.NewPadded(rt),
	)
}

func naturalBubbleWidth(text string) float32 {
	lines := strings.Split(text, "\n")
	longest := 0
	for _, line := range lines {
		if len(line) > longest {
			longest = len(line)
		}
	}
	w := float32(longest)*7.2 + 6*theme.Padding()
	if w < 60 {
		w = 60
	}
	return w
}

func estimateBubbleHeight(text string, width float32) float32 {
	textSize := theme.TextSize()
	chars := int((width - 6*theme.Padding()) / 7.2)
	if chars < 1 {
		chars = 1
	}
	lines := 0
	for _, para := range strings.Split(text, "\n") {
		n := (len(para) + chars - 1) / chars
		if n < 1 {
			n = 1
		}
		lines += n
	}
	h := float32(lines)*textSize*1.7 + 6*theme.Padding()
	if h < 38 {
		h = 38
	}
	return h
}

func (p *agentPage) send() {
	if p.loading {
		return
	}
	text := strings.TrimSpace(p.input.Text)
	if text == "" {
		return
	}

	history := make([]backend.ChatMessage, 0, len(p.messages))
	for _, m := range p.messages {
		if m.Role == "user" || m.Role == "assistant" {
			history = append(history, m)
		}
	}

	p.input.SetText("")
	p.messages = append(p.messages, backend.ChatMessage{Role: "user", Content: text})
	p.loading = true
	p.render()

	cfg := p.config
	go func() {
		newHistory, err := p.app.AgentChat(cfg, history, text)
		uiDo(func() {
			p.loading = false
			if err != nil {
				p.messages = append(p.messages, backend.ChatMessage{Role: "system", Content: "[Error]: " + err.Error()})
			} else if len(newHistory) > 0 {
				last := newHistory[len(newHistory)-1]
				p.messages = append(p.messages, backend.ChatMessage{Role: "assistant", Content: last.Content})
			}
			p.render()
		})
	}()
}

func (p *agentPage) cancel() {
	p.app.CancelAgentChat()
	p.loading = false
	p.render()
}

func (p *agentPage) clearHistory() {
	showConfirm("Clear Chat History", "Are you sure you want to clear all chat history? This action cannot be undone.", "Clear", func() {
		go func() {
			_ = p.app.ClearAgentHistory()
			uiDo(func() {
				p.messages = nil
				p.visibleCount = p.pageSize
				p.render()
			})
		}()
	})
}

func (p *agentPage) openConfig() {
	baseURL := widget.NewEntry()
	baseURL.SetText(p.config.BaseURL)
	model := widget.NewEntry()
	model.SetText(p.config.Model)
	apiKey := widget.NewEntry()
	apiKey.Password = true
	apiKey.SetText(p.config.APIKey)

	labels := make([]string, len(providerPresets))
	current := "Custom URL"
	for i, preset := range providerPresets {
		labels[i] = preset.label
		if preset.url != "custom" && preset.url == p.config.BaseURL {
			current = preset.label
		}
	}

	provider := widget.NewSelect(labels, func(label string) {
		for _, preset := range providerPresets {
			if preset.label != label {
				continue
			}
			if preset.url != "custom" {
				p.config.BaseURL = preset.url
				baseURL.SetText(preset.url)
				if preset.model != "" {
					p.config.Model = preset.model
					model.SetText(preset.model)
				}
			}
		}
		p.saveConfig()
	})
	provider.SetSelected(current)

	baseURL.OnChanged = func(v string) {
		p.config.BaseURL = v
		p.saveConfig()
	}
	model.OnChanged = func(v string) {
		p.config.Model = v
		p.saveConfig()
	}
	apiKey.OnChanged = func(v string) {
		p.config.APIKey = v
		p.saveConfig()
	}

	clearBtn := widget.NewButtonWithIcon("Clear History", theme.DeleteIcon(), func() { p.clearHistory() })
	clearBtn.Importance = widget.DangerImportance

	content := container.NewVBox(
		widget.NewForm(
			widget.NewFormItem("AI Provider", provider),
			widget.NewFormItem("Base URL", baseURL),
			widget.NewFormItem("Model", model),
			widget.NewFormItem("API Key", apiKey),
		),
		dimLabel("NetraX requires OpenAI-compatible endpoints (Ollama, LM Studio and Gemini support this)."),
		widget.NewSeparator(),
		container.NewBorder(nil, nil, dimLabel("Delete all messages from the database."), clearBtn),
	)
	showCustom("Assistant Settings", content)
}
