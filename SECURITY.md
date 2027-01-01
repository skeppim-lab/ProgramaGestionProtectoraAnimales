# Seguridad

## Avisar de un problema

**No abras una incidencia pública.** En este repositorio de GitHub, usa **Security > Report a vulnerability**, que es privado. Explica qué versión usas y cómo reproducirlo, sin incluir datos reales.

Quien mantenga el repositorio debe activar esa opción en **Settings > Advanced Security > Private vulnerability reporting**.

Solo se corrige la última versión publicada.

## Hasta dónde protege la aplicación

Está pensada para una red interna de confianza. No está preparada para Internet.

- **Protege frente a**: entrar sin cuenta, ver lo que no corresponde a tu perfil, adivinar contraseñas a base de intentos, páginas web que intenten enviar órdenes en tu nombre, archivos disfrazados.
- **No protege frente a**: alguien con acceso de administrador al servidor, el robo de un disco sin cifrar, o alguien que espíe la wifi si no se activa HTTPS.

Más detalle en [Privacidad](docs/PRIVACIDAD.md) y [Documentación técnica](docs/TECNICA.md#seguridad-en-el-código).
