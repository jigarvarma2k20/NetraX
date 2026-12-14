// This file is part of NetraX.
// Repository: https://github.com/jigarvarma2k20/NetraX
//
// Copyright (c) 2026 NetraX Contributors
//
// SPDX-License-Identifier: GPL-3.0

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

func pickSavePath(title, defaultName, ext string) (string, error) {
	if mainWindow == nil || !uiAlive() {
		return "", nil
	}

	result := make(chan string, 1)
	uiDo(func() {
		d := dialog.NewFileSave(func(w fyne.URIWriteCloser, err error) {
			if err != nil || w == nil {
				result <- ""
				return
			}
			path := w.URI().Path()
			_ = w.Close()
			result <- path
		}, mainWindow)
		d.SetTitleText(title)
		d.SetFileName(defaultName)
		if ext != "" {
			d.SetFilter(storage.NewExtensionFileFilter([]string{ext}))
		}
		d.Resize(fyne.NewSize(760, 520))
		d.Show()
	})

	return <-result, nil
}

func pickOpenPath(title, ext string) (string, error) {
	if mainWindow == nil || !uiAlive() {
		return "", nil
	}

	result := make(chan string, 1)
	uiDo(func() {
		d := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
			if err != nil || r == nil {
				result <- ""
				return
			}
			path := r.URI().Path()
			_ = r.Close()
			result <- path
		}, mainWindow)
		d.SetTitleText(title)
		if ext != "" {
			d.SetFilter(storage.NewExtensionFileFilter([]string{ext}))
		}
		d.Resize(fyne.NewSize(760, 520))
		d.Show()
	})

	return <-result, nil
}

func showInfo(title, message string) {
	if mainWindow == nil || !uiAlive() {
		return
	}
	uiDo(func() {
		dialog.ShowInformation(title, message, mainWindow)
	})
}

func showError(title string, err error) {
	if mainWindow == nil || !uiAlive() {
		return
	}
	uiDo(func() {
		dialog.ShowError(err, mainWindow)
	})
	_ = title
}

func showConfirm(title, message, confirmLabel string, onConfirm func()) {
	if mainWindow == nil || !uiAlive() {
		return
	}
	uiDo(func() {
		d := dialog.NewConfirm(title, message, func(ok bool) {
			if ok && onConfirm != nil {
				onConfirm()
			}
		}, mainWindow)
		if confirmLabel != "" {
			d.SetConfirmText(confirmLabel)
		}
		d.Show()
	})
}

func showCustom(title string, content fyne.CanvasObject) {
	if mainWindow == nil || !uiAlive() {
		return
	}
	uiDo(func() {
		d := dialog.NewCustom(title, "Close", content, mainWindow)
		d.Resize(fyne.NewSize(640, 460))
		d.Show()
	})
}

func showPrompt(title, initial string, onOK func(string)) {
	if mainWindow == nil || !uiAlive() {
		return
	}
	uiDo(func() {
		entry := widget.NewEntry()
		entry.SetText(initial)
		d := dialog.NewCustomConfirm(title, "Save", "Cancel", entry, func(ok bool) {
			if ok {
				onOK(entry.Text)
			}
		}, mainWindow)
		d.Resize(fyne.NewSize(420, 220))
		d.Show()
	})
}

// showMenuAt pops a widget menu anchored to the given object.
func showMenuAt(anchor fyne.CanvasObject, menu *fyne.Menu) {
	if mainWindow == nil || anchor == nil || !uiAlive() {
		return
	}
	uiDo(func() {
		if uiDriver == nil || mainWindow == nil {
			return
		}
		pop := widget.NewPopUpMenu(menu, mainWindow.Canvas())
		pos := uiDriver.AbsolutePositionForObject(anchor)
		pop.ShowAtPosition(pos.Add(fyne.NewPos(0, anchor.Size().Height)))
	})
}

// PickSavePath opens a native save dialog and returns the chosen path.
func PickSavePath(title, defaultName, ext string) (string, error) {
	return pickSavePath(title, defaultName, ext)
}

// PickOpenPath opens a native open dialog and returns the chosen path.
func PickOpenPath(title, ext string) (string, error) {
	return pickOpenPath(title, ext)
}
