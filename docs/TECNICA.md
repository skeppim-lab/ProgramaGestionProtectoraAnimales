# Documentación técnica

## Visión general

Un único ejecutable en Go sirve páginas HTML y guarda todo en un archivo SQLite. Las plantillas, estilos y migraciones van dentro del ejecutable. No hay API pública, servicios externos ni proceso de compilación del frontend.

```mermaid
flowchart LR
  N[Navegador] -->|HTTP o HTTPS, red local| H[app.Handler]
  H --> R[ruta: sesión, permiso, transacción]
  R --> M[Módulo: animales, salud, espacios...]
  M --> G[reglas.go]
  M --> B[(protectora.db)]
  M --> A[adjuntos/]
  P[Programador de copias] --> B
  P --> Z[protectora-FECHA.zip]
```

## Módulos

`main.go` lee las opciones, reserva el puerto, abre la aplicación y atiende `restaurar` y `demo`. El resto está en `internal/app`:

| Archivo | Responsabilidad | Puntos clave |
|---|---|---|
| `app.go` | Núcleo: rutas, contexto de petición, validación de campos, auditoría, errores, plantillas | `ruta`, `Ctx`, `actualiza`, `respondeError` |
| `db.go` | Apertura de SQLite, migraciones y consultas | `Q.Filas`, `Q.Fila`, `Q.Int`, `migrar` |
| `acceso.go` | Primer uso, entrada, sesiones, contraseñas | `identifica`, `entrar`, `primerUso` |
| `reglas.go` | Decide si un animal puede ir a un espacio; contactos y exposiciones | `evaluarTraslado`, `contactos`, `trasladar` |
| `animales.go` | Ingreso, ficha, estados, salida, reingreso, buscador | `leeAnimal`, `reingresar`, `biblioteca` |
| `salud.go` | Historial, aislamientos y altas | `registrarEvento`, `aislar`, `altaSanitaria` |
| `espacios.go` | Espacios, jaulas, plano, traslados, introducciones | `mover`, `pasoIntroduccion`, `noAptos` |
| `adopciones.go` | Expedientes, contrato, formalización, seguimientos, detección de datos personales | `impedimentos`, `formalizar`, `datoPersonal` |
| `inventario.go` | Productos, lotes, consumos, pedidos | `saleStock`, `entradaStock`, `existencias` |
| `economia.go` | Apuntes, informes, Excel y PDF | `informeEconomico`, `excelEconomico`, `pdfEconomico` |
| `panel.go` | Pantalla «Hoy»: problemas y tareas | `panel` |
| `admin.go` | Usuarios, auditoría, protocolos, ajustes | `rutasAdmin` |
| `adjuntos.go` | Subida y descarga de archivos | `guardaAdjuntos`, `servirAdjunto` |
| `copias.go` | Copia diaria, verificación, conservación, restauración | `escribeCopia`, `extraeYVerifica`, `Restaurar` |
| `certificado.go` | Certificado propio para HTTPS | `Certificado` |
| `campos.go`, `vistas.go` | Ayudas para formularios, listas de valores y formatos | `listas`, `etiqueta` |
| `demo.go` | Datos inventados | `Demo` |

Las pantallas están en `web/plantillas` (una por página; lo común en `comun/marco.html`). `web/estatico` contiene el CSS, el JavaScript y el icono.

## Ciclo de una petición

1. `Handler` añade las cabeceras de seguridad y rechaza envíos procedentes de otras webs.
2. `ruta` identifica la sesión y comprueba el permiso (`publica`, `todos` o `admin`).
3. Un `POST` abre una transacción. Todo el manejador usa `c.Q`, ligado a ella.
4. El manejador valida con `c.exige`, `c.op`, `c.fechaPasada`, etc. Un fallo lanza `errorUsuario`.
5. Si termina bien, se confirma la transacción. Si no, se deshace, se borran los archivos escritos y se responde con el motivo.

`app.js` envía los formularios con la cabecera `X-Parcial: 1` y recibe `{ir, mensaje}` o `{error}`, para no perder lo escrito. Sin JavaScript, los formularios responden con una redirección normal.

**Errores.** `errorUsuario` lleva un mensaje para la persona (401, 403, 404 o 422). Un `errorBD` por valor duplicado se traduce con el mapa `unicos`. Cualquier otro es un 500: el detalle va a `servidor.log`, no a la pantalla.

## Reglas de alojamiento

`evaluarTraslado` no escribe nada. Devuelve cuatro listas:

| Lista | Efecto | Ejemplos |
|---|---|---|
| `Firmes` | Bloquean siempre | Especie, plazas, espacio cerrado |
| `Sanitarios` | Bloquean; excepción con autorización e indicación veterinaria | Aislamiento, cuarentena, FeLV |
| `Conducta` | Bloquean; excepción con autorización y motivo | Incompatibilidad, falta de introducción |
| `Avisos` | Informan | FIV distinto, sin vacunar, edad vulnerable |

La usan el ingreso, el traslado, las introducciones y la comprobación en pantalla (`GET /evaluar`). Una regla nueva se añade solo ahí.

## Datos

```mermaid
erDiagram
  animales ||--o{ estancias : ocupa
  espacios ||--o{ estancias : aloja
  espacios ||--o{ jaulas : contiene
  animales ||--o{ restricciones : tiene
  agentes ||--o{ restricciones : causa
  animales ||--o{ eventos_salud : historial
  animales ||--o{ conducta : evaluacion
  animales ||--o{ introducciones : entra
  animales ||--o{ adopciones : expediente
  adopciones ||--o{ seguimientos : programa
  productos ||--o{ lotes : entradas
  lotes ||--o{ salidas : consumos
  productos ||--o{ pedidos : reposicion
  adopciones ||--o{ apuntes : donacion
  lotes ||--o{ apuntes : compra
```

También hay `usuarios`, `sesiones`, `ajustes`, `auditoria`, `adjuntos`, `copias`, `relaciones` e `introduccion_pasos`.

- Las fechas son texto `AAAA-MM-DD`; los importes, céntimos enteros.
- Índices únicos impiden dos ubicaciones, dos reservas o un microchip repetido, también con peticiones simultáneas.
- Disparadores impiden borrar o cambiar la auditoría y el historial clínico, y borrar apuntes.
- `animales.espacio_id` duplica la estancia abierta para consultar rápido. Solo lo cambian `trasladar` y `desalojar`.

**Cambiar la estructura.** Añade `migraciones/002_descripcion.sql`; no edites una migración ya publicada. Se aplican en orden al arrancar, y antes se guarda una copia de la base de datos junto a ella. Un programa antiguo se niega a abrir datos de uno más nuevo.

## Rutas

| Módulo | Consultar | Modificar |
|---|---|---|
| Acceso | `/entrar` `/primer-uso` `/mi-clave` | los mismos y `/salir` |
| Animales | `/animales` `/animales/nuevo` `/animales/{id}` `/animales/{id}/editar` `/animales/{id}/ficha` `/buscar` `/adjuntos/{id}` | `/animales/nuevo` `/animales/{id}/` + `editar` `estado` `salida`* `reingreso` `observacion` `conducta` `relacion` `adjunto` |
| Salud | dentro de la ficha | `/animales/{id}/salud` `/animales/{id}/aislar` `/salud/{id}/hecho` `/restricciones/{id}/alta`† |
| Espacios | `/espacios` `/espacios/{id}` `/evaluar` | `/espacios/nuevo`* `/espacios/plano`* `/espacios/{id}/` + `editar`* `estado` `jaula`* `retirar`* · `/jaulas/{id}/retirar`* `/animales/{id}/trasladar` |
| Introducciones | `/introducciones` `/introducciones/{id}` | `/animales/{id}/introducir` `/introducciones/{id}`† |
| Adopciones | `/adopciones` `/adopciones/{id}` `/adopciones/{id}/contrato`* | `/adopciones` `/adopciones/{id}/` + `citas` `visita` `tramite` `valorar`* `contrato`* `formalizar`* `cerrar`* · `/seguimientos/{id}` |
| Inventario | `/inventario` `/productos/{id}` `/pedidos` | `/consumos` `/productos`* `/productos/{id}`* `/productos/{id}/entrada`* `/pedidos`* `/pedidos/{id}`* `/pedidos/reponer`* |
| Economía* | `/economia` `/economia/informe.xlsx` `/economia/informe.pdf` `/informes` | `/economia` `/apuntes/{id}/anular` |
| Administración | `/protocolos` `/usuarios`* `/auditoria`* `/ajustes`* | `/protocolos/{id}`* `/usuarios`* `/usuarios/{id}`* `/ajustes`* `/copias`* |

\* Solo administrador. † Algunas acciones exigen autorización interna.

## Seguridad en el código

- Contraseñas con bcrypt. El token de sesión se guarda como huella SHA-256 y viaja en una cookie `HttpOnly`, `SameSite=Strict` y, con HTTPS, `Secure`.
- Cinco fallos de entrada bloquean ese usuario desde ese equipo durante 5 minutos.
- Las consultas usan parámetros. Los únicos nombres de tabla o columna concatenados son constantes del código.
- `html/template` escapa todo lo que se escribe, y la política de contenido impide ejecutar scripts ajenos.
- El tipo de un archivo se deduce de su contenido. Se guarda con un nombre aleatorio.
- La restauración rechaza rutas inesperadas dentro del ZIP.

## Trabajar en el proyecto

Con VS Code: **F5** arranca; **Terminal > Ejecutar tarea** ofrece compilar, probar y crear datos de ejemplo. En consola:

```powershell
go run . -solo-local
```

```powershell
go test ./...
```

Opciones del programa: `-puerto` (8080), `-datos` (`datos`), `-https` y `-solo-local`. Órdenes: `demo` y `restaurar COPIA.zip`.

Para añadir un campo: migración, plantilla, lectura en el módulo y prueba. Para añadir una pantalla: plantilla en `web/plantillas`, ruta con su permiso en el módulo y enlace en `comun/marco.html`. No pongas nombres de archivo que empiecen por `_` en `web`: no entrarían en el ejecutable.

`scripts/empaquetar.ps1` prepara el ZIP para publicar. Cómo se prueba todo: [PRUEBAS.md](PRUEBAS.md).
