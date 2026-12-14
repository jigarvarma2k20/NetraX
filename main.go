// This file is part of NetraX.
// Repository: https://github.com/jigarvarma2k20/NetraX
//
// Copyright (c) 2026 NetraX Contributors
//
// SPDX-License-Identifier: GPL-3.0

package main

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	backend "github.com/jigarvarma2k20/netrax/internal/app"
	"github.com/jigarvarma2k20/netrax/internal/ui"
)

func main() {
	fyneApp := app.NewWithID("io.netrax.app")
	if fyneApp.Preferences().String("theme") == "light" {
		ui.SetLightMode(true)
	}
	fyneApp.Settings().SetTheme(ui.Theme())

	win := fyneApp.NewWindow("NetraX")
	win.Resize(fyne.NewSize(1280, 820))

	svc := backend.NewApp()
	svc.SaveFileDialog = ui.PickSavePath
	svc.OpenFileDialog = ui.PickOpenPath

	u := ui.New(svc, fyneApp, win)
	svc.Quit = func() {
		u.Stop()
		fyneApp.Quit()
	}
	win.SetContent(u.Root())
	win.SetMainMenu(u.MainMenu())
	win.SetCloseIntercept(func() {
		u.Stop()
		fyneApp.Quit()
	})
	win.CenterOnScreen()

	go svc.Startup(context.Background())

	win.ShowAndRun()
}
