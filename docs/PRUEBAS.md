# Pruebas

```powershell
go test ./...
```

Tardan menos de un minuto una vez compiladas. Cada prueba crea su propia carpeta temporal: nunca tocan tus datos. En GitHub se pasan con cada cambio (`.github/workflows/pruebas.yml`).

| Conjunto | Archivo | Qué comprueba | Ejecutarlo solo |
|---|---|---|---|
| Reglas | `internal/app/app_test.go` | Alojamiento, FeLV y FIV, cuarentena, introducciones, adopción completa, permisos, copias, todas las pantallas, velocidad con 10.000 animales | `go test ./internal/app` |
| Funcionales | `internal/app/funcional_test.go` | Cada requisito, entrando por la web como una persona: lo que debe funcionar y lo que debe rechazarse | `go test ./internal/app -run Funcional` |
| Integración entre módulos | `internal/app/integracion_test.go` | Varias personas a la vez, averías a mitad de una operación, recorrido completo de un animal, migraciones, copia mientras se trabaja | `go test ./internal/app -run Integracion` |
| Integración con el programa real | `integracion_test.go` | Compila y arranca el ejecutable: primer uso, corte de luz, copia y restauración, HTTPS, puerto ocupado, datos de ejemplo | `go test .` |
| Regresión | `internal/app/regresion_test.go` | Los fallos ya corregidos no vuelven | `go test ./internal/app -run Regresion` |

Las pruebas de `internal/app` recorren alrededor del 90 % de las líneas de ese paquete. Para verlo:

```powershell
go test ./internal/app -cover
```

## Requisitos y su prueba

| Requisito | Prueba |
|---|---|
| RF-001, RF-002 | `TestFuncionalUsuarios`, `TestFuncionalMenuSegunPerfil`, `TestFuncionalRutasDeAdministracion`, `TestPermisos` |
| RF-003 a RF-005 | `TestFuncionalFichaDelAnimal`, `TestIngresoCuarentenaYAltaDocumentada` |
| RF-006 | `TestFuncionalEstadosYSalidas` |
| RF-007 a RF-009 | `TestFuncionalHistorialYAvisos`, `TestFuncionalAislamiento`, `TestHistorialInalterableYTests` |
| RF-010, RF-011, RF-016 | `TestFuncionalConductaYBuscador`, `TestIntroduccionPorFases` |
| RF-012 a RF-015 | `TestFuncionalEspacios`, `TestFuncionalTrasladosYOcupacion`, `TestEspecieCapacidadYEstadoSonFirmes` |
| RF-017 | `TestFuncionalFichaPublica` |
| RF-018 a RF-022 | `TestFuncionalCitasYReserva`, `TestAdopcionCompleta`, `TestSinCamposDeAdoptante` |
| RF-023 | `TestFuncionalContrato` |
| RF-024 a RF-029 | `TestFuncionalTitularidadYSeguimiento`, `TestFuncionalDevolucion` |
| RF-031 a RF-033 | `TestFuncionalInventarioYPedidos`, `TestInventarioPorLotes` |
| RF-030, RF-034, RF-037 | `TestFuncionalEconomiaEInformes`, `TestEconomiaYExportaciones` |
| RF-035, RF-036, RF-040 | `TestFuncionalDocumentos`, `TestFuncionalAuditoriaYProtocolos` |
| RF-038, RF-039 | `TestFuncionalContrato`, `TestFuncionalHistorialYAvisos` |

## Registro de regresiones

| Nº | Qué vigila |
|---|---|
| R-01 | La aplicación no arrancaba porque faltaban las plantillas comunes dentro del ejecutable |
| R-02 | La ficha mostraba la especie en plural |
| R-03 | Un animal perdido durante la cuarentena volvía con dos cuarentenas abiertas |
| R-04 | Un animal perdido estando aislado volvía como «En cuarentena» |
| R-05 | Vigilancia: las mayúsculas no cuentan en el nombre de usuario |
| R-06 | Vigilancia: todos los formularios envían a una dirección que existe |
| R-07 | El motivo de una copia fallida era ilegible |

Al corregir un fallo: escribe primero la prueba que lo reproduce en `regresion_test.go`, corrígelo y anótalo aquí y en [CHANGELOG.md](../CHANGELOG.md).

## Qué no cubren

- Los scripts de instalación y restauración de Windows, porque cambian la configuración del equipo. Pruébalos en un ordenador que no sea el definitivo.
- El aspecto de las pantallas, el arrastre en el plano y la impresión. Se revisan a mano en el navegador.
