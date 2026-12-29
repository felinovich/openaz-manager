# OpenAz Manager

OpenAz Manager es un gestor gráfico local, libre y no oficial para Microsoft
Azure, creado por **Felmabit**. Usa Go y Wails 2 para la lógica privilegiada,
SvelteKit con salida estática para la interfaz y SQLite para estado privado.
Azure CLI (`az`) es el motor local de las integraciones con Azure.

La aplicación instalada no necesita Node.js ni un servidor web. La distribución
no contiene modo demostración: sin Azure CLI, sesión o permisos muestra el
diagnóstico y un estado vacío real. Los dobles sintéticos se limitan a las pruebas
automatizadas.

## Contenido

- [Encargo completo](PROMPT.md) y [reglas de implementación](AGENTS.md)
- [Interfaz y referencias](DESIGN.md)
- [Funciones y comportamiento](docs/funciones.md)
- [Arquitectura e integraciones](docs/arquitectura.md)
- [Preparación y distribución](docs/instalacion.md)
- [Pruebas de aceptación](docs/pruebas.md)
- [Verificación ejecutada](VERIFICACION.md)
- [Manual de usuario](docs/manual.md)
- [Licencias de terceros](THIRD_PARTY_NOTICES.md)
- [Licencia GPL v3](LICENSE)

## Abrir el programa

La aplicación puede arrancar sin cuenta Azure:

```sh
npm --prefix frontend ci
npm --prefix frontend run build
go run .
```

El navegador de Vite sin Wails muestra un diagnóstico y rechaza las operaciones;
no sustituye la falta de backend con recursos ficticios. Para compilar el
paquete de escritorio:

```sh
go run github.com/wailsapp/wails/v2/cmd/wails@v2.17.6 build
```

Para abrir un binario ya compilado:

```sh
# macOS
open build/bin/OpenAz\ Manager.app

# Linux
./build/bin/openaz-manager

# Windows (PowerShell)
.\build\bin\openaz-manager.exe
```

La ubicación real de los artefactos se registra en `VERIFICACION.md`.

## Uso real con Azure

1. Instale [Azure CLI](https://learn.microsoft.com/cli/azure/install-azure-cli)
   y compruebe `az version`.
2. Abra OpenAz Manager. En **Inicio** pulse **Iniciar sesión**; el flujo interactivo
   de `az login` sigue siendo propiedad de Azure CLI.
3. En **Preferencias**, elija una suscripción. Su cuenta y directorio se
   derivan y se vuelven a validar; OpenAz no ejecuta `az account set`. El
   inventario y los datos locales quedan aislados por ese contexto.
4. Revise el destino y el impacto antes de confirmar una acción. Eliminar un
   grupo exige escribir su nombre exacto.
5. Use **Publicar** para detectar el proyecto, preparar el destino, revisar el
   paquete y confirmar explícitamente. OpenAz ejecuta una estrategia derivada
   de los manifiestos, crea el ZIP en su directorio privado, consulta Azure
   después de desplegar y puede comprobar una ruta HTTPS.

Las sesiones se comparten con Azure CLI. Cerrar sesión afecta otras aplicaciones
que usen esa CLI local y la aplicación lo advierte antes de la acción.

## Desarrollo

Requisitos fijados: Go 1.27 conforme a `go.mod`, Node.js 22, npm conforme al
`package-lock.json` y Wails 2.17.6.

```sh
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.6
npm --prefix frontend ci
npm --prefix frontend run check
npm --prefix frontend test
npm --prefix frontend run build
go test -race ./...
go vet ./...
go run github.com/wailsapp/wails/v2/cmd/wails@v2.17.6 build
```

También puede ejecutar `make check` y `make build`. En Linux instale las
dependencias nativas indicadas por `wails doctor`; si el sistema usa WebKitGTK
4.1, ejecute `wails dev -tags webkit2_41` y
`wails build -tags webkit2_41`. No se instala ninguna extensión de Azure CLI
sin confirmación.

### Visual Studio Code

Instale las extensiones recomendadas de Go y Svelte. Antes del primer uso,
ejecute **Tareas: Ejecutar tarea > OpenAz: instalar dependencias**.

- Pulse `F5` y seleccione **OpenAz: depurar diagnóstico sin cuenta** para
  comprobar los estados reales cuando no haya una sesión utilizable.
- Seleccione **OpenAz: depurar con Azure CLI local** para usar la sesión local
  de Azure CLI. Las operaciones que pueden modificar Azure conservan la
  confirmación explícita de la aplicación.
- Use **OpenAz: desarrollar con Wails** para recarga durante desarrollo.
- Use **OpenAz: compilar aplicación** con `Ctrl/Cmd+Mayús+B`.

Durante desarrollo, `wails dev` integra la salida estática y los enlaces Go a
TypeScript. Los enlaces bajo `frontend/src/lib/wailsjs` son generados por Wails y
no se editan manualmente.

## Arquitectura de seguridad

- El navegador solo recibe métodos tipados y operaciones de alcance limitado.
- No existe una consola del sistema ni ejecución arbitraria desde la interfaz.
- Azure CLI se invoca con `os/exec`, argumentos separados, semáforo de
  concurrencia y cancelación; no hay interpolación
  en `cmd`, PowerShell o un shell.
- Las escrituras requieren una confirmación emitida por el usuario. Las pruebas
  sustituyen `az` por un ejecutable local y bloquean el acceso real.
- SQLite guarda metadatos, no tokens, claves, SAS, cadenas de conexión ni valores
  privados.
- Las rutas locales pertenecen a una raíz elegida mediante el diálogo nativo;
  las rutas Kudu se validan y se envían con ETag cuando hay una versión base.
- La vista previa no ejecuta HTML ni contenido remoto.
- Los enlaces externos pasan por un binding Go con allowlist HTTPS; no existe
  apertura directa desde el HTML ni ejecución de contenido remoto.

## Estado y datos locales

La base se crea en el directorio privado de configuración del sistema:

- macOS: `~/Library/Application Support/OpenAz Manager/`
- Linux: `$XDG_CONFIG_HOME/openaz-manager/` o `~/.config/openaz-manager/`
- Windows: `%APPDATA%\\OpenAz Manager\\`

El archivo contiene preferencias, favoritos, recientes, perfiles sin
credenciales e historial limitado de operaciones. Se conservan como máximo 200
operaciones y 5000 eventos por defecto y se rota al inicio, después de
preferencias/operaciones y al finalizar trabajos. No borre la caché de Azure
CLI para recuperar una cuenta; use el flujo de cierre o inicio de sesión.

## Pruebas

Las pruebas automáticas usan dobles locales y datos sintéticos confinados a
archivos de prueba. Nunca deben
generar cargos ni modificar Azure. Los casos de aceptación y sus limitaciones
están documentados en `VERIFICACION.md`; una prueba simulada no acredita
conectividad, permisos ni funcionamiento de un servicio real.

## Distribución

GitHub Actions compila de forma nativa en Windows, macOS y Linux. La matriz no
publica versiones ni despliega infraestructura. Los binarios locales se
encuentran en `build/bin/`. La firma de código, notarización y publicación de
paquetes no están automatizadas y quedan como trabajo previo a una entrega
pública.

## Limitaciones actuales

- No se ejecutó una operación contra Azure durante el desarrollo. Los
  adaptadores están cubiertos con CLI locales falsos y servidores HTTP de
  prueba; la autorización, redes privadas, cuota, compilación remota y
  disponibilidad real deben validarse en la cuenta del usuario.
- Kudu admite listado, lectura/descarga y subida con ETag únicamente cuando
  Azure comunica un host SCM oficial compatible con la nube y con el
  sitio/ranura. Si el endpoint no es validable, la interfaz informa el error.
  Renombrado remoto, sincronización bidireccional, Blob Storage, Azure Files y
  revisión de conflictos avanzados siguen fuera de esta versión.
- La publicación ZIP está expuesta para App Service y Functions. Las estrategias
  se derivan y revisan en Go, pero cada proveedor y arquitectura requiere
  validación real. Docker no se publica mediante esa ruta.
- Existen adaptadores CLI para Container Apps, VM, Storage, redes y Key Vault,
  aunque sus flujos de interfaz no cubren restauración, certificados, discos,
  NSG/subredes ni todas las mutaciones de cada proveedor. La creación de bases
  de datos está bloqueada por falta de un canal seguro para la contraseña.
- Los historiales restaurados pueden quedar en estado incierto; no se relanzan.
  Cerrar con trabajos activos pregunta explícitamente y no afirma la
  cancelación del proceso remoto.
- Kudu puede estar desactivado, bloqueado por red privada o requerir permisos
  adicionales; OpenAz informa ese error real y no ofrece datos de sustitución.

## Licencia

Código propio bajo SPDX `GPL-3.0-only`; consulte `LICENSE`. Dependencias y
atribuciones en `THIRD_PARTY_NOTICES.md`. Microsoft Azure, Azure CLI y sus
marcas pertenecen a sus titulares. OpenAz Manager no es un producto oficial de
Microsoft.

## Referencias de diseño originales

Las capturas permanecen fuera del ejecutable y conservan el historial de diseño:

![Resumen](referencias/resumen.png)
![Archivos](referencias/archivos.png)
![Publicación](referencias/publicacion.png)
![Progreso](referencias/progreso.png)
