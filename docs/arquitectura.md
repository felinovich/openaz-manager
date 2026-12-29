# Contratos técnicos

## Estructura propuesta

- main.go y wails.json en raíz. internal/app para métodos públicos, internal/azure para CLI, administración REST, Kudu y almacenamiento. internal/jobs, internal/deploy, internal/files y internal/store para ejecución, publicaciones, transferencias y SQLite.
- frontend/src/lib con componentes, estado y clientes tipados. frontend/src/routes con marco y vistas. Pruebas junto al código y datos sintéticos confinados a pruebas.
- SvelteKit con @sveltejs/adapter-static y página de entrada index.html de reserva, ssr desactivado en el diseño raíz para la interfaz local. Verifica que la salida y el directorio integrado por Go coincidan, por ejemplo frontend/build. Configura wails.json para restaurar dependencias, compilar y usar el servidor local de Vite solo en desarrollo. Comprueba recursos y navegación en el binario sin servidor. Genera enlaces Wails de Go a TypeScript y no edites los generados a mano.
- El contexto de Wails se guarda internamente. Métodos tipados detectan el
  entorno, listan cuentas/suscripciones, seleccionan una suscripción por ID sin
  `az account set`, describen capacidades del adaptador, preparan cambios,
  inician operaciones, consultan historial y solicitan cancelación local.

## Integraciones

| Necesidad | Punto de partida |
|---|---|
| Sesiones | az version, az login, az account list --all, az account show --subscription ID, az logout con cuenta explícita |
| Inventario | az group list, az resource list, az resource show --ids, comandos del proveedor para crear y modificar |
| Aplicaciones | az webapp list/show/start/stop/restart, az webapp config appsettings, az webapp deployment slot, az webapp log tail, az webapp log deployment list/show |
| Publicación | az webapp deploy para ZIP y otros tipos admitidos, estrategia específica para funciones y contenedores |
| Otros servicios | az functionapp, az containerapp, az storage blob, az storage file, az vm, az network, az keyvault, az postgres flexible-server, az mysql flexible-server, az sql |
| Observabilidad | az monitor metrics list y Cost Management; endpoint ARM resuelto por `az cloud show` |

Cada familia de comandos requiere su propio adaptador. Comprueba parámetros con --help y detecta extensiones ausentes. No instales extensiones silenciosamente. Ejemplo de forma de ejecución para App Service, con marcadores que se sustituyen como argumentos separados.

~~~text
az webapp deploy --subscription SUB_ID --resource-group GRUPO --name APP --src-path PAQUETE.zip --type zip --output json
~~~

Agregar --slot solo si corresponde. Colocar los archivos publicables en la raíz del ZIP, sin carpeta envolvente. Comprobar estado final, incluso si la orden inicia una operación asíncrona. Nunca asumir que un sitio acepta cualquier binario.

- Ejecutar en Go con os/exec, contexto cancelable y argumentos independientes. Resolver la instalación desde aplicaciones gráficas, incluso cuando PATH difiera de la terminal. En Windows contemplar az.cmd mediante un adaptador seguro y probado, evitando interpolación en cmd o PowerShell. Probar rutas con espacios, Unicode y metacaracteres. Restringir terminal integrada a operaciones az analizadas y admitidas por el mismo motor. No admitir scripts arbitrarios ni salidas de credenciales. Para compilación local, heredar solo `PATH`, `HOME` y variables no sensibles esenciales; revisar y confirmar en Go los scripts del proyecto. La cancelación termina el árbol mediante grupo de procesos en Unix y Job Objects en Windows. Esto no constituye un sandbox completo del sistema operativo: el aislamiento de red, archivos y privilegios sigue siendo externo y la aplicación debe ejecutarse como usuario no administrador.
- Para consultas estructuradas pedir JSON, separar stderr de stdout y comprobar el código de salida. Para flujos leer ambos canales sin bloquear. No depender de textos localizados. Pasar --subscription donde se admita, comprobar directorio y cuenta. Evitar az account set global durante trabajos concurrentes. Si se exige aislamiento usar contexto CLI separado y autenticado. No copiar cachés de identidad.
- Para REST obtener autorización de Microsoft Entra mediante la sesión de Azure
  CLI solo en Go. `internal/azure/cloud.go` valida `resourceManager` de
  `az cloud show` contra endpoints oficiales antes de Cost Management o
  configuración. No reenviar autorización a otra máquina ni reintentar
  escrituras ambiguas. Los cuerpos privados van por stdin con
  `az rest --body @-`; no se crean archivos de cuerpo ni se incluyen secretos
  en argumentos.
- Para App Service y Functions consultar primero `az webapp show` o
  `az functionapp show` según el `type`/`kind` real. Aceptar un host SCM solo
  si Azure lo comunica, pertenece a la allowlist oficial de la nube y coincide
  con el sitio/ranura. Los dominios SCM de ASE se admiten únicamente con la
  misma comprobación. La construcción directa desde ARM es solo un fallback
  validado; un host SCM no permitido se rechaza. Usar Kudu VFS `/api/vfs/` para
  carpetas y archivos autorizados, `If-None-Match: *` al crear y `If-Match` al
  reemplazar. No forzar autenticación básica. Para almacenamiento usar sus
  interfaces de datos y permisos específicos. No solicitar claves de cuenta
  por defecto.
- Validar rutas canónicas dentro de las raíces elegidas, enlaces simbólicos, nombres reservados, tamaño, codificación y rutas de archivos comprimidos. Transferir por flujo a temporales y finalizar de forma segura. No ejecutar vistas previas HTML ni contenido remoto. Limitar la comprobación de salud al origen verificado de la aplicación por HTTPS.

## Operaciones y datos

Crear un identificador por trabajo. El evento `jobs:update` conserva id,
secuencia, tipo, recurso, estado, hito, porcentaje opcional, bytes, fecha UTC y
mensaje depurado. La cancelación local no confirma el efecto remoto. Al
reiniciar se reconcilian pendientes como inciertos y no se relanzan.
`OnBeforeClose` pregunta si quedan trabajos pendientes, ejecutándose o con
cancelación pedida.

SQLite usa migraciones transaccionales y claves por identidad, suscripción e
ID completo. Conserva por defecto 200 operaciones y 5000 eventos; rota al
inicio, después de preferencias/operaciones y al finalizar trabajos. Los
errores se informan como advertencia o degradación. Excluye tokens, claves, SAS,
cadenas, variables privadas y credenciales. `OpenExternalURL` permite solo
HTTPS hacia hosts Microsoft listados o el host verificado del recurso.

## Documentación de consulta

[Wails 2](https://v2.wails.io/docs/gettingstarted/installation/) · [SvelteKit estático](https://svelte.dev/docs/kit/single-page-apps) · [Azure CLI](https://learn.microsoft.com/cli/azure/) · [Implementación en App Service](https://learn.microsoft.com/azure/app-service/deploy-zip) · [Kudu](https://learn.microsoft.com/azure/app-service/resources-kudu) · [VFS](https://github.com/projectkudu/kudu/wiki/REST-API) · [Cost Management](https://learn.microsoft.com/rest/api/cost-management/)

## Estado real de los adaptadores

- `internal/azure/runner.go` centraliza detección de `az`, argumentos, JSON,
  códigos de error, cancelación, streaming y concurrencia.
- `internal/azure/cloud.go` y `kudu.go` resuelven Resource Manager y el host
  SCM oficial de la nube, obtienen un token efímero y validan ruta, HTTPS y ETag.
- `internal/app/app.go` guarda la raíz local autorizada, prefiere operaciones
  tipadas y ejecuta publicaciones mediante `internal/deploy/build.go` y
  `internal/jobs`.
- La configuración se lee con Azure CLI; la escritura ARM usa stdin y no incluye
  valores secretos en argumentos ni archivos temporales.
- SQLite versión 1 persiste preferencias, favoritos, recientes, perfiles,
  operaciones, eventos y transferencias. La reconciliación marca pendientes
  como inciertos y no repite escrituras al reiniciar.
- Las capacidades de `internal/azure/adapters.go` alimentan pestañas y acciones
  de la interfaz; las operaciones sin formulario quedan deshabilitadas con
  motivo.
- No existe proveedor de demostración ni variable de activación en producción.
