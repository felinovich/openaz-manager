# Manual de OpenAz Manager

## Primera conexión

1. Instale Azure CLI mediante su guía oficial y abra OpenAz Manager.
2. **Inicio** muestra si `az` fue localizado, su versión, conectividad y las
   sesiones disponibles. Si falta, puede abrir el instalador oficial y pulsar
   **Reintentar**.
3. Pulse **Iniciar sesión**. Azure CLI puede usar navegador o código de
   dispositivo; OpenAz Manager no solicita ni guarda una contraseña.
4. En **Preferencias**, elija una suscripción. Cuenta y directorio se derivan y
   se vuelven a validar; OpenAz no cambia la cuenta predeterminada global.
   Una sesión vencida ofrece reautenticación, sin guardar secretos.
5. Si no existen suscripciones o permisos, la pantalla indica la causa real.
   No se cargan recursos de reserva.

## Crear un recurso

1. En el ámbito adecuado pulse **Crear**.
2. Complete nombre, región, plan y dependencias. La restricción del nombre se
   valida antes de continuar.
3. Revise el resumen visible de cuenta, suscripción, grupo, nombre y destino.
   No se presenta una estimación de costo confirmada si Azure no la devolvió.
4. Confirme la operación. El panel **Operaciones** muestra la entrada y permite
   copiar los detalles depurados.
5. Al terminar, la aplicación vuelve a consultar el recurso. Un error mantiene
   el contexto y no repite automáticamente una escritura ambigua.

## Publicar un proyecto

1. Desde un App Service, Functions o destino compatible pulse **Publicar**.
2. Elija una carpeta o paquete. OpenAz Manager inspecciona manifiestos y no
   ejecuta código del proyecto durante la detección.
3. Seleccione cuenta, suscripción, grupo, servicio, ranura y entorno. El destino
   se vuelve a validar aunque el perfil se haya guardado antes.
4. Revise comando, argumentos, salida y exclusiones. Se excluyen `.env`,
   credenciales, metadatos de control de versiones y resultados anteriores.
5. Revise el manifiesto, tamaño y verificación de salud. La sustitución de una
   ranura o una publicación de producción requieren confirmación explícita.
6. En **Progreso**, compilación, CLI y verificación usan indicador
   indeterminado. Solo el empaquetado tiene porcentaje de bytes reales; el
   100 % aparece al confirmar el resultado. Cerrar la ventana no cancela.
7. Un `200` confirma salud; `503`, una espera agotada y la verificación omitida
   son resultados diferentes. Un fallo de salud no implica que la versión
   anterior siga activa.

## Trabajar con archivos

El explorador mantiene paneles local y remoto independientes. Después de
elegir una raíz local, puede navegar y descargar o subir archivos cuando el
recurso App Service/Functions tiene un endpoint Kudu oficial validado. Si el
servicio no informa un host SCM admitido, se muestra el error y no se intenta
usar un dominio derivado del nombre. La carga remota exige confirmación y una
versión base si el destino ya existe. Una operación no se marca completa sin la
respuesta HTTP final.
La UI confirma la ETag visible y Go vuelve a listar inmediatamente antes de
enviar. Un 412 indica que el archivo cambió y exige actualizar el listado.

Las transferencias muestran bytes y porcentajes reales cuando Kudu informa el
tamaño; antes usan progreso indeterminado. Si Kudu o el destino son
inaccesibles, OpenAz conserva el error. La sincronización, Azure Files, Blob,
renombrado remoto y conflictos avanzados no están disponibles todavía.

## Archivos de configuración

Los valores permanecen ocultos. La edición admite cambios y marcado por ranura,
con contexto del destino. Los valores se envían a través de stdin a
`az rest --body @-` y no aparecen en argumentos ni archivos temporales. No se
ejecuta ni importa automáticamente el contenido de un `.env`.

## Registros y métricas

**Registros** muestra el historial de despliegues real del servicio, la fecha
UTC y el detalle técnico copiable.
**Métricas** se muestra solo para App Service y Functions y no sustituye un dato
ausente por cero. **Costos** usa el Resource Manager validado de la nube activa
y distingue moneda, fecha, falta de permisos y series vacías. Presupuestos y
previsiones complejas siguen fuera del alcance.

## Recuperación

Después de una publicación puede abrir el sitio, revisar registros y consultar
de nuevo el estado. La restauración automática no se muestra: requiere una
versión o ranura válida que el proveedor pueda identificar.

## Perfiles

Un perfil guarda proyecto, destino e instrucciones no secretas en SQLite. Puede
eliminarlo desde **Publicar**. Al reutilizarlo, la suscripción, la ranura y los
permisos se vuelven a validar; ninguna confirmación de riesgo se hereda.

## Preferencias

Puede elegir tema, modo compacto, notificaciones, desplazamiento del panel y la
suscripción activa. La base rota por defecto a 200 operaciones y 5000 eventos.
No hay control de idioma ni de tamaño de ventana persistente en esta versión.
Los atajos son:

- `Ctrl/Cmd+K`: buscar recursos.
- `F5`: actualizar.
- `Escape`: cerrar diálogos sin confirmar.
- `Enter`: abrir la selección.

## Datos locales y desinstalación

Las preferencias y el historial limitado están en el directorio privado
indicado en el README. Eliminar la aplicación no elimina los datos de forma
automática. Para desinstalar, quite el ejecutable y, si lo desea, ese directorio.
No elimine la caché de Azure CLI como parte de este proceso. Cerrar sesión afecta
a otras herramientas que usan la misma CLI; OpenAz lo confirma antes.

## Cierre con operaciones activas

Si hay trabajos pendientes, en ejecución o con cancelación solicitada, Wails
pregunta antes de cerrar. Continuar con el cierre detiene la espera local, pero
no demuestra que Azure canceló el proceso remoto. Tras reiniciar, los trabajos
interrumpidos aparecen como inciertos y no se relanzan.

Los datos locales no incluyen tokens de acceso, valores de secreto, SAS ni
contraseñas. La extensión y el formato de la base pueden cambiar entre
versiones de desarrollo; realice una copia si necesita conservar perfiles.
