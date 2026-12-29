# Diseño de escritorio

Usa las imágenes originales como guía de proporciones y jerarquía. Construye controles reales. No uses las capturas de fondo. Los números siguientes son aproximaciones para una ventana de 1584 × 992 píxeles lógicos.

| Referencia | Composición que debe conservarse |
|---|---|
| [Resumen](referencias/resumen.png) | Barra superior de 52 px, explorador de 344 px, ruta y título con estado y entorno, Publicar a la derecha, acciones y pestañas. Información en dos columnas y gráficas de CPU y memoria con intervalo común. |
| [Archivos](referencias/archivos.png) | Mismo marco y recurso activo. Acciones compartidas, paneles iguales con navegación independiente, selección azul y cola inferior con dirección y resultado. |
| [Publicación](referencias/publicacion.png) | Fondo atenuado y diálogo de hasta 1088 px. Indicador de cuatro pasos, dos fichas de resumen, opciones, advertencia y pie fijo. |
| [Progreso](referencias/progreso.png) | Misma ventana. Destino y reloj, barra, cinco estados, consola oscura, desplazamiento automático y ejecución en segundo plano. |

## Sistema visual

- Fondo blanco, explorador #F2F6FC, texto #101828, secundario #475569, borde #CBD5E1, acción #005FEA, selección #DCEBFF, consola #09132B. Verde para éxito, ámbar para producción o advertencia y rojo para fallos. Combina texto e icono con el color.
- Tema oscuro con fondo #101621, panel #192333, texto #F1F5F9, selección #183D68 y acento #75B5FF. Seguir el sistema o forzar un tema. Verifica contraste y foco visible.
- Tipografía del sistema, títulos 24–32 px, secciones 18–20 px, controles 14–16 px, consola monoespaciada. Espaciado en múltiplos de 4, bordes de 1 px, radios de 6–12 px. Iconos vectoriales coherentes, originales o con licencia compatible.
- Componentes compartidos para árbol, tabla virtualizada, pestañas, paneles divisibles, fichas de estado, diálogo, asistente, registro, notificación y confirmación. Conserva tamaños por ventana. Al cambiar de recurso no pierdas operaciones abiertas.
- En ventanas estrechas permite ocultar el árbol, contraer el panel inferior, apilar fichas y alternar Local/Remoto. Evita texto cortado a escala de 150 % o 200 %. Desplaza el cuerpo del diálogo con las acciones accesibles.
- Ctrl/Cmd+K abre búsqueda, F5 actualiza, Escape cierra diálogos sin confirmar, Enter abre selección. Navegación con flechas, etiquetas accesibles, foco atrapado y restaurado en diálogos, compatibilidad con movimiento reducido.
- Otras pantallas siguen el mismo marco. Inicio sin cuenta con diagnóstico e inicio de sesión. Listas con filtros y botón Crear. Formularios con resumen previo. Fallos con causa, acción y detalle copiable. Sin datos muestra la razón y la siguiente acción. Nunca muestres cero como sustituto de una métrica desconocida.
