// This file is part of NetraX.
// Repository: https://github.com/jigarvarma2k20/NetraX
//
// Copyright (c) 2026 NetraX Contributors
//
// SPDX-License-Identifier: GPL-3.0

package ui

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

//go:embed assets/netrax.png
var netraxLogoPNG []byte

var netraxLogo = fyne.NewStaticResource("netrax.png", netraxLogoPNG)
