# Verificación de OpenAz Manager

Verificación local del 29 de diciembre de 2026 en macOS arm64. No se creó,
modificó ni eliminó infraestructura, no se publicó una aplicación y no se
generaron cargos. La aplicación de producción no dispone de modo demo.

## Entorno

| Herramienta | Resultado |
|---|---|
| Go | `go1.27.5 darwin/arm64` |
| Wails | `v2.17.6` |
| Node.js | `v26.15.0` en el host; CI fija Node 22 |
| npm | `11.21.3` |
| Azure CLI | `2.94.1` |
| Binario | `build/bin/OpenAz Manager.app/Contents/MacOS/openaz-manager` |
| SHA-256 | `72064e6d69199cc41e0cc436b1c666bcb959009bd030e42b67d8fef141de8392` |

## Comandos ejecutados

| Comando | Resultado |
|---|---|
| `go mod tidy` | Correcto; no cambió dependencias |
| `go test ./...` | Correcto |
| `go vet ./...` | Correcto |
| `npm --prefix frontend run check` | Correcto; 0 errores, se conservan avisos de migración Svelte 5 |
| `npm --prefix frontend test` | 2 archivos y 6 pruebas correctas |
| `npm --prefix frontend run build` | Correcto; salida estática en `frontend/build` |
| `GOTOOLCHAIN=go1.27.5 ~/go/bin/wails build -clean` | Correcto; bindings, frontend, binario y `.app` arm64 |
| Ejecución del binario final durante más de 6 segundos | Permaneció vivo, sin salida de error; se cerró después de la comprobación |

El enlazador de macOS informó que un objeto Go se había compilado para una
versión del sistema más reciente que el objetivo 11.0. No impidió el paquete
final. No se ejecutó firma, notarización ni apertura en otra arquitectura.

## Validación contra Azure, solo lectura

Existía una sesión de Azure CLI. Se ejecutaron únicamente `az version`,
`az account show`, `az account list --all` y `az resource list`:

- 2 suscripciones visibles en la sesión.
- 1.637 recursos visibles en la suscripción predeterminada en ese momento.

No se ejecutaron operaciones de escritura, despliegue, modificación o borrado.
Esta lectura acredita la resolución de cuenta e inventario por CLI, no los
permisos, redes o adaptadores de mutación de cada servicio.

## Cobertura local implementada

| Área | Implementación | Evidencia local | Limitación externa |
|---|---|---|---|
| Producción sin demo | `OPENAZ_DEMO`, proveedor demo y fallback de frontend eliminados | Inventario de producción solo usa Azure; navegador sin Wails informa indisponibilidad | — |
| Azure CLI | Detección multiplataforma, argumentos separados, JSON, timeout, cancelación, streaming y concurrencia | `runner_test.go`, errores 401/403/404/409/412/429/5xx y extensión ausente | No se probaron todas las instalaciones de Windows/Linux |
| Contexto | Suscripción, directorio y cuenta se vuelven a comprobar antes de mutar | Doble local en `bindings_test.go` y adaptadores | La concurrencia entre cuentas Azure reales no se ejercitó |
| Inventario | Suscripciones, grupos y recursos con paginación y enriquecimiento de App Service | `ListResources` y CLI local | 1.637 recursos solo se contaron con `az`; no se compararon todos |
| Trabajos | Estado pendiente, ejecución, comprobación, cancelación local, incierto y reconciliación | `internal/jobs` y publicación Go de prueba | Una orden cancelada puede haber continuado en Azure |
| App Service | Estado, creación, inicio, parada, reinicio, despliegue, slots, dominios, restricciones y escalado | Adaptadores y lectura posterior; prueba de estado con doble local | Mutaciones reales, certificados y red privada no verificados |
| Configuración | Lectura, edición, eliminación y sticky slot; exportación sin secretos | `settings_test.go` verifica que el secreto no aparece en argumentos | Valores y permisos reales de una app no comprobados |
| Kudu | Host SCM, token efímero, listado, lectura, escritura y descarga; HTTPS, rutas, ETag y redirecciones | `kudu_test.go` con servidor HTTP local | Kudu desactivado, AAD y SCM privado dependen del recurso |
| Archivos | Raíz local elegida mediante diálogo, rutas canónicas, carga y descarga real | Pruebas de archivos y trabajos de transferencia | Sin renombrado remoto, sincronización, Blob ni Azure Files |
| Publicación | Detección sin ejecutar proyecto, estrategia Go/.NET/Node/Java/Flutter/Python/PHP/HTML, compilación, ZIP, despliegue y salud | Go compila y empaqueta realmente con un `az` falso; chequeo HTTP en `deploy` | Docker no usa ZIP; no se hizo un despliegue remoto |
| Perfiles/preferencias | SQLite versionada conserva perfiles, preferencias, operaciones y eventos | `store_test.go` y bindings tipados | No se probó migración desde una base anterior |
| Observabilidad | Azure Monitor, historial de despliegue y consulta Cost Management | JSON local en `observability_test.go` | Presupuesto, alerta, logs en vivo y métricas exactas de cada proveedor siguen pendientes |
| Interfaz | Estados reales, configuración, perfil, Kudu, progreso, cancelación, errores y confirmaciones | `svelte-check`, Vitest y Wails build | Sin comparación visual final nativa ni escalado/accesibilidad completa |

## Limitaciones que quedan

1. Verificar con una cuenta autorizada cada mutación de App Service, Functions,
   Container Apps, VM, Storage, redes, bases de datos y Key Vault.
2. Completar Azure Files, Blob Storage, sincronización y resolución de
   conflictos remotos; actualmente se informa la limitación.
3. Añadir certificados, restauración, presupuestos, alertas y registro de
   aplicación en tiempo real con validación del proveedor.
4. Ejecutar la matriz nativa Windows/Linux de GitHub Actions y probar la
   aplicación empaquetada en esos sistemas.
5. Firmar y notarizar los paquetes antes de distribución pública.
6. Probar escalado al 150/200 %, lectores de pantalla y diseño nativo contra las
   cuatro capturas de referencia.

Una prueba simulada local no acredita conectividad, permisos, disponibilidad,
capacidad de cobro ni funcionamiento del servicio Azure real.
