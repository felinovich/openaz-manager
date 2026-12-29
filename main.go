// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"os"

	"github.com/felinovich/openaz-manager/internal/app"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/build
var assets embed.FS

// App fija el espacio de nombres Wails como window.go.main.App. Los métodos
// internos siguen en internal/app; aquí solo se publica el contrato autorizado.
type App struct {
	nucleo *app.App
}

func (a *App) Startup(ctx context.Context)  { a.nucleo.Startup(ctx) }
func (a *App) Shutdown(ctx context.Context) { _ = a.nucleo.Cerrar() }

func main() {
	contenido, err := fs.Sub(assets, "frontend/build")
	if err != nil {
		log.Fatal(err)
	}
	almacen, err := app.AsegurarAlmacen()
	if err != nil {
		log.Printf("No se pudo abrir el almacén local: %v", err)
	}
	demo := os.Getenv("OPENAZ_DEMO") == "1"
	aplicacion := &App{nucleo: app.New(app.Opciones{Store: almacen, Demo: demo})}

	err = wails.Run(&options.App{
		Title:            "OpenAz Manager",
		Width:            1584,
		Height:           992,
		MinWidth:         1024,
		MinHeight:        720,
		DisableResize:    false,
		AssetServer:      &assetserver.Options{Assets: contenido},
		BackgroundColour: &options.RGBA{R: 255, G: 255, B: 255, A: 255},
		OnStartup:        aplicacion.Startup,
		OnShutdown:       aplicacion.Shutdown,
		Bind:             []any{aplicacion},
	})
	if err != nil {
		log.Fatal(err)
	}
}
