# Preparación y distribución

La instrucción de README.md cubre el uso diario. Esta guía conserva el detalle
de compilación y distribución del proyecto ejecutable.

## Desarrollo

Instala Git, Go estable compatible con la versión elegida de Wails 2, Node.js LTS compatible con SvelteKit y npm. Comprueba las herramientas desde la terminal del editor.

~~~sh
go version
node --version
npm --version
go install github.com/wailsapp/wails/v2/cmd/wails@latest
wails version
wails doctor
~~~

Si wails no aparece, agrega el directorio bin de GOPATH o GOBIN al PATH. Verifica que sea Wails 2. Fija la versión resuelta tanto en el proyecto como en la automatización.

| Plataforma | Preparación nativa |
|---|---|
| Windows | Verificar WebView2 y herramientas de compilación con wails doctor. Comprobar apertura desde Inicio y detección de Azure CLI instalada. |
| macOS | Instalar herramientas de línea de comandos de Xcode con xcode-select --install si faltan. Verificar Apple Silicon e Intel en las arquitecturas distribuidas. Probar apertura desde Finder. |
| Linux | Instalar compilador, pkg-config, GTK 3 y WebKitGTK de desarrollo según distribución. En sistemas con WebKitGTK 4.1 usar la etiqueta webkit2_41 cuando la versión de Wails elegida lo requiera. Probar inicio desde el escritorio. |

Instala [Azure CLI](https://learn.microsoft.com/cli/azure/install-azure-cli) para uso real. Comprueba az version. Las pruebas locales deben funcionar sin sesión. La aplicación ofrecerá inicio de sesión al usuario final.

## Compilación una vez creado el proyecto

Desde la raíz, con go.mod, wails.json y frontend/package-lock.json ya generados. Para el primer desarrollo inicia wails dev y comprueba la generación de enlaces. Incluye en la automatización la generación de enlaces y de archivos estáticos antes de las pruebas que los necesiten.

En Visual Studio Code, instala las extensiones recomendadas de Go y Svelte y
ejecuta la tarea **OpenAz: instalar dependencias**. Después puedes pulsar `F5`
para diagnosticar sin cuenta o usar la integración con Azure CLI, o ejecutar la tarea
**OpenAz: desarrollar con Wails** para usar recarga durante el desarrollo.

~~~sh
npm --prefix frontend ci
wails dev
~~~

Tras cerrar el modo de desarrollo, ejecuta las verificaciones. Configura los scripts check y test para terminar sin interacción.

~~~sh
npm --prefix frontend run check
npm --prefix frontend test
npm --prefix frontend run build
go test ./...
go vet ./...
GOTOOLCHAIN=go1.27.5 ~/go/bin/wails build
~~~

En Linux con la variante 4.1 usa wails dev -tags webkit2_41 y wails build -tags webkit2_41 cuando corresponda. Ajusta también las etiquetas de Go para las pruebas. Documenta las órdenes realmente comprobadas y los binarios de build/bin.

## Entrega

Configura una matriz de compilación nativa en Windows, macOS y Linux. Conserva versiones y archivos de bloqueo. Genera ejecutable de Windows, aplicación .app de macOS y binario para Linux con requisitos de ejecución documentados. Incluye sumas SHA-256, licencia GPL v3, avisos de terceros y código fuente correspondiente con instrucciones reproducibles. Registra si falta firma o certificación. No publiques artefactos ni incluyas credenciales. El manual final debe cubrir primera conexión, creación de un recurso, perfiles, transferencia, lectura de registros, recuperación, ubicación de datos locales y desinstalación.
