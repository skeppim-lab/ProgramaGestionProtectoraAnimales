package app

// Pruebas de regresión: cada una fija un fallo ya corregido (R-01 a R-04 y R-07)
// o vigila un punto delicado (R-05 y R-06) para que no se estropee.
// Al corregir un fallo nuevo, añade aquí su prueba y anótalo en CHANGELOG.md.

import (
	"io/fs"
	"path"
	"regexp"
	"strings"
	"testing"
)

// R-01. go:embed ignora los archivos que empiezan por «_» o «.»: las plantillas
// comunes quedaban fuera del ejecutable y la aplicación no arrancaba.
func TestRegresion01PlantillasDentroDelEjecutable(t *testing.T) {
	t.Parallel()
	b := nuevo(t)
	for _, n := range []string{"marco", "suelta", "zona", "destinos"} {
		if b.a.plantillas["panel"].Lookup(n) == nil {
			t.Errorf("falta la plantilla común «%s»", n)
		}
	}
	if l, _ := fs.Glob(web, "web/plantillas/comun/*.html"); len(l) == 0 {
		t.Error("no hay plantillas comunes dentro del ejecutable")
	}
}

// R-02. La ficha de un animal mostraba la especie en plural («Gatos»).
func TestRegresion02EspecieEnSingular(t *testing.T) {
	t.Parallel()
	b := nuevo(t)
	id := b.animal("Misi", "gato", "negativo", 0)
	h := b.entra("cuida").muestra(p("/animales/%d", id), `<span class="zona z-gato">Gato</span>`)
	if strings.Contains(h, `<span class="zona z-gato">Gatos</span>`) {
		t.Error("la especie vuelve a salir en plural")
	}
}

// R-03. Un animal que se perdía durante la cuarentena y volvía acababa con dos
// cuarentenas abiertas, y hacían falta dos altas para la misma observación.
func TestRegresion03ReingresoSinDuplicarCuarentena(t *testing.T) {
	t.Parallel()
	b := nuevo(t)
	a := b.entra("admin")
	u := a.bien("/animales/nuevo", ficha("ingreso", sumaDias(hoy(), -10))...)
	a.bien(u+"/salida", "estado", "perdido", "fecha", hoy(), "motivo", "Se escapó")
	a.bien(u+"/reingreso", "motivo", "Ha vuelto")
	b.igual("1", "SELECT count(*) FROM restricciones WHERE fin IS NULL")
	b.igual(sumaDias(hoy(), 21), "SELECT fin_prevista FROM restricciones WHERE fin IS NULL") // la observación vuelve a empezar
}

// R-04. Si se perdía estando aislado, al volver figuraba «En cuarentena» y el
// aislamiento abierto pasaba inadvertido en las listas.
func TestRegresion04ReingresoConserveElAislamiento(t *testing.T) {
	t.Parallel()
	b := nuevo(t)
	a := b.entra("admin")
	id := b.animal("Misi", "gato", "negativo", 0)
	r := p("/animales/%d", id)
	a.bien(r+"/aislar", "certeza", "sospecha", "inicio", hoy(), "medidas", "Separar")
	a.bien(r+"/salida", "estado", "perdido", "fecha", hoy(), "motivo", "Se escapó")
	a.bien(r+"/reingreso", "motivo", "Ha vuelto")
	b.igual("aislamiento", "SELECT estado FROM animales WHERE id=?", id)
}

// R-05 (vigilancia). Las mayúsculas no cuentan al escribir el usuario, tanto al crearlo como al entrar.
func TestRegresion05UsuarioSinDistinguirMayusculas(t *testing.T) {
	t.Parallel()
	b := nuevo(t)
	b.entra("admin").bien("/usuarios", "usuario", "Marta", "nombre", "Marta", "clave", claveTest, "rol", "cuidador")
	for _, u := range []string{"marta", "MARTA", " Marta "} {
		b.entra(u)
	}
}

// R-06 (vigilancia). Los enlaces y formularios de las plantillas deben existir como ruta: un
// error al teclear una dirección solo se vería al pulsar el botón.
func TestRegresion06FormulariosConDestino(t *testing.T) {
	t.Parallel()
	b := nuevo(t)
	c := b.entra("admin")
	re, hueco := regexp.MustCompile(`method="post" action="(/[^"]*)"`), regexp.MustCompile(`\{\{[^}]*\}\}`)
	l, _ := fs.Glob(web, "web/plantillas/*.html")
	n := 0
	for _, f := range l {
		x, _ := fs.ReadFile(web, f)
		for _, m := range re.FindAllStringSubmatch(string(x), -1) {
			n++
			r := hueco.ReplaceAllString(m[1], "999999")
			if k, _ := c.envia(r, nil); k == 404 || k == 405 {
				// Un 404 propio lleva mensaje en JSON; el de una ruta inexistente, no.
				if _, j := c.envia(r, nil); j["error"] == "" {
					t.Errorf("%s envía a una ruta que no existe: %s", path.Base(f), m[1])
				}
			}
		}
	}
	if n < 20 {
		t.Errorf("solo se han encontrado %d formularios", n)
	}
}

// R-07. Si la base de datos fallaba durante una copia, el panel y el registro
// mostraban una dirección de memoria en lugar del motivo.
func TestRegresion07ErrorDeCopiaLegible(t *testing.T) {
	t.Parallel()
	a, err := Nueva(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	a.Cerrar()
	if _, err = a.hacerCopia("automática"); err == nil || strings.Contains(err.Error(), "0x") || !strings.Contains(err.Error(), "closed") {
		t.Errorf("mensaje poco claro: %v", err)
	}
}
