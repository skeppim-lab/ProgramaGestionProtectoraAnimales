# Privacidad y protección de datos

Explica qué datos personales maneja la aplicación y qué debe hacer la protectora. Es una guía práctica, no asesoramiento legal: la responsable de los datos es la entidad que la usa, y conviene que lo revise su asesoría.

## 1. En resumen

- Todo se queda en el ordenador de la protectora. La aplicación no envía nada a Internet, ni estadísticas ni avisos.
- **No hay ningún campo para los datos de quien adopta.** Van solo en el contrato en papel. La aplicación guarda el número del contrato.
- Los autores del proyecto no reciben ni pueden ver vuestros datos.

## 2. Qué datos personales puede haber

| Dato | Dónde | Quién lo ve | Recomendación |
|---|---|---|---|
| Nombre y usuario del equipo | Usuarios, y como autor de cada anotación | Todo el equipo | Basta con el nombre de pila |
| Dirección de red desde la que se entra, con fecha | Auditoría | Administradores | |
| Quién entrega un animal | Ingreso, «Quién lo entrega o encuentra» (opcional) | Todo el equipo | Escribe «particular» o «policía local» si no hace falta más |
| Relato del rescate, observaciones, notas | Textos libres | Todo el equipo | No pongas nombres, teléfonos ni direcciones |
| Personas que aparecen en fotos o documentos | Documentos del animal | Todo el equipo | Recorta la foto antes de subirla |
| Lugar donde se hizo una foto | Dentro del archivo, si la hizo un móvil | Quien descargue el original | Desactiva la ubicación en la cámara: la aplicación **no** la elimina |
| Facturas y concepto de una donación | Economía | Administradores | No escribas el nombre del donante si no es necesario |
| Clínica veterinaria | Historial | Todo el equipo | |

En las notas de adopción, la aplicación rechaza lo que parece un DNI, un NIE, un teléfono o un correo. **No reconoce nombres ni direcciones**, y no revisa los demás textos libres. El cuidado de las personas sigue siendo necesario.

## 3. Cómo se protegen

| Medida | Estado |
|---|---|
| Cuenta individual, contraseña de 10 caracteres o más guardada con bcrypt | Siempre |
| Cierre por inactividad (30 minutos, ajustable) y bloqueo tras 5 intentos | Siempre |
| Economía, usuarios y auditoría solo para administradores | Siempre |
| Carpeta de datos accesible solo para administradores de Windows y el servicio | Con el instalador |
| Conexión cifrada | Opcional. Actívala si hay wifi: [instalación, apartado 3](INSTALACION.md#3-entrar-desde-los-demás-equipos) |
| Cifrado de los datos y las copias | **No incluido.** Usa BitLocker o VeraCrypt en los discos |
| Registro de quién consulta una ficha | **No incluido.** Se registran los cambios, no las lecturas |

## 4. Qué corresponde a la protectora

- Decidir la base legal e informar al equipo, a las personas que entregan animales y a las que adoptan.
- Custodiar bajo llave los contratos en papel y decidir cuánto tiempo se conservan.
- Mantener el registro de actividades de tratamiento.
- Desactivar las cuentas de quien deja el equipo.
- Si se pierde un disco o hay un acceso indebido, valorar el aviso a la autoridad de protección de datos. El plazo general es de 72 horas.

**Si alguien pide borrar sus datos.** Un texto de una ficha se puede editar y un usuario se puede desactivar o renombrar. Pero la auditoría, el historial veterinario y las copias anteriores **conservan el texto antiguo** y la aplicación no permite borrarlo. Un archivo adjunto tampoco se puede eliminar desde la aplicación. Por eso lo más seguro es no escribir datos personales en los textos libres. Ante una petición así, consulta a la asesoría y a quien mantenga el servidor.

Nada se borra automáticamente por antigüedad.

## 5. Si compartís el programa o una captura

Comparte siempre la versión descargada de GitHub, nunca vuestra carpeta instalada. Para enseñar la aplicación usa **PROBAR**, que trae animales inventados. Antes de publicar el código sigue [PUBLICAR.md](PUBLICAR.md).
