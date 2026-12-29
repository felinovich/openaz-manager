# Funciones de la aplicación

## Acceso y navegación

En el primer inicio detecta az, versión, conectividad y sesiones disponibles. Si falta az ofrece instalación guiada mediante el sitio oficial y Reintentar. Permite iniciar sesión mediante el flujo de Microsoft, usar código de dispositivo cuando proceda, seleccionar cuenta, directorio y suscripción, actualizar y cerrar sesión con aviso del alcance sobre la CLI compartida. Si expira la sesión preserva formularios sin secretos y permite reautenticar sin repetir escrituras.

Barra superior con búsqueda por nombre, grupo, tipo y suscripción, notificaciones locales, preferencias y cuenta. Árbol plegable por suscripción, grupo o servicio, carga bajo demanda, favoritos y recientes. Pestañas para recursos simultáneos, menú contextual y apertura segura en el portal. Barra inferior con conexión y versión de az. Panel ajustable con Salida, Terminal, Operaciones y Transferencias. Terminal de órdenes az iniciadas por el usuario con vista previa, salida depurada y copia del comando equivalente cuando sea seguro. No interpretar sintaxis de intérprete del sistema.

## Inventario y acciones

Todo recurso muestra identificador, ubicación, grupo, suscripción, etiquetas y acciones compatibles. Para los tipos siguientes incluye creación mediante formularios específicos con selector de región, nombre, restricciones, plan, dependencias existentes o nuevas, resumen de impacto, posible costo, confirmación y seguimiento. Para tipos desconocidos ofrece detalle de solo lectura y enlace al portal.

| Ámbito | Acciones y vistas |
|---|---|
| Grupos | Crear, listar, editar etiquetas, examinar dependencias y eliminar con inventario previo. |
| App Service | Crear plan y aplicación, abrir sitio, iniciar, detener, reiniciar, publicar, archivos, configuración, historial, registros, métricas, dominios, certificados, escalado, redes y restricciones de acceso. Crear, comparar e intercambiar ranuras indicando origen y destino. |
| Functions | Crear, seleccionar hospedaje y almacenamiento, listar funciones, publicar paquete compatible, configuración, registros, métricas y operaciones de estado admitidas. |
| Container Apps | Crear y elegir entorno, imagen, puerto y acceso, publicar revisión, consultar réplicas, escalar, configurar tráfico, variables y registros. |
| Almacenamiento | Crear cuentas, contenedores y recursos compartidos. Explorar Blob y Azure Files, transferir, gestionar propiedades y niveles disponibles. Enlaces temporales solo bajo solicitud con permisos mínimos, caducidad visible y sin historial. |
| PostgreSQL, MySQL y Azure SQL | Crear servidores y bases compatibles, gestionar acceso de red, capacidad, métricas, política de copias, puntos de restauración y recuperación a destino compatible. Mostrar si exige un servidor nuevo. Editor SQL fuera del alcance acordado. |
| Máquinas virtuales | Crear con imagen, tamaño, red y clave pública. Iniciar, reiniciar, detener y desasignar como acciones distintas. Mostrar direcciones, discos, instantáneas, reglas, métricas y abrir cliente SSH local con verificación del servidor. |
| Redes | Crear y administrar redes virtuales, subredes, IP públicas, grupos y reglas de seguridad. Advertir sobre exposición pública y dependencias. |
| Key Vault | Crear almacenes, listar metadatos de secretos y versiones, gestionar referencias. Nunca revelar valores por defecto. |
| Supervisión y costos | Gráficos con período, unidad y granularidad, solicitudes, fallos, CPU, memoria y registros. Costos por período, servicio y grupo, comparación mensual, moneda, fecha del dato, previsión si existe, presupuestos y alertas. Distinguir falta de permisos y ausencia de datos. |

Para eliminar, sobrescribir, intercambiar ranuras o modificar producción, muestra destino completo e impacto antes de ejecutar. Solicita nombre exacto al eliminar grupos. No deduzcas el entorno solo del nombre. Distingue ranura principal de etiqueta local. Registra resultado y vuelve a consultar el recurso.

## Configuración y archivos

- Variables y cadenas de conexión ocultas. Permite agregar, editar, eliminar, marcar por ranura, comparar, copiar entre servicios, importar .env sin ejecutar su contenido y exportar con secretos omitidos. Presenta diferencias antes de aplicar, conserva claves no modificadas y advierte de reinicios.
- Explorador local y remoto con rutas editables, subir un nivel, historial, actualizar, ordenar, filtrar, selección múltiple, arrastrar y soltar y menús contextuales. Mostrar nombre, tamaño, modificación y recuento. Subir, descargar, crear, renombrar, eliminar, propiedades, vista previa de imágenes y edición de texto con aviso de cambios sin guardar.
- Comparar por ruta, tamaño y fecha, indicar incertidumbre y permitir verificar contenido. Para sincronizar elegir dirección y previsualizar altas, cambios y conflictos. Por defecto no borrar. Resolver colisiones con omitir, renombrar o reemplazar. Verificar versión antes de sobrescribir. Cola con progreso, velocidad, cancelación y reintento por elemento.
- Si Kudu no está disponible, la red bloquea acceso o el contenido está montado en solo lectura, explicar la causa y desactivar únicamente las operaciones afectadas. Ofrecer nueva publicación cuando corresponda.

## Publicación

El botón principal abre el asistente. Su menú permite elegir, editar, duplicar o eliminar perfiles. Cada perfil vincula proyecto, cuenta, suscripción, grupo, identificador de destino, ranura, compilación, exclusiones y verificación. Volver a validar el destino antes de usarlo. Permitir varios proyectos con cola independiente, límite de concurrencia y exclusión por destino.

1. **Proyecto.** Elegir carpeta o paquete. Detectar tecnología por manifiestos y pedir elección ante ambigüedad. En repositorios múltiples seleccionar subproyecto. Inspeccionar sin ejecutar código.
2. **Destino.** Seleccionar cuenta, suscripción, grupo, servicio existente o nuevo, ranura y entorno. Verificar compatibilidad de sistema, arquitectura, plan, permisos y conectividad disponibles.
3. **Compilación.** Mostrar ejecutable, argumentos, carpeta de trabajo, salida, exclusiones, dependencias y comando de inicio. Permitir ajustar. Excluir secretos, .env, metadatos Git, archivos de credenciales y resultados anteriores. Mostrar manifiesto y tamaño. No ejecutar instrucciones de proyectos desconocidos sin revisión.
4. **Revisión.** Presentar origen y destino, nombre de perfil, verificación opcional con ruta y respuesta esperada, advertencia de producción y botón Publicar ahora. Guardar el perfil sin credenciales. Reutilizarlo con una acción y conservar confirmaciones de riesgo.

| Detección | Preparación recomendada |
|---|---|
| Go, go.mod | Elegir paquete principal, compilar para SO y arquitectura correctos, comprobar dependencias nativas y arranque. Para destinos sin entorno adecuado ofrecer contenedor. |
| .NET, csproj o fsproj | dotnet publish en Release hacia carpeta aislada y verificar versión del entorno. |
| React, Angular, Vue, SvelteKit, Node.js | Identificar gestor por archivo de bloqueo y comandos declarados. Diferenciar sitios estáticos y aplicaciones que necesitan servidor. Validar carpeta final, dependencias y arranque. |
| Python, PHP | Detectar pyproject.toml, requirements.txt o composer.json. Elegir compilación remota compatible o paquete preparado con dependencias y punto de entrada. |
| Java | Detectar Maven o Gradle, identificar JAR o WAR y usar destino compatible. |
| Flutter Web y HTML | Compilar con flutter build web o elegir raíz estática. Comprobar index.html y reglas de navegación. |
| Docker | Revisar contexto, registro, arquitectura, etiqueta y destino. Compilar, subir imagen autorizada y actualizar servicio por referencia exacta. |

Progreso en cinco hitos, desde compilación hasta verificación. Marca lo omitido y lo pendiente. Usa bytes reales o progreso por hitos identificado como estimación. Si Azure no informa porcentaje, usa indicador indeterminado. Mostrar reloj, registro secuencial, pausa visual sin detener la operación, copia, descarga depurada y segundo plano. Cerrar la ventana de progreso no cancela el trabajo. Al salir de la aplicación con operaciones activas advertir del impacto.

Verificar estado remoto y después consultar la ruta configurada con espera limitada. Distinguir publicación correcta, verificación omitida, fallo de despliegue, fallo de salud y estado incierto. Un error de salud no implica que siga activa la versión anterior. Ofrecer abrir sitio, inspeccionar registros, reintentar comprobación y restaurar solo si existe paquete, revisión o ranura válida, previa confirmación. Conservar historial y paquetes opcionales con límites de espacio y limpieza.

## Cobertura vigente

La versión actual conecta inventario, App Service, variables, Kudu para
listado/transferencia, observabilidad, Cost Management y publicaciones
ZIP con Azure CLI y adaptadores Go. Las operaciones que no tienen una ruta
real completa (por ejemplo restauración automática, Azure Files, sincronización
bidireccional y Docker) no presentan éxito simulado: devuelven un error o quedan
<<<<<<< HEAD
excluidas del control. Consulte README.md y VERIFICACION.md para las limitaciones
precisas por proveedor.
=======
excluidas del control. La creación de bases de datos queda bloqueada hasta que
exista un canal seguro para entregar una contraseña recuperable una sola vez;
la creación de VM Linux exige usuario y clave pública SSH explícitos, sin claves
generadas o elegidas de forma oculta. La compilación termina su árbol de procesos
al cancelar, pero no declara un sandbox completo de archivos o red. Consulte
README.md y VERIFICACION.md para las limitaciones precisas por proveedor.
>>>>>>> 40f2606 (Implementar pruebas para la funcionalidad de Kudu y la configuración de aplicaciones en Azure)
