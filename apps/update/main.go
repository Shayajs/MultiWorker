package main

import (
	"embed"
	"os"
	"strconv"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := &App{}
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "--test" {
		app.test = true
	}
	if len(args) >= 4 && args[0] == "--apply" {
		app.pid, _ = strconv.Atoi(args[1])
		app.src = args[2]
		app.dst = args[3]
		for _, arg := range args[4:] {
			if arg == "--elevated" {
				app.elevated = true
			}
			if arg == "--stop" {
				app.stop = true
			}
		}
	}
	err := wails.Run(&options.App{
		Title:  "MultiWorker",
		Width:  480,
		Height: 520,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 26, G: 26, B: 26, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
