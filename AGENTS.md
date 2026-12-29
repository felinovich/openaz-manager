# Reglas del repositorio

- El alcance está en docs/funciones.md. DESIGN.md y referencias/ fijan la presentación. Los requisitos de seguridad y el estado real del servicio prevalecen sobre datos ilustrativos.
- Mantén Go y Wails en la rama v2 de Wails. Usa SvelteKit con salida estática, TypeScript strict y comprobación de tipos. Evita dependencias innecesarias. La aplicación instalada no requiere Node ni un servidor web externo para su interfaz.
- Mantén la lógica privilegiada en Go. Expón al navegador integrado solo operaciones tipadas y de alcance limitado. No expongas una consola del sistema ni ejecución arbitraria desde contenido remoto.
- Los componentes de interfaz no construyen comandos. Cada operación incluye contexto de cuenta, suscripción, recurso y entorno. No mezcles recursos homónimos.
- Traduce los errores para el usuario y conserva detalles técnicos depurados. Sin contraseñas almacenadas, telemetría propia, secretos en argumentos visibles, datos privados en capturas ni credenciales en el repositorio.
- Para desarrollo y pruebas automáticas utiliza dobles locales. Ninguna prueba automática debe generar cargos ni modificar Azure. Los cambios operativos desde la aplicación requieren una acción explícita del usuario.
- Evita controles decorativos sin acción. Explica las capacidades no disponibles con el motivo y la solución. No ocultes fallos mediante datos de ejemplo.
- Conserva LICENSE. Usa SPDX GPL-3.0-only para el código propio como interpretación de GPL v3. Revisa compatibilidad y atribuciones antes de distribuir bibliotecas, fuentes e iconos. Mantén los PNG como referencias de diseño fuera del binario. No presentes la aplicación como producto oficial de Microsoft.
- Escribe mensajes, ayuda y documentación en español. Separa las cadenas traducibles. Mantén nombres de comandos, rutas y marcas exactos. No sustituyas la tecnología acordada.
- La aplicación distribuida no tiene modo demostración ni datos de reserva. Los dobles y datos sintéticos existen únicamente en pruebas automatizadas.
- Toda publicación ejecuta una estrategia derivada y revisable: compilación real, paquete, transferencia Azure, comprobación remota y verificación HTTP opcional. No marques una escritura como completa solo porque Azure CLI devolvió cero.
- Kudu usa un token efímero obtenido de Azure CLI; no lo expongas, guardes ni reenvíes fuera del host verificado. Toda ruta local pertenece a una raíz elegida mediante el diálogo del escritorio.
