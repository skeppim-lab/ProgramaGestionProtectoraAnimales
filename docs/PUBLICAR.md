# Publicar en GitHub sin exponer datos

Lo que se sube a GitHub en un repositorio público lo puede copiar cualquiera, y borrarlo después no basta. Sigue estos pasos en orden.

## 1. Oculta tu correo

Git escribe tu nombre y tu correo en cada cambio. Para no mostrarlos:

1. En GitHub, abre **Settings > Emails** y marca **Keep my email addresses private** y **Block command line pushes that expose my email**.
2. Copia la dirección que aparece ahí, con la forma `NÚMERO+TU-USUARIO@users.noreply.github.com`.
3. En la carpeta del proyecto, tras `git init`, ponla solo para este proyecto:

```powershell
git config user.email "NÚMERO+TU-USUARIO@users.noreply.github.com"
```

```powershell
git config user.name "TU-USUARIO"
```

## 2. Pasa la revisión

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\revisar-antes-de-publicar.ps1
```

Mira solo los archivos que Git publicaría y busca tu usuario de Windows, el nombre del equipo, tu correo, rutas personales, claves y archivos de datos. Si aparece algo en rojo, no publiques hasta corregirlo.

No entiende el contenido: no detecta el nombre de una persona en un texto ni lo que se ve en una foto. Repasa también tú la lista:

```powershell
git status --short
```

## 3. Sube primero en privado

```powershell
git add .
```

```powershell
git commit -m "Primera versión"
```

```powershell
gh repo create TU-REPOSITORIO --private --source . --push
```

Míralo en GitHub con calma. Cuando estés conforme, hazlo público en **Settings > General > Danger Zone**. En **Settings > Advanced Security** activa **Secret scanning** y **Push protection**.

## Qué se queda siempre en tu ordenador

`.gitignore` excluye lo siguiente. No uses `git add -f`, que se salta esa protección.

| Qué | Por qué |
|---|---|
| `datos/`, `datos-demo/`, bases de datos y copias | Contienen todo lo registrado, usuarios y rutas de tu equipo |
| `ACCESO.txt` | Tiene una contraseña, aunque sea de prueba |
| `*.pem` y otras claves | Permitirían suplantar tu servidor |
| `scripts/configuracion.psd1` | Son tus valores. Se publica solo `configuracion.ejemplo.psd1` |
| `*.exe` y `*.log` | Pueden llevar dentro tu nombre de usuario y tus rutas |
| `*.docx`, `*.xlsx`, `*.pdf` | Suelen llevar autor y comentarios ocultos |

## Si se te escapa algo

1. Si es una contraseña o una clave, **cámbiala ya**. Da por hecho que alguien la ha visto.
2. Pon el repositorio en privado.
3. Borrar el archivo no basta, porque sigue en el historial. Lo más sencillo es eliminar el repositorio y volver a crearlo limpio, sin la carpeta `.git` antigua.
