// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"embed"
	"io/fs"
	"log"

	"github.com/felinovich/openaz-manager/internal/app"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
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
func (a *App) BeforeClose(ctx context.Context) bool {
	if !a.nucleo.TieneTrabajosActivos() {
		return false
	}
	respuesta, err := wailsruntime.MessageDialog(ctx, wailsruntime.MessageDialogOptions{
		Type:          wailsruntime.QuestionDialog,
		Title:         "Hay operaciones activas",
		Message:       "Hay trabajos locales ejecutándose, pendientes o con cancelación solicitada. Cerrar detendrá la espera local, no confirma que el proceso remoto se canceló. ¿Cerrar de todas formas?",
		Buttons:       []string{"Cerrar de todas formas", "Volver"},
		DefaultButton: "Volver",
		CancelButton:  "Volver",
	})
	return err != nil || respuesta != "Cerrar de todas formas"
}

func main() {
	contenido, err := fs.Sub(assets, "frontend/build")
	if err != nil {
		log.Fatal(err)
	}
	almacen, err := app.AsegurarAlmacen()
	if err != nil {
		log.Printf("No se pudo abrir el almacén local: %v", err)
	}
	aplicacion := &App{nucleo: app.New(app.Opciones{Store: almacen})}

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
		OnBeforeClose:    aplicacion.BeforeClose,
		OnShutdown:       aplicacion.Shutdown,
		Bind:             []any{aplicacion},
	})
	if err != nil {
		log.Fatal(err)
	}
}
