package app

// Pruebas de integración entre módulos: peticiones simultáneas, transacciones,
// archivos en disco, migraciones y copia programada. Las que arrancan el
// programa compilado están en integracion_test.go, en la raíz del proyecto.

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// aLaVez ejecuta n acciones simultáneas y cuenta cuántas responden 200.
func aLaVez(t *testing.T, n int, f func(i int) (int, map[string]string)) (bien int) {
	t.Helper()
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i := range n {
		wg.Go(func() {
			k, j := f(i)
			mu.Lock()
			defer mu.Unlock()
			if k == 200 {
				bien++
			} else if k != 422 {
				t.Errorf("respuesta %d inesperada: %v", k, j)
			}
		})
	}
	wg.Wait()
	return
}

func TestIntegracionDosPersonasALaVez(t *testing.T) { // RNF-09
	t.Parallel()
	b := nuevo(t)
	a := b.entra("admin")
	plaza := b.espacio("H1", "habitacion", "gato", 1, 0)
	var gatos []int64
	for i := range 8 {
		gatos = append(gatos, b.animal(p("Gato%d", i), "gato", "negativo", 0))
	}
	// Una sola plaza y ocho traslados a la vez: solo entra uno.
	if n := aLaVez(t, 8, func(i int) (int, map[string]string) {
		return a.envia(p("/animales/%d/trasladar", gatos[i]), nil, "destino", p("%d:0", plaza), "motivo", "x")
	}); n != 1 {
		t.Errorf("han entrado %d animales en una plaza", n)
	}
	b.igual("1", "SELECT count(*) FROM estancias WHERE espacio_id=? AND hasta IS NULL", plaza)
	// El mismo microchip registrado a la vez.
	if n := aLaVez(t, 6, func(int) (int, map[string]string) {
		return a.envia("/animales/nuevo", nil, ficha("chip", "941000000999999")...)
	}); n != 1 {
		t.Errorf("microchip duplicado: %d altas", n)
	}
	// Dos expedientes que se aprueban a la vez para el mismo animal.
	u := []string{a.bien("/adopciones", "animal", p("%d", gatos[7])), a.bien("/adopciones", "animal", p("%d", gatos[7]))}
	if n := aLaVez(t, 2, func(i int) (int, map[string]string) {
		return a.envia(u[i]+"/valorar", nil, "valoracion", "aprobada", "motivo", "x")
	}); n != 1 {
		t.Errorf("reservas simultáneas: %d", n)
	}
	// Consumos simultáneos: 10 unidades y doce peticiones.
	pr := a.bien("/productos", "nombre", "Pienso", "categoria", "alimentacion", "especie", "gato", "unidad", "kg")
	a.bien(pr+"/entrada", "origen", "donacion", "fecha", hoy(), "cantidad", "10")
	if n := aLaVez(t, 12, func(int) (int, map[string]string) {
		return a.envia("/consumos", nil, "producto", strings.TrimPrefix(pr, "/productos/"), "cantidad", "1", "tipo", "consumo", "espacio", p("%d", plaza))
	}); n != 10 {
		t.Errorf("se han servido %d de 10 unidades", n)
	}
	b.igual("0", "SELECT sum(restante) FROM lotes")
}

// Si algo falla a mitad, no queda ni una fila ni un archivo.
func TestIntegracionTodoONada(t *testing.T) {
	t.Parallel()
	b := nuevo(t)
	a := b.entra("admin")
	rec := b.espacio("ING", "ingreso", "gato", 1, 1)
	antes := b.q.Int("SELECT count(*) FROM auditoria")
	// El adjunto es válido, pero el resto del alta falla después de escribirlo.
	b.q.Exec("CREATE TRIGGER averia BEFORE INSERT ON auditoria WHEN NEW.entidad='apuntes' BEGIN SELECT RAISE(ABORT,'avería simulada'); END")
	n, j := a.envia("/economia", []byte("%PDF-1.4"), "tipo", "gasto", "fecha", hoy(), "importe", "5", "categoria", "otros", "concepto", "x", "medio", "tarjeta")
	if n != 500 || !strings.Contains(j["error"], "no se ha guardado nada") || strings.Contains(j["error"], "avería") {
		t.Errorf("respuesta ante una avería: %d %v", n, j)
	}
	a.mal(422, "elegir una jaula", "/animales/nuevo", ficha("destino", p("%d:0", rec))...)
	b.igual("0", "SELECT (SELECT count(*) FROM apuntes)+(SELECT count(*) FROM adjuntos)+(SELECT count(*) FROM animales)+(SELECT count(*) FROM restricciones)")
	b.igual(fmt.Sprint(antes), "SELECT count(*) FROM auditoria")
	if l, _ := os.ReadDir(filepath.Join(b.a.dir, "adjuntos")); len(l) != 0 {
		t.Errorf("han quedado %d archivos sueltos", len(l))
	}
}

// Una adopción recorre animales, espacios, salud, inventario y economía.
func TestIntegracionRecorridoCompleto(t *testing.T) {
	t.Parallel()
	b := nuevo(t)
	a := b.entra("admin")
	rec, hab := b.espacio("ING", "ingreso", "gato", 2, 1), b.espacio("H1", "habitacion", "gato", 1, 0)
	u := a.bien("/animales/nuevo", ficha("chip", "941000000000001", "ingreso", sumaDias(hoy(), -30), "destino", p("%d:%d", rec, b.q.Int("SELECT id FROM jaulas")))...)
	id := strings.TrimPrefix(u, "/animales/")
	a.bien(u+"/salud", "tipo", "prueba", "fecha", hoy(), "origen", "veterinario", "clinica", "C", "descripcion", "Test", "agente", b.agente("FELV"), "resultado", "negativo")
	a.bien("/restricciones/1/alta", "clinica", "C", "consulta", hoy(), "notas", "Sana")
	a.bien(u+"/trasladar", "destino", p("%d:0", hab), "motivo", "Alta")
	a.bien(u+"/estado", "estado", "disponible")
	med := a.bien("/productos", "nombre", "Pipeta", "categoria", "veterinaria", "especie", "gato", "unidad", "uds")
	a.bien(med+"/entrada", "origen", "compra", "fecha", hoy(), "cantidad", "4", "importe", "20", "medio", "tarjeta")
	a.bien("/consumos", "producto", "1", "cantidad", "1", "tipo", "consumo", "animal", id)
	d := a.bien("/adopciones", "animal", id)
	a.bien(d+"/valorar", "valoracion", "aprobada", "motivo", "Bien")
	a.bien(d + "/contrato")
	b.q.Exec("UPDATE adopciones SET creada=?,visita1=?,visita1_resultado='favorable'", sumaDias(hoy(), -20), sumaDias(hoy(), -10))
	a.bien(d+"/formalizar", "fecha", hoy(), "firmado", "1", "transporte", "1", "documentacion", "1", "donacion", "80", "medio", "bizum")
	b.igual("adoptado", "SELECT estado FROM animales WHERE id=?", id)
	b.igual("0", "SELECT count(*) FROM animales WHERE espacio_id=?", hab) // la plaza queda libre
	a.muestra("/economia", "60,00 €")                                     // 80 de donación menos 20 de compra
	a.muestra("/informes", "5,00 €")                                      // una de las cuatro pipetas, a cargo del animal
	a.muestra("/buscar?q=941000000000001", "Adoptado")
}

func TestIntegracionMigraciones(t *testing.T) { // RNF-12
	t.Parallel()
	dir := t.TempDir()
	a, err := Nueva(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	Q{a.db}.Exec("UPDATE ajustes SET valor='Sigue aquí' WHERE clave='nombre'")
	a.Cerrar()
	if a, err = Nueva(dir, false); err != nil {
		t.Fatal(err)
	}
	if s := (Q{a.db}).Ajuste("nombre"); s != "Sigue aquí" {
		t.Errorf("al reabrir: %s", s)
	}
	a.db.Exec("PRAGMA user_version=999")
	a.Cerrar()
	// Un programa antiguo no debe tocar los datos de uno más nuevo.
	if _, err = Nueva(dir, false); err == nil || !strings.Contains(err.Error(), "más nueva") {
		t.Errorf("ha abierto una base de datos más nueva: %v", err)
	}
}

func TestIntegracionCopiaMientrasSeTrabaja(t *testing.T) { // RNF-08, RNF-15
	t.Parallel()
	b := nuevo(t)
	a := b.entra("admin")
	destino := t.TempDir()
	b.q.Exec("UPDATE ajustes SET valor=? WHERE clave='copia_destino'", destino)
	ctx, fin := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := 0; ctx.Err() == nil; i++ {
			a.envia("/animales/nuevo", nil, ficha("nombre", p("N%d", i))...)
		}
	})
	time.Sleep(50 * time.Millisecond)
	zip, err := b.a.hacerCopia("manual")
	fin()
	wg.Wait()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "r")
	if _, err := Restaurar(zip, dir); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "protectora.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	q := Q{db}
	// La copia es una foto coherente: cada animal tiene su cuarentena.
	if n, m := q.Int("SELECT count(*) FROM animales"), q.Int("SELECT count(*) FROM restricciones"); n == 0 || n != m {
		t.Errorf("copia incoherente: %d animales y %d cuarentenas", n, m)
	}
	if l, _ := filepath.Glob(filepath.Join(destino, "*.parcial")); len(l) != 0 {
		t.Errorf("restos sin terminar: %v", l)
	}
}

func TestIntegracionArchivoDemasiadoGrande(t *testing.T) {
	t.Parallel()
	b := nuevo(t)
	c := b.entra("cuida")
	id := b.animal("Misi", "gato", "negativo", 0)
	// Un poco más de 25 MB: cabe en la petición, pero supera el máximo por archivo.
	n, j := c.envia(p("/animales/%d/adjunto", id), append([]byte("%PDF-1.4"), bytes.Repeat([]byte("x"), maxAdjunto)...), "clase", "informe")
	if n != 422 || !strings.Contains(j["error"], "25 MB") {
		t.Errorf("%d %v", n, j)
	}
	b.igual("0", "SELECT count(*) FROM adjuntos")
}
