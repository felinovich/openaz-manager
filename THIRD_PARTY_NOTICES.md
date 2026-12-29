# Avisos de terceros

OpenAz Manager se distribuye bajo GPL-3.0-only. Consulte `LICENSE`.

Las dependencias de Go y npm conservan sus licencias originales. Las versiones
exactas están fijadas en `go.mod`/`go.sum` y
`frontend/package.json`/`frontend/package-lock.json`.

## Componentes principales

| Componente | Licencia | Uso |
|---|---|---|
| Go | BSD-3-Clause | Tiempo de ejecución y compilación del motor |
| Wails 2 | MIT | Integración de escritorio |
| Svelte y SvelteKit | MIT | Interfaz local |
| Vite | MIT | Desarrollo y compilación de la interfaz |
| Azure CLI | MIT | Motor externo instalado y administrado por el usuario |

Los PNG de `referencias/` son material de diseño provisto con el proyecto. No se
copian ni incrustan en el ejecutable. Los iconos de la aplicación son SVG
originales o caracteres tipográficos de uso visual.

Antes de una distribución debe generarse el inventario completo con una
herramienta compatible con las versiones fijadas y revisar sus excepciones.
