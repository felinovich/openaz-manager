# Verificación de OpenAz Manager

Verificación local del 29 de diciembre de 2026 a las 22:39 (-04:00) en macOS arm64. No se ejecutó
una operación de lectura o escritura contra Azure durante este recorrido: los
adaptadores usaron ejecutables `az` falsos y servidores HTTP locales. No se
generaron cargos.

## Entorno

| Herramienta | Resultado |
|---|---|
| Go | `go1.27.5 darwin/arm64` |
| Wails | `v2.17.6` |
| Node.js | `v26.15.0`; CI de distribución usa Node 22 |
| npm | `11.21.3` |
| Binario | `build/bin/OpenAz Manager.app/Contents/MacOS/openaz-manager` |
| SHA-256 | `8bd8acbb2bfa486a5522d1b96ec6ea0766152f554505943c81eed8759ad62528` |

## Comandos ejecutados

| Comando | Resultado |
|---|---|
| `gofmt` sobre archivos Go modificados | Correcto |
| `go vet ./...` | Correcto |
| `go test -race ./...` | Correcto en todos los paquetes |
| `npm --prefix frontend run check` | Correcto; 0 errores y exactamente 62 avisos no bloqueantes |
| `npm --prefix frontend test` | 3 archivos, 15 pruebas correctas |
| `npm --prefix frontend run build` | Correcto; salida estática en `frontend/build` |
| `go run github.com/wailsapp/wails/v2/cmd/wails@v2.17.6 build` | Correcto; bindings, frontend y `.app` arm64 |
| Smoke del `.app` con `az` local falso | Correcto; permaneció activo durante 5 s y se cerró de forma controlada |
| `git diff --check` | Correcto antes de calcular el hash y revisado de nuevo con este documento |

El enlazador de macOS informó que un objeto Go se había compilado para una
versión del sistema más reciente que el objetivo 11.0. No impidió el paquete.
No se ejecutó firma, notarización ni apertura gráfica prolongada del binario.

Desglose exacto de los 62 avisos de `svelte-check`: 17 de props en modo
legacy, 2 de reactividad legacy, 24 directivas `class:`, 5 atributos `slot`, 3
elementos `<slot>`, 1 `$$slots`, 1 `context="module"`, 7 selectores CSS sin uso
y 2 advertencias de roles de accesibilidad.

## Cobertura local

| Área | Evidencia local | Limitación externa |
|---|---|---|
| Selección Azure | 151 suscripciones sintéticas con tokens, preferencia directa, suscripción predeterminada más allá de la primera página, validación posterior y ausencia de `az account set` | No se probaron múltiples nubes o sesiones Azure reales |
| Refresh | Doble CLI con demora y fallo; el binding devuelve recurso o error real | No confirma estado real del proveedor |
| Inventario por contexto | Un solo grupo/suscripción seleccionado; estado desconocido no se convierte en detenido | No se comparó con un inventario real |
| Capacidades | Contratos estables por familia; sin iniciar/detener/reiniciar en grupos, Storage, redes y Key Vault | Los formularios de slots, dominios, restricciones y escalado siguen deshabilitados |
| Kudu ETag y host | Ruta/ETag conservados, `If-Match`, `If-None-Match`, traducción 412, host ASE oficial aceptado y hosts SCM maliciosos o de otro recurso rechazados | Red privada, AAD/SCM y Kudu real no probados |
| Publicación | Compilación Go real, ZIP real, despliegue al CLI falso; progreso de bytes solo en empaquetado y 100 al completar | No se desplegó a Azure |
| Historial | Restauración a incierto, lista sin relanzamiento, reducer y advertencias | No acredita el estado remoto de una cancelación |
| Cierre | Prueba pura para pendientes, ejecución y cancelación pedida; `OnBeforeClose` usa diálogo nativo | No se automatizó la interacción visual |
| Cost Management | Endpoint de China oficial aceptado y endpoint falso rechazado | No se validaron permisos, moneda ni facturación reales |
| Carga por familia | Kudu/configuración/métricas limitados a App Service/Functions; costos permitidos por contexto | No se cubrió cada proveedor Azure |
| Carga contextual | Generación y contexto congelados para datos, referencias y listados de archivos; respuestas y errores tardíos se descartan incluso al volver al mismo recurso | No se automatizó una sesión Wails visual con latencia remota |
| Operaciones en tiempo real | `jobs:update` se consume desde la ruta, actualiza el estado global sin el diálogo y deduplica eventos e historial por ID; la suscripción se retira al desmontar | El polling del diálogo se conserva solo como respaldo |
| Creación web | Functions usa `Microsoft.Web/sites`, `resourceKind=functionapp` y un ID ARM `/providers/Microsoft.Web/sites/<nombre>`; App Service usa el mismo tipo sin `kind` | No se creó ningún recurso en Azure |
| Logout | Reducer limpia contexto visible; UI confirma alcance compartido y diagnostica después | El flujo real de `az logout` no se ejecutó |
| Enlaces externos | JavaScript, HTTP, puerto no estándar y hosts maliciosos rechazados por pruebas Go | No se automatizó el navegador del sistema |
| SQLite | Rotación comprobada para 200/5000 por defecto y límites focales de 1/2 | No se simuló corrupción del archivo ni recuperación |
| Wails/TypeScript | Bindings regenerados, `svelte-check` y build estático correctos | Persisten avisos Svelte 5 no bloqueantes |

## Limitaciones restantes

1. Falta validación autorizada de mutaciones reales en App Service, Functions,
   Container Apps, VM, Storage, redes y Key Vault.
2. La creación de bases de datos está bloqueada por no existir un canal seguro
   de entrega de contraseña de una sola vez.
3. No hay renombrado remoto, sincronización, Azure Files, Blob, Docker por ZIP,
   certificados, restauración automática, presupuestos ni alertas.
4. Los trabajos con cancelación local o restaurados pueden seguir siendo
   inciertos; OpenAz no los relanza ni afirma el estado remoto.
5. Falta ejecutar la matriz nativa de Windows/Linux y comparar visualmente las
   referencias a distintos tamaños, escala y temas.
6. Firma, notarización y publicación de paquetes no se ejecutaron.
Una prueba simulada local no acredita conectividad, permisos, cuota, coste,
disponibilidad ni funcionamiento de Azure.
