# Requisitos: qué se ha hecho

Fuentes: el documento Word de requisitos y la conversación posterior de ChatGPT. Cuando se contradicen manda la conversación, por ser más reciente. Ninguno de los dos se publica con el código. Qué prueba comprueba cada requisito: [PRUEBAS.md](PRUEBAS.md).

**Estado**: Sí = hecho. Parcial = falta lo que se indica. Cambiado = la conversación decidió otra cosa. No = no está.

## Cambios decididos en la conversación

| Tema | Documento Word | Aplicación |
|---|---|---|
| Datos del adoptante | Expediente con contacto, vivienda y DNI | Ninguno. Solo van en el contrato en papel; se guarda el número de contrato. Las notas de adopción rechazan DNI, teléfonos y correos |
| Seguimiento | Cada 4 meses | A los 3, 6 y 12 meses, y se cierra |
| Perfiles | Varios, con veterinario | Administrador y cuidador. El veterinario es externo: se anota lo que comunica. Un cuidador puede tener autorización interna para excepciones |
| Proveedores | Registro de proveedores | No se registran |
| Exportación | CSV y PDF | Excel y PDF. CSV queda para más adelante |

## Requisitos funcionales

| Requisito | Estado | Detalle |
|---|---|---|
| RF-001 Usuarios, RF-002 Acceso | Parcial | Cuentas, permisos y auditoría de cambios. No se registra quién consulta una ficha |
| RF-003 Ficha, RF-004 Microchip | Sí | El titular del chip no se guarda, por privacidad |
| RF-005 Ingreso | Parcial | Fecha sin hora. «Quién lo entrega» es un texto libre opcional |
| RF-006 Estado | Parcial | La acogida se ve por la ubicación (casa de acogida), no como un estado |
| RF-007 Historial clínico | Sí | No se puede modificar ni borrar; se corrige con otra anotación |
| RF-008 Estado sanitario, RF-009 Restricciones | Parcial | Sospecha, expuesto, confirmado, medidas y alta. No hay etiquetas propias para «crónico estable» o «recuperación» |
| RF-010 Conducta, RF-011 Convivencia | Sí | |
| RF-012 Espacios, RF-013 Asignación | Sí | Dos niveles: espacio y jaula |
| RF-014 Movimientos, RF-015 Ocupación | Sí | |
| RF-016 Buscador, RF-017 Ficha adoptable | Sí | |
| RF-018 Solicitudes | Cambiado | Expediente sin datos personales |
| RF-019 Evaluación, RF-020 Citas | Parcial | Citas con fecha y avisos; sin calendario |
| RF-021 Dos citas, RF-022 Transporte | Sí | Con periodo de reflexión configurable (7 días) |
| RF-023 Contrato, RF-025 Entrega | Cambiado | Se imprime y firma en papel. La copia firmada no se sube |
| RF-024 Donación de adopción | Parcial | Apunte separado del contrato; no genera recibo |
| RF-026 Titularidad, RF-027 Avisos | Parcial | AIAC y censo por separado, aviso desde 15 días antes y crítico al vencer. Se anota la fecha, sin adjuntar prueba |
| RF-028 Seguimiento | Cambiado | 3, 6 y 12 meses |
| RF-029 Incidencias | Parcial | Como observaciones, notas de seguimiento y devolución; sin gestión propia |
| RF-030 Donación monetaria | Parcial | Sin ficha de donante ni agradecimiento |
| RF-031 En especie, RF-032 Inventario | Sí | Lotes y caducidad; gasta primero lo que antes caduca. Sin datos del donante |
| RF-033 Compras | Cambiado | Prioridades y recepción parcial, sin proveedores |
| RF-034 Informes | Sí | |
| RF-035 Documentos | Sí | Imágenes y PDF de hasta 25 MB |
| RF-036 Auditoría | Sí | Quién, cuándo, qué, y el valor anterior y el nuevo. No se puede modificar ni borrar desde la aplicación |
| RF-037 Exportación | Parcial | Economía en Excel y PDF. Fichas, contrato y pedidos se imprimen desde el navegador |
| RF-038 Búsqueda global | Cambiado | Nombre, microchip y contrato; sin adoptantes ni proveedores |
| RF-039 Alertas | Sí | Pantalla «Hoy» |
| RF-040 Protocolos | Sí | Versión, vigencia y aprobador; el texto anterior queda en la auditoría |

## Reglas de negocio

RN-01 a RN-10, RN-13 y RN-14 están aplicadas. RN-02 y RN-05 actúan al ubicar un animal; las excepciones sanitarias o de conducta exigen motivo, fecha de fin y una persona autorizada. RN-06 exige anotar la clínica y la fecha de la consulta. RN-11 usa 30 días, ajustables. RN-12 se sustituyó por 3, 6 y 12 meses. Los plazos legales deben confirmarse con una asesoría.

## Requisitos no funcionales

| Requisito | Estado | Detalle |
|---|---|---|
| RNF-01 Red local, RNF-02 Sin Internet | Sí | |
| RNF-03 Rendimiento | Sí | Con 10.000 animales las pantallas medidas tardan menos de 0,1 s en el equipo de desarrollo |
| RNF-04 Seguridad, RNF-07 Auditoría protegida | Sí | |
| RNF-05 Cifrado | Parcial | HTTPS opcional. Ni los datos ni las copias van cifrados: usa BitLocker o similar |
| RNF-06 Privacidad | Parcial | Datos mínimos por diseño; los textos y registros del RGPD corresponden a la entidad |
| RNF-08 Copias | Parcial | Diaria, verificada y restaurable; sin cifrar |
| RNF-09 Integridad | Sí | |
| RNF-10 Uso, RNF-11 Accesibilidad | Parcial | Castellano, móvil y teclado. Sin catalán ni auditoría formal de accesibilidad |
| RNF-12 Mantenimiento | Sí | |
| RNF-13 Portabilidad | Parcial | La copia es un ZIP con una base SQLite abierta; no hay exportación de animales |
| RNF-14 Varias sedes | No | Una sola sede |
| RNF-15 Recuperación | Sí | Falta poner un SAI |
| RNF-16 Retención | No | Nada se borra automáticamente |
| RNF-17 Documentos | Sí | |
| RNF-18 Importación y CSV | No | |
