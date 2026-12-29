# Verificación de OpenAz Manager

Verificación local del 29 de diciembre de 2026 en macOS arm64. No se conectó
una cuenta de Azure, no se publicaron versiones, no se crearon recursos, no se
generaron cargos ni se publicó el repositorio.

## Entorno ejecutado

| Herramienta | Resultado |
|---|---|
| Go del host | `go1.27.5 darwin/arm64` |
| Go de compilación Wails | `go1.25.8 darwin/arm64` mediante `GOTOOLCHAIN` |
| Wails | `v2.10.2` |
| Node.js | `v26.15.0` en local; CI fijado a Node 22 |
| npm | `11.21.3` |
| Azure CLI | `2.94.1`; sus comandos se inspeccionaron, no se ejecutó una operación real |
| Binario | `build/bin/OpenAz Manager.app/Contents/MacOS/openaz-manager` |
| SHA-256 | `0211e8ca33c3425af298c030da147a6019193c3e543815cb344f85245d9e8de3` |

El ejecutable se lanzó con `OPENAZ_DEMO=1`, permaneció vivo más de cinco segundos
y no emitió errores por salida estándar. La prueba gráfica nativa no pudo ser
capturada porque Computer Use no pudo vincular el identificador Wails
`com.wails.OpenAz Manager`; la misma salida estática incrustada fue verificada en
el navegador.

## Comandos concluyentes

| Comando | Resultado |
|---|---|
| `go test ./...` | Correcto; paquetes raíz, Azure, despliegue, archivos, trabajos y SQLite |
| `go vet ./...` | Correcto |
| `npm --prefix frontend run check` | 0 errores TypeScript/Svelte; 54 avisos de migración de Svelte 5 |
| `npm --prefix frontend test` | 2 archivos, 6 pruebas correctas |
| `npm --prefix frontend run build` | Correcto; SPA en `frontend/build` |
| `GOTOOLCHAIN=go1.25.8 go run github.com/wailsapp/wails/v2/cmd/wails@v2.10.2 build -clean` | Correcto; bindings, frontend, aplicación y `.app` arm64 |

Las órdenes `az group create/delete`, `az webapp deploy`, slots y configuración,
`az functionapp deployment source config-zip`, Container Apps, Storage, VM,
redes, Key Vault, PostgreSQL, MySQL, Azure SQL y Monitor se comprobaron con
`az ... --help` 2.94.1. Todos los parámetros usados por los adaptadores
estaban presentes.

## Cobertura por criterio de aceptación

| Caso | Implementación | Prueba y evidencia | Resultado y limitación |
|---|---|---|---|
| Inicio | Detección multiplataforma de `az`, diagnóstico, login navegador/código y logout explícito | `internal/azure`, `bindings.go`, `+page.svelte`; prueba demo en `bindings_test.go` y sesión sin acceso real | **Simulado y compilado.** No se validó el flujo interactivo de una cuenta real |
| Sesión vencida | `Runner` traduce `az login`, 401 y autenticación | `TestRunnerTraduceErroresDelProveedor` | **Simulado correcto.** Falta probar expiración de una identidad real |
| Sin suscripciones | El cliente no fabrica recursos; diagnóstico muestra estado sin sesión | Flujo de `DetectEnvironment` y carga condicional | **Compilado; lectura real pendiente.** |
| Aislamiento | Contexto completo por cuenta, suscripción, grupo e ID; `az` recibe `--subscription` | `TestPaginacionYContextoAislado` conserva `sub-a` y el identificador completo | **Correcto con doble local.** Sin prueba de dos sesiones Azure reales simultáneas |
| Inventario | Paginación, búsqueda, favoritos y recientes; errores parciales usan `Promise.allSettled` | Tests Go de paginación; pruebas de store del estado Svelte | **Correcto localmente.** Inventario de proveedor no ejecutado |
| Grupos | Adaptador para crear, etiquetar y eliminar; plan exige nombre exacto | `internal/azure/adapters.go`, `internal/jobs` | **Plan y ejecución simulados.** Falta operación real de grupo |
| App Service | Adaptador para crear, iniciar, detener, reiniciar, publicar y eliminar | Planes/confirmaciones, `bindings_test.go` ejecutan el doble demo | **Simulado correcto.** Variables, dominios, certificados, escalado y ranuras no están conectados a lectura/escritura real |
| Functions | Adaptador CLI de ciclo de vida y publicación ZIP | Parámetros verificados con Azure CLI 2.94.1 | **Compilado.** No se probó un Function App real |
| Container Apps | Adaptador de creación, actualización, revisión y eliminación | Parámetros y compilación local | **Compilado.** Sin entorno o servicio real |
| Almacenamiento | Creación/actualización/eliminación de cuenta y contratos de transferencias | UI + adaptador + validación de rutas | **Parcial.** Falta Kudu/Blob/Azure Files real; el backend rechaza remoto con motivo explícito |
| Bases de datos | Adaptadores PostgreSQL, MySQL y Azure SQL | Ayuda instalada comprobada | **Compilado; no ejecutado.** Recuperación, puntos y copias no tienen flujo completo |
| Máquinas virtuales | Inicio, reinicio, detención, desasignación y eliminación separadas | Adaptador y parámetros verificados | **Compilado; no ejecutado.** SSH, discos e instantáneas están pendientes de proveedor |
| Redes | Adaptador VNet, actualización y eliminación; advertencias destructivas | Plan de impacto en `jobs` | **Compilado; no ejecutado.** Subredes/IP/NSG específicos no están conectados de punta a punta |
| Key Vault | Adaptador sin lectura de valores secretos | Configuración y store de seguridad | **Metadatos/compilación.** No se validó listado de versiones real |
| Configuración | Formulario oculto, importación/exportación y diffs visuales | UI demo; store rechaza perfiles/salida con secretos | **Demo funcional.** `az webapp config appsettings` real no está enlazado al formulario |
| Archivos locales | Rutas canónicas, sin enlaces simbólicos ni salida de raíz; edición UTF-8 con ETag local; copia atómica | `internal/files/*_test.go` y doble panel a 1584×992 | **Correcto con archivos locales.** Kudu remoto, colisiones remotas e interrupción de red pendientes |
| Archivos y transferencias | Selección múltiple, cola, dirección, estado y reintento de UI local | Recorrido Playwright con `config.json`: estado completado, 2 KB | **Demo correcto.** No transfiere a Azure real; remoto devuelve error traducido |
| Publicación | Inspección sin ejecutar el proyecto, detección, ZIP con exclusiones, confirmación, perfil visual y progreso | ZIP Go en `TestInspeccionarYEmpaquetarSinEjecutarProyecto`; binding en `TestPublicacionDemoEmpaquetaProyectoSinEjecutarlo` | **Demo correcto.** La orden de compilación no se ejecuta; se empaqueta contenido preparado. Integración de salud al final no se conectó al trabajo |
| Progreso | Motor con ID, secuencia, cancelación y reconciliación; UI con cinco hitos y segundo plano | Jobs Go + recorrido Playwright de 0 a 100 % | **Correcto en demo.** Porcentaje real y reconexión a operación remota necesitan validación Azure |
| Resultado de salud | Origen HTTPS, mismo origen, 200, 503, respuesta inesperada y espera agotada | `httptest` en `internal/deploy/projects_test.go` | **Correcto local.** No se consultó una URL Azure |
| Métricas | Azure Monitor real mediante `az monitor metrics list`, cuatro métricas y series vacías sin sustitución por cero | `TestObservabilidadLeeRespuestasLocalesSinAzure` | **Correcto con JSON local.** La definición exacta de métricas depende del recurso/proveedor |
| Costos | Consulta REST de Cost Management, moneda, mes actual/anterior, grupos y falta de permisos | JSON local en prueba de observabilidad; 403 produce `permissionDenied` | **Correcto con doble local.** Presupuestos, alertas y previsión real pendientes |
| Registros | Adaptadores de historial de despliegue de Web/Function App; sanitización | JSON local + test de observabilidad | **Correcto con doble.** Registros en vivo/Kudu no implementados |
| Terminal segura | Consultas tipadas y de solo lectura para cuenta, recurso y App Service; vista previa y salida depurada | `TestObservabilidadLeeRespuestasLocalesSinAzure`; recorrido demo devuelve `azureModificado:false` | **Correcto local.** No admite texto libre ni ordenes arbitrarias por diseño |
| Resiliencia | 401, 403, 404, 409, 412, 429, 5xx y extensión ausente con mensaje en español; sin repetición automática de escrituras | `TestRunnerTraduceErroresDelProveedor` | **Correcto por clasificación local.** Respuestas reales de cada proveedor pendientes |
| Seguridad | Argumentos separados, allowlist de `az`, sin shell; validación canónica, no symlinks, ZIP fuera del proyecto y redirecciones bloqueadas | `TestRunnerConservaArgumentosSeparadosYJSON`, pruebas de ZIP, rutas, salud y SQLite | **Correcto local.** Auditoría externa de seguridad no realizada |
| Secretos | No se persiste token/SAS/secreto; redacción de errores, eventos y perfiles | `TestNoGuardaSecretosEnPreferenciasOEventos` y revisión de código | **Correcto con secretos sintéticos.** No se inspeccionó una sesión real |
| Diseño | Composición Resumen, Archivos, Publicación y Progreso a 1584×992 | Capturas Playwright de la salida incrustada estática; comparación manual con `referencias/` | **Fiel en estructura, colores, paneles, diálogo y consola.** Íconos/algún espaciado difieren por ser originales |
| Responsive | Ancho sin desbordamiento a 1584, 1280 y 1024; tema claro/oscuro | Playwright: `scrollWidth == clientWidth` a 1280×800 y 1024×720; preferencia persiste | **Correcto.** Escalado físico 150/200 % y captura nativa no ejecutados |
| Teclado | Ctrl/Cmd+K abre, Escape cierra; foco visible y reducción de movimiento | Playwright: diálogo de búsqueda 1→0; CSS de foco y reduced motion | **Correcto para recorrido básico.** Auditoría completa NVDA/VoiceOver pendiente |
| Distribución macOS | `.app` arm64 viable, Wails empaqueta salida sin servidor Node | Ejecución del binario en demo durante más de 5 s | **Compilación y arranque correctos.** Sin firma, notarización ni prueba Intel |
| Windows/Linux | Matriz nativa en GitHub Actions, Wails y dependencias Linux 22.04 | `.github/workflows/ci.yml` | **Automatización entregada, no ejecutada aquí.** Binarios locales Windows/Linux pendientes de CI |
| Licencia | GPL-3.0-only, código con SPDX, tercera parte documentada | `LICENSE`, `THIRD_PARTY_NOTICES.md` | **Entregado.** Inventario exhaustivo de licencias transitorias de CI aún debe generarse antes de distribuir |

## Pendientes concretos antes de producción

1. Conectar validación real de App Service, Functions, Container Apps, Storage,
   DB, VM, redes y Key Vault con una suscripción autorizada.
2. Implementar Kudu VFS o interfaces de datos reales para archivos y
   transferencias remotas; hoy se rechazan explícitamente en modo conectado.
3. Conectar formularios de variables, dominios, certificados, escalado y
   restricciones con lecturas/confirmaciones del proveedor.
4. Ejecutar compilaciones autorizadas del proyecto en una zona aislada y enlazar
   el verificador de salud al trabajo de publicación.
5. Añadir flujo de restauración, paquetes conservados y sus límites.
6. Ejecutar la matriz Windows/Linux, firma/notarización y pruebas de Azure
   reales.
7. Ejecutar revisión visual nativa, escalado 150/200 % y auditorías completas de
   teclado/lector de pantalla.

Una prueba simulada satisfactoria no acredita conectividad, permisos, capacidad
de cobro ni funcionamiento del servicio real de Azure.
