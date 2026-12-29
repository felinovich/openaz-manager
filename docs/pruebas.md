# Criterios de aceptación

Las pruebas automáticas usan un ejecutable `az` de prueba y servidores HTTP
locales con respuestas ficticias. No deben modificar Azure ni generar cargos.
La tabla siguiente es la matriz objetivo; una fila no se considera verificada
hasta que `VERIFICACION.md` contenga un comando y evidencia ejecutados.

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

## Cobertura automatizada vigente

Ejecutar:

```sh
go test -race ./...
go vet ./...
npm --prefix frontend run check
npm --prefix frontend test
npm --prefix frontend run build
git diff --check
```

La cobertura local focalizada incluye:

- selección de suscripción persistida sin `az account set`, aislamiento de
  inventario y diagnóstico posterior;
- refresh App Service que espera la consulta real y propaga su error o demora;
- capacidades estables por familia y ausencia de acciones de estado en grupos,
  Storage, redes y Key Vault;
- ruta/ETag de Kudu, validación previa, `If-Match`, `If-None-Match` y traducción
  visible del conflicto 412;
- publicación con porcentaje solo durante bytes reales de ZIP e indeterminación
  durante compilación, CLI y verificación;
- restauración a estado incierto, historial sin relanzamiento y detección de
  trabajos activos para el diálogo de cierre;
- Resource Manager validado contra endpoints oficiales, con nube china y
  endpoint falso local;
- reducer de contexto/logout, historial y rutas de carga por familia;
- allowlist HTTPS para portal, documentación y host del recurso;
- rotación SQLite con límites no sensibles.

Los dobles no prueban permisos, red, cuota, coste, certificados, mutaciones
reales ni disponibilidad del proveedor. En `VERIFICACION.md` se debe anotar
por separado cualquier validación con Azure real y autorizada.
