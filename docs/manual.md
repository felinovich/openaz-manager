# Manual de OpenAz Manager

## Primera conexión

1. Instale Azure CLI mediante su guía oficial y abra OpenAz Manager.
2. **Inicio** muestra si `az` fue localizado, su versión, conectividad y las
   sesiones disponibles. Si falta, puede abrir el instalador oficial y pulsar
   **Reintentar**.
3. Pulse **Iniciar sesión**. Azure CLI puede usar navegador o código de
   dispositivo; OpenAz Manager no solicita ni guarda una contraseña.
4. Elija cuenta, directorio y suscripción. Una sesión vencida conserva el estado
   de los formularios sin sus secretos y ofrece reautenticación.
5. Si no existen suscripciones o permisos, la pantalla indica la causa real.
   No se cargan recursos de demostración en una sesión real.

## Crear un recurso

1. En el ámbito adecuado pulse **Crear**.
2. Complete nombre, región, plan y dependencias. La restricción del nombre se
   valida antes de continuar.
3. Abra **Revisar impacto** para confirmar cuenta, suscripción, grupo,
   identificador y efecto operativo o costo posible.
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
6. En **Progreso**, los cinco hitos distinguen preparación, transferencia,
   implementación y estado de salud. Cerrar la ventana no cancela el trabajo.
7. Un `200` confirma salud; `503`, una espera agotada y la verificación omitida
   son resultados diferentes. Un fallo de salud no implica que la versión
   anterior siga activa.

## Trabajar con archivos

El explorador mantiene paneles local y remoto independientes. Puede navegar,
seleccionar varios elementos, subir, descargar, crear carpetas, editar texto o
sincronizar. Antes de sobrescribir, compare ruta, tamaño, fecha y, si es
necesario, contenido.

Las transferencias conservan una cola con reintento por elemento. La
sincronización no borra por defecto. Si Kudu o el almacenamiento son
inaccesibles, solo se desactivan las operaciones que dependen de ellos.

## Archivos de configuración

Los valores permanecen ocultos. Agregar, editar, copiar, importar un `.env` o
eliminar una clave presenta primero las diferencias. Puede marcar una variable
por ranura y exportar con secretos omitidos. No hay ejecución del contenido de
un archivo `.env`.

## Registros y métricas

**Registros** muestra el origen, la fecha UTC y el detalle técnico copiable.
**Métricas** exige período, unidad y granularidad; no sustituye un dato ausente
por cero. **Costos** distingue moneda, fecha de actualización, falta de permisos,
series vacías, previsión, presupuesto y alerta.

## Recuperación

Después de una publicación puede abrir el sitio, revisar registros, reintentar
la comprobación o restaurar una versión válida. La restauración solo aparece
cuando hay un paquete, una ranura o una revisión recuperable y siempre solicita
confirmación.

## Perfiles

Un perfil guarda proyecto, destino e instrucciones no secretas. Puede
duplicarlo o eliminarlo desde el menú de **Publicar**. Al reutilizarlo, la
suscripción, la ranura y los permisos se vuelven a validar; ninguna
confirmación de riesgo se hereda.

## Preferencias

Puede elegir tema del sistema, claro u oscuro, idioma inicial, límites del
historial y visibilidad del panel inferior. Los tamaños de la ventana se
conservan localmente. Los atajos son:

- `Ctrl/Cmd+K`: buscar recursos.
- `F5`: actualizar.
- `Escape`: cerrar diálogos sin confirmar.
- `Enter`: abrir la selección.

## Datos locales y desinstalación

Las preferencias y el historial limitado están en el directorio privado
indicado en el README. Eliminar la aplicación no elimina los datos de forma
automática. Para desinstalar, quite el ejecutable y, si lo desea, ese directorio.
No elimine la caché de Azure CLI como parte de este proceso.

Los datos locales no incluyen tokens de acceso, valores de secreto, SAS ni
contraseñas. La extensión y el formato de la base pueden cambiar entre
versiones de desarrollo; realice una copia si necesita conservar perfiles.
