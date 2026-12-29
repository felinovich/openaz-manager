# Criterios de aceptación

Usa un ejecutable az de prueba y servidores HTTP locales con respuestas ficticias. Bloquea el acceso accidental a Azure en la automatización. Comprueba el recorrido completo desde la interfaz hasta el adaptador y la respuesta, además de probar funciones aisladas. Entrega evidencia por fila.

| Caso | Prueba y resultado esperado |
|---|---|
| Inicio | Sin az se muestra ayuda funcional. Sesión vencida permite reautenticación. Sin suscripciones no aparecen recursos inventados. |
| Aislamiento | Dos cuentas con recursos de nombre idéntico y operaciones simultáneas conservan el destino correcto. Cambiar de pestaña no redirige una escritura. |
| Inventario | Paginación, filtro, favoritos persistentes, respuesta tardía y error parcial de un proveedor sin bloquear el resto. |
| Recursos | Para cada familia de funciones.md probar formulario, validación, resumen, cancelación sin efectos, éxito, lectura posterior y denegación de acceso. Verificar que eliminar grupo exige nombre correcto. |
| App Service | Acciones de estado, cambio de ranura, variables, restricciones, dominio, certificados y escalado reflejan respuesta del proveedor. Ningún secreto figura en el historial. |
| Archivos | Probar rutas con tildes y espacios, carpetas vacías, archivos grandes, colisión, edición concurrente, solo lectura, Kudu inaccesible, interrupción y reintento. Un vínculo a una ruta externa no permite salir de la raíz autorizada. |
| Publicación | Un proyecto de prueba por tecnología. Verificar contenido del paquete, exclusiones y arranque esperado. Cancelar revisión no publica. Un perfil conservado vuelve a validar la suscripción y la ranura. |
| Progreso | Probar compilación fallida, transferencia parcial, operación remota pendiente, cierre del diálogo, reapertura, reinicio y registros masivos. Sin duplicados ni bloqueo. |
| Resultado | Simular implementación correcta con /salud 200, respuesta 503, espera agotada y verificación desactivada. Distinguir resultados. Restaurar solo con versión válida confirmada. |
| Métricas y costos | Probar moneda, período, series vacías, falta de permisos, datos atrasados, presupuesto y alerta. |
| Resiliencia | Probar desconexión, 401, 403, 404, 409, 412, 429, 5xx, JSON inválido y extensiones ausentes. No repetir escrituras inciertas. |
| Seguridad | Usar secretos sintéticos y revisar historial, registros, SQLite, mensajes, vista previa, portapapeles de comandos y exportaciones. Probar argumentos especiales sin ejecución secundaria. |
| Diseño | Capturar las cuatro vistas a 1584 × 992 y comparar con referencias. Revisar 1280 × 800 y 1024 × 720, escalado alto, tema oscuro, navegación por teclado y foco. |
| Distribución | Construir por sistema y comprobar apertura sin servidor de desarrollo. Informar por separado compilación, ejecución gráfica y pruebas con Azure real. |

## Recorrido de prueba local

Ejecutar los dobles con `go test ./...` y `npm --prefix frontend test`. El
recorrido Go crea una carpeta relativa al repositorio, un ejecutable `az` local,
cuenta, grupo y App Service sintéticos. Nunca se consulta Azure. Prueba el
inventario con contexto completo, la verificación posterior a una acción, el
inicio/detención de trabajos, una publicación Go compilada realmente, un ZIP,
una respuesta HTTP local, Kudu con `httptest`, transferencia de bytes y
configuración transmitida en archivo privado sin secretos en argumentos.

En VERIFICACION.md anotar por caso el sistema, comando o recorrido, evidencia, resultado y limitación. Una prueba simulada satisfactoria no acredita conectividad real. Dejar las comprobaciones reales pendientes para un entorno autorizado.
