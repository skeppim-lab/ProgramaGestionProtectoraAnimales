# Instalación en el ordenador de la protectora

Para usar la aplicación de verdad, con todo el equipo. Si solo quieres verla, basta con **PROBAR** ([README](../README.md)).

## Antes de empezar

Necesitas:

- **Un ordenador con Windows 10 u 11** que se quede encendido en la protectora. Lo llamaremos **servidor**. No hace falta que sea potente.
- **Una cuenta de administrador** de Windows en ese ordenador.
- **Un disco USB** u otro ordenador donde guardar las copias de seguridad.

Los demás equipos no instalan nada.

## 1. Instalar

1. Descarga y **descomprime** la aplicación en el servidor ([README](../README.md#pruébala-en-5-minutos)).
2. Haz doble clic en **INSTALAR**. Windows pedirá permiso: acepta.
3. Espera al mensaje **Aplicación en marcha**. Debajo verás dos direcciones. Apunta la segunda: es la que usará el equipo.

Ya puedes cerrar esa ventana. La aplicación arranca sola cada vez que se enciende el ordenador.

> El instalador copia el programa a `C:\Program Files\Protectora`, guarda los datos en `C:\ProgramData\Protectora\datos`, abre el puerto 8080 solo para la red interna y crea una tarea programada llamada `Protectora`.

## 2. Primer uso

En el propio servidor abre <http://localhost:8080> y crea el administrador. Por seguridad, este paso no se puede hacer desde otro equipo.

![Pantalla de preparación](img/primer-uso.jpg)

Después, en este orden:

1. **Usuarios**: una cuenta por persona, y al menos dos administradores.
2. **Plano**: crea los espacios, con su especie y sus plazas.
3. **Ajustes y copias**: elige la carpeta de las copias (apartado 4).
4. **Protocolos**: revísalos con vuestro veterinario.
5. **Contrato**: pide a vuestra asesoría que revise el modelo.

## 3. Entrar desde los demás equipos

Escribe en el navegador la dirección que apuntaste: `http://NOMBRE-DEL-SERVIDOR:8080`. Si no abre:

- En el servidor, mira **Configuración > Red e Internet**: la red debe estar marcada como **privada**.
- Prueba con el número de red del servidor (**Dirección IPv4**, en las propiedades de esa misma pantalla): `http://192.168.X.X:8080`.

No abras ese puerto en el router: la aplicación no está pensada para Internet.

### Si usáis wifi: cifrar la conexión

1. En la carpeta `scripts`, copia `configuracion.ejemplo.psd1` y llama a la copia `configuracion.psd1`.
2. Ábrela con el Bloc de notas, cambia `Https = $false` por `Https = $true` y guarda.
3. Vuelve a hacer doble clic en **INSTALAR**. Los datos se conservan.

La dirección empezará por `https://`. El navegador avisará de que no conoce el certificado, porque lo crea la propia aplicación. Para quitar el aviso, copia `certificado.pem` de la carpeta de datos a cada equipo, cámbiale el final a `.crt`, ábrelo e instálalo en «Entidades de certificación raíz de confianza». Nunca copies `certificado-clave.pem`.

## 4. Copias de seguridad

Se hace una cada día a las 20:00 y se guardan las 30 últimas. Si el ordenador estaba apagado, la copia se hace al encenderlo. La pantalla **Hoy** avisa si alguna falla.

**Hasta que elijas otra carpeta, las copias se quedan en el mismo ordenador y no protegen si se avería.**

1. Conecta un disco USB y crea en él una carpeta, por ejemplo `E:\Copias`.
2. En la aplicación, abre **Ajustes y copias**, escribe esa carpeta y guarda.
3. Pulsa **Hacer una copia ahora**, actualiza la página y comprueba que pone **Verificada**.

![Ajustes de copias](img/copias.jpg)

Las copias **no van cifradas** y contienen todos los datos. Guarda el disco bajo llave, o cífralo con VeraCrypt (gratuito) o BitLocker (Windows Pro).

<details><summary>Guardar las copias en otro ordenador de la red</summary>

La aplicación se ejecuta con una cuenta limitada que no puede entrar en otros equipos. Hay que indicar una cuenta de Windows con contraseña y permiso en esa carpeta:

1. Crea `scripts\configuracion.psd1` como se explica en el apartado 3.
2. En `Usuario` escribe `'NOMBRE-DEL-SERVIDOR\USUARIO-PARA-COPIAS'` con vuestros nombres reales. No escribas la contraseña: el instalador la pedirá.
3. Ejecuta **INSTALAR** y pon en la aplicación la carpeta `\\OTRO-EQUIPO\Copias`.

</details>

## 5. Recuperar una copia

En el servidor, abre el menú Inicio, escribe `PowerShell`, haz clic derecho y elige **Ejecutar como administrador**. Ve a la carpeta donde descomprimiste la aplicación y ejecuta, con el nombre de tu copia:

```powershell
cd "C:\CARPETA-DONDE-LA-DESCOMPRIMISTE"
```

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\restaurar.ps1 -Copia "E:\Copias\protectora-AAAAMMDD-HHMMSS.zip"
```

Si la copia está dañada, no cambia nada. Si es correcta, los datos que había se guardan aparte, en una carpeta que empieza por `datos-previo`. Bórrala cuando confirmes que todo está bien.

¿Ordenador nuevo? Instala primero (apartado 1) y recupera después la copia. La copia no incluye el certificado HTTPS: se crea otro al arrancar y hay que volver a instalarlo en los equipos.

Haz una recuperación de prueba cada pocos meses. Una copia que nunca se ha probado no es de fiar.

## 6. Actualizar o desinstalar

- **Actualizar**: haz una copia, descarga la versión nueva, descomprímela y ejecuta **INSTALAR**. Si usabas `configuracion.psd1`, cópialo antes a la carpeta `scripts` nueva.
- **Desinstalar**: en PowerShell como administrador, `powershell -ExecutionPolicy Bypass -File .\scripts\instalar.ps1 -Desinstalar`. Los datos y las copias no se borran.

## 7. Si algo falla

| Problema | Qué hacer |
|---|---|
| «Windows protegió su PC» | El programa no lleva una firma de pago. Si lo descargaste de este proyecto, **Más información > Ejecutar de todas formas** |
| «Primero descomprime el archivo ZIP» | Clic derecho en el ZIP > **Extraer todo**, y ábrelo desde la carpeta nueva |
| «Falta Go» | Has descargado el código en vez del programa. Instala [Go](https://go.dev/dl/) o descarga el ZIP de **Releases** |
| «El puerto no está libre» | Otro programa usa el 8080. En `configuracion.psd1` pon `Puerto = 8090` y vuelve a ejecutar **INSTALAR** |
| No abre en ningún equipo | Reinicia el servidor. Si sigue igual, mira el archivo `servidor.log` de la carpeta de datos |
| Un cuidador olvidó su contraseña | Un administrador le pone otra en **Usuarios** |
| Nadie recuerda la del administrador | La aplicación no puede recuperarla. Por eso conviene tener dos |
| Cortes de luz | Los datos guardados no se pierden. Un SAI evita apagones bruscos |
