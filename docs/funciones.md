# Funciones de la aplicación

Este documento describe la cobertura vinculante de la versión actual. Las
capacidades no incluidas aquí siguen fuera del producto; no se simulan ni se
presentan como disponibles. OpenAz Manager no es un producto oficial de
Microsoft.

## Contexto de Azure

- En el primer inicio se consulta Azure CLI, su versión y la sesión disponible.
  Si `az` falta o la sesión no es utilizable, se muestra el diagnóstico real.
- Las cuentas, directorios y suscripciones visibles se obtienen con
  `az account list --all`. La suscripción se selecciona por ID, se valida otra
  vez y se guarda como preferencia local no sensible.
- La aplicación pasa `--subscription` a cada consulta. No ejecuta
  `az account set`. Al cambiar de contexto, inventario, favoritos, recientes,
  perfiles y operaciones visibles quedan aislados por identidad, directorio y
  suscripción.
- `logout` exige confirmación: Azure CLI comparte su sesión con otras
  aplicaciones del equipo. Después del cierre se repite el diagnóstico y se
  limpia el contexto visible; no se elimina la caché de Azure CLI.

## Inventario y capacidades

El inventario pertenece a una sola suscripción seleccionada. Enumera grupos y
recursos paginados, conserva IDs ARM completos y vuelve a consultar el detalle
de App Service/Functions. La ausencia de estado se muestra como **desconocido**,
no como detenido.

Cada familia obtiene capacidades desde su adaptador Go. La interfaz solo crea
pestañas y acciones admitidas:

| Familia | Lectura actual | Escrituras con contrato actual |
|---|---|---|
| Grupos | Resumen y costos | Crear, etiquetar y eliminar |
| App Service | Resumen, Kudu, configuración, publicaciones, registros, métricas y costos | Crear, iniciar, detener, reiniciar, publicar y eliminar |
| Functions | Resumen, Kudu, configuración, publicaciones, registros, métricas y costos | Crear, iniciar, detener, reiniciar y publicar |
| Container Apps | Resumen y costos | Crear, actualizar, reiniciar y eliminar |
| VM | Resumen y costos | Crear con SSH explícito, iniciar, reiniciar, detener, desasignar y eliminar |
| Storage | Resumen y costos | Crear, actualizar y eliminar la cuenta |
| Redes | Resumen y costos | Crear, actualizar y eliminar VNet |
| Key Vault | Resumen y costos | Crear, actualizar y eliminar almacén |
| Bases de datos | Resumen y costos | Las creaciones están bloqueadas hasta tener entrega segura de contraseña |

Slots, dominios, restricciones y escalado existen en adaptadores App Service,
pero no tienen formulario seguro completo; aparecen deshabilitados con el
motivo correspondiente. No se muestran acciones de estado en grupos, Storage,
redes o Key Vault. Tipos desconocidos quedan en modo de solo lectura.

Toda escritura vuelve a resolver cuenta, directorio, suscripción, recurso y
entorno. Producción o entorno sin especificar exige texto reforzado. Eliminar un
grupo exige su nombre exacto. Tras una escritura aceptada se consulta el
resultado remoto; Azure CLI con código cero no basta.

## Archivos

Kudu solo se consulta para App Service y Functions clasificados mediante
`type`/`kind` reales. Go consulta `az webapp show` o `az functionapp show`,
valida HTTPS, el host SCM comunicado por Azure, la nube, el sitio/ranura, la
ruta, el token efímero y las redirecciones. Incluye dominios SCM coherentes de
ASE. Si Azure no devuelve un endpoint validable o este no pertenece a la
allowlist oficial, la operación devuelve un error real; no se sustituye por una
conjetura ni por datos de ejemplo. Las entradas expuestas conservan ruta y ETag.

Al sustituir un archivo remoto, la interfaz confirma la ETag observada y vuelve
a listar. Go repite esa lectura antes del PUT, exige `versionBase` y envía
`If-Match`. Si la versión cambió, el conflicto HTTP 412 se muestra al usuario.
Un archivo nuevo usa `If-None-Match: *`.

Las transferencias reportan porcentaje únicamente a partir de bytes reales.
Mientras no existen bytes medidos usan progreso indeterminado. Las rutas locales
deben pertenecer a la raíz elegida mediante el diálogo del escritorio.
Sincronización, Azure Files, Blob Storage, edición remota y renombrado no están
admitidos.

## Publicación

La publicación está limitada a App Service y Functions mediante ZIP y Azure
CLI. Go inspecciona manifiestos y deriva una estrategia revisable; el navegador
no construye órdenes. Antes de publicar se validan el destino, el contexto,
la ranura, la estrategia, la huella de compilación y la confirmación de riesgo.

El progreso usa hitos. Solo el empaquetado puede mostrar porcentaje basado en
bytes del ZIP. Compilación, Azure CLI, transferencia y verificación usan
progreso indeterminado. El 100 % aparece únicamente cuando el resultado final
está confirmado. La comprobación HTTP es opcional y se limita a un origen HTTPS
verificado.

Docker, restauración automática, Azure Files y publicación en otros destinos
no tienen una ruta ZIP segura y no se exponen.

## Configuración, métricas, registros y costos

- La configuración de App Service/Functions se lee con Azure CLI y se escribe
  por REST usando `az rest --body @-`. Los valores no van en argumentos ni
  archivos temporales de la aplicación.
- Azure Monitor, Kudu, configuración y registros se solicitan solo para las
  familias admitidas. Un tipo o `kind` Web desconocido queda como solo lectura
  incompatible con estos endpoints; no se convierte en Functions por el nombre.
- Cost Management puede consultar el alcance de suscripción o grupo. Su URL
  Resource Manager se obtiene con `az cloud show` y debe coincidir con la
  allowlist oficial, incluida la nube soberana activa.
- Ausencia de datos, permiso denegado y dato ausente se muestran por separado.
  Presupuestos, alertas y previsión avanzada siguen fuera del alcance.

## Historial, cancelación y cierre

`ListOperations` carga trabajos en memoria restaurados desde SQLite y el
historial de `Motor.Snapshots()`. Un trabajo pendiente, ejecutándose o con
cancelación solicitada al reiniciar pasa a **estado incierto** y no se relanza.

Cancelar interrumpe la espera local. No confirma que el proceso remoto terminó.
La UI conserva el mensaje y el problema técnico. Al cerrar, Wails muestra un
diálogo si hay trabajos pendientes, ejecutándose o con cancelación solicitada;
el cierre silencioso está prohibido.

## Enlaces externos

No hay apertura directa con `target="_blank"`. `OpenExternalURL` de Go admite
solo HTTPS hacia `portal.azure.com`, documentación Microsoft y el host HTTPS
verificado del recurso. JavaScript, HTTP, usuario embebido, puertos no estándar
y hosts maliciosos se rechazan.

## SQLite

SQLite guarda preferencias, favoritos, recientes, perfiles sin credenciales,
operaciones y eventos. No guarda tokens, SAS, claves ni valores privados. Los
límites predeterminados conservan hasta **200 operaciones** y **5000 eventos**.
Se rota al inicio, después de preferencias y publicaciones/operaciones, y al
finalizar trabajos. Un error de persistencia o rotación se expone como estado
degradado o advertencia; no se presenta como éxito oculto.

## Límites externos

Las pruebas automáticas usan dobles locales y no acreditan conectividad,
permisos, cuota, red privada, precio ni comportamiento real de Azure. Deben
validarse por separado las mutaciones de cada proveedor, las nubes soberanas,
los certificados, la firma/notarización, accesibilidad visual y matrices
Windows/Linux/macOS.
