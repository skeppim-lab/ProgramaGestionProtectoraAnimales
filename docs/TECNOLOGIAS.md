# Tecnologías, licencias y costes

Todo lo necesario para usar y modificar la aplicación es gratuito. No hay cuotas, cuentas ni servicios externos. Las versiones son las fijadas en `go.mod`.

## Elegidas

| Tecnología y versión | Licencia | Coste | Para qué | Por qué | Alternativas consideradas |
|---|---|---|---|---|---|
| Go 1.27.5 | BSD de 3 cláusulas | 0 € | Lenguaje y servidor web | Da un único `.exe` que no requiere instalar nada más en el servidor | Node.js, Python con Django, C# con ASP.NET Core |
| SQLite, con `modernc.org/sqlite` 1.64.0 | SQLite: dominio público. Adaptador: BSD de 3 cláusulas | 0 € | Base de datos | Un solo archivo, sin servidor que administrar; sobra para una protectora | PostgreSQL y MariaDB (un servicio más que mantener), Access (de pago, peor con varios usuarios) |
| Excelize 2.11.1 | BSD de 3 cláusulas | 0 € | Exportar a Excel | Crea `.xlsx` sin tener Excel | CSV (sin formato ni varias hojas) |
| fpdf 0.9.0 | MIT | 0 € | Informe económico en PDF | Pequeña y sin programas externos | wkhtmltopdf, Chromium (pesados) |
| `golang.org/x/crypto` 0.62.0 | BSD de 3 cláusulas | 0 € | Guardar contraseñas (bcrypt) | Mantenida por el equipo de Go | Argon2id (válida; exige ajustar memoria) |
| HTML, CSS y JavaScript | Estándares abiertos | 0 € | Pantallas | Sin biblioteca ni proceso de compilación; funciona sin Internet | React, Vue, Bootstrap |
| Programador de tareas de Windows | Incluido en Windows | Sin coste añadido | Arrancar con el ordenador | Ya está instalado | Servicio de Windows, NSSM |

## Para desarrollar

| Herramienta | Licencia | Coste |
|---|---|---|
| Visual Studio Code 1.151 | Licencia de Microsoft para el producto; código fuente MIT | 0 € |
| Extensión Go para VS Code | MIT | 0 € |

Windows es de pago, pero se da por hecho que el ordenador ya lo trae. No forma parte de la aplicación. La pantalla usa los tipos de letra instalados en Windows; no se distribuye ninguno.

## Bibliotecas indirectas incluidas en el ejecutable

| Biblioteca | Versión | Licencia |
|---|---|---|
| dustin/go-humanize | 1.1.0 | MIT |
| mattn/go-isatty | 0.0.24 | MIT |
| ncruces/go-strftime | 1.1.0 | MIT |
| tiendc/go-deepcopy | 1.7.2 | MIT |
| remyoudompheng/bigfft | 2023-01-29 | BSD de 3 cláusulas |
| richardlehane/mscfb | 1.0.9 | Apache 2.0 |
| richardlehane/msoleps | 1.0.6 | Apache 2.0 |
| xuri/efp, xuri/nfp | 2026-09-24, 2025-05-30 | BSD de 3 cláusulas |
| golang.org/x/net, sys, text | 0.65.0, 0.51.0, 0.45.0 | BSD de 3 cláusulas |
| modernc.org/libc, mathutil, memory | 1.80.1, 1.7.1, 1.12.1 | BSD de 3 cláusulas |

Ninguna obliga a publicar vuestro código. Si se entrega el programa a otra entidad, hay que acompañarlo de los textos de estas licencias. Se obtienen de la carpeta de cada módulo, que indica `go list -m -f "{{.Dir}}" all`.

## Mantenimiento

Una vez al año, o si se publica un fallo de seguridad en Go, conviene actualizar y volver a pasar las pruebas:

```powershell
go get -u ./...
```

```powershell
go test ./...
```
