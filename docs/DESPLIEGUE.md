# Despliegue

Para quien mantiene el servidor. La instalación paso a paso está en [INSTALACION.md](INSTALACION.md).

## Arquitectura

Un proceso en un ordenador con Windows. Sin base de datos aparte, contenedores ni servicios externos.

| Elemento | Valor por defecto |
|---|---|
| Programa | `C:\Program Files\Protectora\protectora.exe` |
| Datos | `C:\ProgramData\Protectora\datos` (`protectora.db`, `adjuntos\`, `servidor.log`, certificados) |
| Copias | `C:\ProgramData\Protectora\datos-copias` hasta que se elija otro destino |
| Cuenta | `Servicio local`, sin privilegios de administrador ni acceso a la red |
| Arranque | Tarea programada `Protectora`: al encender, y cada 5 minutos si no está en marcha |
| Red | TCP 8080, perfil privado, solo la subred local |
| Salida a Internet | Ninguna |

Requisitos: Windows 10 u 11 de 64 bits y unos 200 MB libres, más lo que ocupen las fotos y documentos. El disco debe ser local: SQLite no es fiable en una carpeta de red.

## Configuración

Hay dos lugares, y ninguno se publica:

1. `scripts\configuracion.psd1`, creado a partir de `configuracion.ejemplo.psd1`: puerto, HTTPS y cuenta. Se aplica al ejecutar el instalador.
2. **Ajustes y copias**, dentro de la aplicación: nombre, plazos, hora, destino y número de copias.

Las opciones del instalador (`-Puerto`, `-Https`, `-Usuario`) tienen preferencia sobre el archivo.

## Lista antes de ponerla en marcha

- [ ] Actualizaciones de Windows al día y reinicio automático fuera del horario de trabajo.
- [ ] El equipo no entra en suspensión.
- [ ] Red marcada como privada e IP reservada en el router.
- [ ] El puerto **no** está abierto en el router.
- [ ] HTTPS activado si se entra por wifi.
- [ ] Disco cifrado, o el equipo en un lugar cerrado.
- [ ] Copias en otro dispositivo, una hecha y marcada como **Verificada**.
- [ ] Una restauración de prueba en otro ordenador.
- [ ] Dos administradores. Ningún usuario compartido.
- [ ] Protocolos y contrato revisados.

## Copias y recuperación

- La copia se toma sin parar el servicio (`VACUUM INTO`), se comprime, se vuelve a abrir y se comprueban la base de datos y los adjuntos. Solo entonces recibe su nombre definitivo.
- Como mucho se pierde un día de trabajo (una copia diaria). Recuperar lleva lo que tarde en copiarse el archivo, más la instalación si el equipo es nuevo.
- La limpieza de copias antiguas solo toca archivos con el nombre exacto que genera la aplicación.
- Para más seguridad, alterna dos discos y guarda uno fuera de la protectora.

## Actualizar y volver atrás

1. Haz una copia desde la aplicación y espera a que ponga **Verificada**.
2. Ejecuta el instalador de la versión nueva. Si cambia la estructura de datos, se aplica al arrancar.
3. Revisa [CHANGELOG.md](../CHANGELOG.md) y abre **Hoy**, una ficha y el **Plano**.

Para volver atrás: instala la versión anterior y restaura la copia del paso 1. El orden importa, porque una versión antigua no abre datos de una más nueva.

## Vigilancia

- **Hoy** avisa a los administradores si falla la copia o lleva más de dos días sin hacerse.
- `servidor.log` guarda arranques y errores internos. No se recorta solo; puede contener rutas del equipo, así que revísalo antes de compartirlo.

```powershell
Get-ScheduledTask Protectora | Get-ScheduledTaskInfo
```

## Publicar una versión en GitHub

1. Anota los cambios en `CHANGELOG.md` y pasa las pruebas.
2. Ejecuta la revisión de [PUBLICAR.md](PUBLICAR.md).
3. Sube una etiqueta `vX.Y.Z`. `.github/workflows/publicar.yml` pasa las pruebas, compila y deja en **Releases** el ZIP y su suma SHA-256.

El programa no va firmado: Windows mostrará un aviso al abrirlo. Un certificado de firma es de pago.

## Lo que no está previsto

Acceso desde Internet, varias sedes, varios servidores a la vez y Linux como servidor (el código compila, pero los scripts son de Windows y no se ha probado).
