# Registro de cambios

Qué cambia para quien usa la aplicación. Las versiones siguen el formato `mayor.menor.corrección`.

## 1.1.0 (2027-01-01)

### Nuevo

- **PROBAR** e **INSTALAR**: se abre o se instala con doble clic.
- La configuración del servidor se puede guardar en un archivo propio, a partir de una plantilla.
- Guía de uso con capturas, guías de instalación, privacidad, despliegue y publicación, y documentación técnica.
- Pruebas funcionales, de integración y de regresión.
- Revisión automática de datos personales antes de publicar el código.

### Corregido

- Un animal que se perdía durante la cuarentena y volvía quedaba con dos cuarentenas abiertas. Ahora sigue la misma y los días de observación empiezan de nuevo. (R-03)
- Un animal que se perdía estando aislado volvía como «En cuarentena». Ahora sigue figurando «En aislamiento». (R-04)
- Si una copia de seguridad fallaba por la base de datos, el motivo era ilegible. (R-07)

### Privacidad

- El programa ya no lleva dentro las rutas ni el usuario del ordenador donde se creó.

### Al actualizar

No cambia la estructura de los datos. Basta con ejecutar el instalador nuevo.

## 1.0.0 (2027-01-01)

Primera versión.

- **Animales**: ingreso, ficha, microchip, fotos y documentos, estados, salida y reingreso, buscador con filtros.
- **Salud**: historial que no se puede alterar, vacunas y revisiones con aviso, aislamientos, contactos y alta documentada.
- **Espacios**: plano editable, jaulas, plazas, traslados con comprobación de reglas, excepciones autorizadas e introducciones por fases.
- **Adopciones**: expediente sin datos personales, dos citas, contrato en papel numerado, titularidad y seguimientos a los 3, 6 y 12 meses, devoluciones.
- **Inventario y pedidos**: lotes, caducidad, consumos por zona o animal, lista de reposición.
- **Economía**: ingresos, gastos, informes por periodo, Excel y PDF.
- **Administración**: dos perfiles, autorización interna, auditoría, protocolos con versiones, copia diaria verificada y restauración.
- Corregido antes de publicar: la aplicación no arrancaba por unas plantillas que faltaban (R-01) y la ficha mostraba la especie en plural (R-02).
