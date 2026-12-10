// Package main implements a Fyne v2 color palette editor with dark mode, single-pixel screen picking, JSON persistence, and gocpm CMYK conversion.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"

	// Fyne v2 packages for application lifecycle, canvas drawing, containers, dialogs, layouts, theme, and widgets.
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/terefang/gocpm/pkg/xfyne"
	"github.com/terefang/gommons/pkg/xdg"
)

type appUI struct {
	a               fyne.App
	win             fyne.Window
	entries         []xfyne.ColorEntry
	activeProfile   string
	loadBtn         *xfyne.SplitButton
	saveBtn         *widget.Button
	userCurrentPath string
	labelBar        *widget.Label
	grid            *fyne.Container
	importBtn       *xfyne.SplitButton
}

func (ui *appUI) NewSaveDialog() func() {
	return func() {
		_dialog := xfyne.NewSelectDialog(
			"Select File to Save ...",
			ui.userCurrentPath,
			false,
			func(outPath string) {
				ui.userCurrentPath = filepath.Dir(outPath)
				err := xfyne.SaveColorPaletteAs(ui.entries, ui.activeProfile, outPath)
				if err != nil {
					ui.labelBar.SetText("Error: " + err.Error())
				} else {
					ui.labelBar.SetText("Saved " + outPath)
				}
			},
			func() {
				ui.labelBar.SetText("Save dialog error: Dialog cancelled")
			},
		)
		_dialog.SetPreferredDirs(
			xdg.DocumentsDir(),
			xdg.ProjectsDir(),
			xdg.DownloadDir(),
			xdg.DesktopDir())

		_dialog.SetAction("Save")
		_u, _ := uuid.NewV7()
		_dialog.SetFileName(fmt.Sprintf("%s.json", _u.String()))
		_dialog.AddFileTypeFilter("Interchange Palette (*.json)", storage.NewExtensionFileFilter([]string{".json"}))
		_dialog.AddFileTypeFilter("GIMP Palette (*.gpl)", storage.NewExtensionFileFilter([]string{".gpl"}))
		_dialog.AddFileTypeFilter("Adobe Color Table (*.act)", storage.NewExtensionFileFilter([]string{".act"}))
		_dialog.Show()
	}
}

func (ui *appUI) NewLoadDialog(loadOrImport bool) func() {
	return func() {
		_dialog := xfyne.NewSelectDialog(
			"Select File to Load ...",
			ui.userCurrentPath,
			false,
			func(outPath string) {
				ui.userCurrentPath = filepath.Dir(outPath)
				pentries, err := xfyne.LoadColorPaletteFrom(outPath)
				if err != nil {
					ui.labelBar.SetText("Error: " + err.Error())
				} else {
					ui.labelBar.SetText("Loaded " + outPath)
					if loadOrImport {
						ui.labelBar.SetText("Loaded " + outPath)
						ui.entries = pentries
					} else {
						ui.labelBar.SetText("Imported " + outPath)
						ui.entries = append(ui.entries, pentries...)
					}
					ui.rebuildGrid()
				}
			},
			func() {
				ui.labelBar.SetText("Load dialog error: Dialog cancelled")
			},
		)
		_dialog.SetPreferredDirs(
			xdg.DocumentsDir(),
			xdg.ProjectsDir(),
			xdg.DownloadDir(),
			xdg.DesktopDir())

		_dialog.SetAction("Load")
		_u, _ := uuid.NewV7()
		_dialog.SetFileName(fmt.Sprintf("%s.json", _u.String()))
		_dialog.AddFileTypeFilter("Interchange Palette (*.json)", storage.NewExtensionFileFilter([]string{".json"}))
		_dialog.AddFileTypeFilter("GIMP Palette (*.gpl)", storage.NewExtensionFileFilter([]string{".gpl"}))
		_dialog.AddFileTypeFilter("HEX Palette (*.hex)", storage.NewExtensionFileFilter([]string{".hex"}))
		//_dialog.AddFileTypeFilter("Corel Legacy Palette (*.cpl)", storage.NewExtensionFileFilter([]string{".cpl"}))
		_dialog.AddFileTypeFilter("Adobe Color Table (*.act)", storage.NewExtensionFileFilter([]string{".act"}))
		_dialog.AddFileTypeFilter("Sketch Palette (*.sketchpalette)", storage.NewExtensionFileFilter([]string{".sketchpalette"}))
		_dialog.AddFileTypeFilter("Xara Color Palette (*.jcw|pal)", storage.NewExtensionFileFilter([]string{".jcw", ".pal"}))
		_dialog.AddFileTypeFilter("sK1 Palette (*.skp)", storage.NewExtensionFileFilter([]string{".skp"}))
		_dialog.Show()
	}
}

func (ui *appUI) rebuildGrid() {
	ui.grid.RemoveAll()

	for i := range ui.entries {
		idx := i
		tile := xfyne.NewSwatchTile(ui.entries[idx], func() {
			xfyne.ShowColorEditorDialog(
				ui.win,
				"Edit Color",
				"Save",
				ui.entries[idx],
				ui.activeProfile,
				func(updated xfyne.ColorEntry, chosenProfile string) {
					ui.entries[idx] = updated
					ui.activeProfile = chosenProfile
					ui.rebuildGrid()
				},
			)
		},
			// CtrlClick
			func() {
				go func() {
					if idx == 0 && len(ui.entries) > 0 {
						ui.entries = ui.entries[1:]
					} else if idx == len(ui.entries)-1 {
						ui.entries = ui.entries[:idx]
					} else if idx >= 0 && idx < len(ui.entries) {
						ui.entries = append(ui.entries[:idx], ui.entries[idx+1:]...)
					}
					ui.rebuildGrid()
				}()
			})
		ui.grid.Add(tile)
	}

	addButtonTile := xfyne.NewAddTile(func() {
		xfyne.ShowColorEditorDialog(
			ui.win,
			"Add Color",
			"Add",
			xfyne.ColorEntry{Hex: "#1abc9c", Name: ""},
			ui.activeProfile,
			func(created xfyne.ColorEntry, chosenProfile string) {
				ui.entries = append(ui.entries, created)
				ui.activeProfile = chosenProfile
				ui.rebuildGrid()
			},
		)
	})
	ui.grid.Add(addButtonTile)

	fyne.Do(func() {
		ui.grid.Refresh()
	})
}

// main initializes the Fyne application, sets dark mode, builds the palette grid, and sets up JSON save/load actions.
func main() {

	appui := new(appUI)

	// Create Fyne application and apply dark theme before building or showing UI.
	appui.a = app.New()
	appui.a.Settings().SetTheme(theme.DarkTheme())

	appui.win = appui.a.NewWindow("Color Palette")
	appui.win.Resize(fyne.NewSize(780, 620))

	// Hold current palette entries and active CMYK profile in memory.
	appui.entries = xfyne.DefaultPalette()
	appui.activeProfile = "srgb"

	// Grid container arranged in 6 columns matching the screenshot.
	appui.grid = container.NewGridWithColumns(8)

	// Save button opens a file save dialog and marshals entries to JSON.
	appui.saveBtn = widget.NewButton("Save Palette", appui.NewSaveDialog())

	// Load button opens a file open dialog and unmarshals JSON into entries.
	appui.loadBtn = xfyne.NewSplitButtonWithDDD("Load Palette", appui.NewLoadDialog(true),
		fyne.NewMenuItem("Basic", func() {
			appui.entries, _ = xfyne.LoadBasicPalette()
			appui.rebuildGrid()
		}), fyne.NewMenuItem("General", func() {
			appui.entries, _ = xfyne.LoadGeneralPalette()
			appui.rebuildGrid()
		}), fyne.NewMenuItem("RGB/CMYK16", func() {
			appui.entries, _ = xfyne.LoadRgbCmykPalette()
			appui.rebuildGrid()
		}))

	appui.importBtn = xfyne.NewSplitButtonWithDDD("Import Palette", appui.NewLoadDialog(false),
		fyne.NewMenuItem("Basic", func() {
			xentries, _ := xfyne.LoadBasicPalette()
			appui.entries = append(appui.entries, xentries...)
			appui.rebuildGrid()
		}), fyne.NewMenuItem("General", func() {
			xentries, _ := xfyne.LoadGeneralPalette()
			appui.entries = append(appui.entries, xentries...)
			appui.rebuildGrid()
		}), fyne.NewMenuItem("RGB/CMYK16", func() {
			xentries, _ := xfyne.LoadRgbCmykPalette()
			appui.entries = append(appui.entries, xentries...)
			appui.rebuildGrid()
		}))

	// Build initial grid.
	appui.rebuildGrid()

	// Top toolbar for Save JSON and Load JSON actions.
	toolbar := container.NewGridWithColumns(3, appui.saveBtn, appui.loadBtn, appui.importBtn)

	appui.labelBar = widget.NewLabel("OK ...")

	// Main layout with top bar and scrollable swatch grid.
	mainContent := container.NewBorder(
		toolbar,
		appui.labelBar,
		nil,
		nil,
		container.NewPadded(container.NewVScroll(appui.grid)),
	)

	appui.userCurrentPath, _ = os.UserHomeDir()
	appui.win.SetContent(mainContent)
	appui.win.ShowAndRun()
}
