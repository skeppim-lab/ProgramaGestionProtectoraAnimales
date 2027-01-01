# Protectora

Aplicación gratuita para gestionar una protectora de perros y gatos. Funciona en un ordenador de la protectora y el resto del equipo la usa desde el navegador, sin Internet y sin cuotas.

![Pantalla del plano, con los espacios de gatos en violeta y los de perros en ocre](docs/img/plano.jpg)

**Qué hace**

- Guarda la ficha y el historial veterinario de cada animal.
- Muestra un plano con quién está en cada espacio e impide alojamientos peligrosos: especies mezcladas, sitios llenos, animales en cuarentena con animales sanos.
- Acompaña cada adopción: visitas, contrato en papel, cambio de titularidad y seguimiento.
- Lleva el inventario, los pedidos y las cuentas, con descarga en Excel y PDF.
- Hace una copia de seguridad diaria y avisa de lo pendiente.

**No guarda datos de quien adopta.** Esos datos solo van en el contrato en papel.

## Pruébala en 5 minutos

Necesitas un ordenador con Windows 10 u 11. No hace falta saber de informática.

1. **Descárgala.** En la página de este proyecto en GitHub abre [Releases](https://github.com/skeppim-lab/ProgramaGestionProtectoraAnimales/releases) y descarga `Protectora-windows.zip`.
   Si todavía no hay ninguna versión ahí, mira [Descargar el código](#descargar-el-código).
2. **Descomprímela.** Clic derecho sobre el archivo > **Extraer todo**. Este paso es imprescindible.
3. **Ábrela.** Entra en la carpeta y haz doble clic en **PROBAR**.
   Si Windows muestra «Windows protegió su PC», es porque el programa no lleva una firma de pago. Comprueba que lo has descargado de este proyecto y pulsa **Más información > Ejecutar de todas formas**.
4. **Entra.** Se abre una ventana negra con el usuario y la contraseña, y después el navegador con la aplicación.

Los animales y las cuentas que verás son inventados: toca lo que quieras. Para cerrar la aplicación, cierra la ventana negra.

Sigue con [Cómo usar la aplicación](docs/COMO-USAR.md), paso a paso y con capturas. Cuando quieras usarla de verdad, ve a [Instalación](docs/INSTALACION.md).

## Qué tienes que cambiar y dónde

Este proyecto no contiene contraseñas, claves ni datos de nadie: cada protectora pone los suyos. Nada de la tabla se publica en GitHub.

| Qué | Dónde se pone | ¿Obligatorio? |
|---|---|---|
| Nombre de la protectora, tu usuario y tu contraseña | En la pantalla que aparece al abrir la aplicación instalada por primera vez | Sí |
| Cuentas del resto del equipo | Dentro de la aplicación, en **Usuarios** | Sí |
| Carpeta de las copias de seguridad | Dentro de la aplicación, en **Ajustes y copias** | Sí, para estar a salvo de una avería |
| Textos sanitarios, revisados por vuestro veterinario | Dentro de la aplicación, en **Protocolos** | Sí, antes de usarla con animales reales |
| Modelo de contrato, revisado por vuestra asesoría | Archivo `internal/app/web/plantillas/contrato.html`; después hay que [volver a crear el programa](#descargar-el-código) | Solo si queréis otro texto |
| Puerto, conexión cifrada y cuenta para copias en red | Copia `scripts/configuracion.ejemplo.psd1` como `scripts/configuracion.psd1` y cambia ahí los valores | No, los valores iniciales sirven |

## Descargar el código

Para quien quiera modificar la aplicación, o si aún no hay versión en **Releases**:

1. Instala [Go](https://go.dev/dl/), que es gratuito, con las opciones que propone.
2. En GitHub pulsa **Code > Download ZIP** y descomprímelo. Con Git: `git clone https://github.com/skeppim-lab/ProgramaGestionProtectoraAnimales.git`
3. Haz doble clic en **PROBAR**. La primera vez crea el programa; tarda unos minutos y necesita Internet.

Con [Visual Studio Code](https://code.visualstudio.com/): abre la carpeta, acepta la extensión de Go y pulsa **F5**.

## Documentación

| Para quién | Documento |
|---|---|
| Todo el equipo | [Cómo usar la aplicación](docs/COMO-USAR.md) |
| Quien la instala | [Instalación, copias y restauración](docs/INSTALACION.md) |
| Responsables de la protectora | [Privacidad y protección de datos](docs/PRIVACIDAD.md) |
| Quien mantiene el servidor | [Despliegue](docs/DESPLIEGUE.md) y [tecnologías, licencias y costes](docs/TECNOLOGIAS.md) |
| Quien programa | [Documentación técnica](docs/TECNICA.md), [pruebas](docs/PRUEBAS.md) y [requisitos cubiertos](docs/REQUISITOS.md) |
| Quien publica el proyecto | [Publicar en GitHub sin exponer datos](docs/PUBLICAR.md) |
| Todos | [Registro de cambios](CHANGELOG.md) y [seguridad](SECURITY.md) |

## Antes de usarla de verdad

- Los protocolos sanitarios y el contrato son **modelos orientativos**. Deben revisarlos un veterinario y una asesoría.
- Las copias de seguridad **no van cifradas**. Guarda el disco en un lugar seguro.
- Está pensada para la red interna de la protectora. **No la abras a Internet.**

## Licencia

Pendiente de elegir por la persona titular del proyecto. Las bibliotecas que usa son libres y gratuitas; el detalle está en [Tecnologías](docs/TECNOLOGIAS.md).
