package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
	"golang.org/x/crypto/bcrypt"
)

const claveTest = "clave-de-prueba"

type banco struct {
	t   *testing.T
	a   *App
	q   Q
	srv *httptest.Server
}

type cliente struct {
	b *banco
	h *http.Client
}

func nuevo(t *testing.T) *banco {
	t.Helper()
	a, err := Nueva(filepath.Join(t.TempDir(), "datos con espacios"), false)
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(a.Handler())
	t.Cleanup(func() { s.Close(); a.Cerrar() })
	b := &banco{t, a, Q{a.db}, s}
	h, _ := bcrypt.GenerateFromPassword([]byte(claveTest), bcrypt.MinCost)
	b.q.Exec("INSERT INTO usuarios(usuario,nombre,clave,rol,autoriza,creado) VALUES('admin','Ada',?,'admin',1,?),('cuida','Cuidador',?,'cuidador',0,?),('jefe','Autorizado',?,'cuidador',1,?)",
		string(h), ahora(), string(h), ahora(), string(h), ahora())
	return b
}

func (b *banco) entra(u string) *cliente {
	b.t.Helper()
	j, _ := cookiejar.New(nil)
	c := &cliente{b, &http.Client{Jar: j, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	c.bien("/entrar", "usuario", u, "clave", claveTest)
	return c
}

func (c *cliente) envia(ruta string, archivo []byte, kv ...string) (int, map[string]string) {
	c.b.t.Helper()
	var buf bytes.Buffer
	m := multipart.NewWriter(&buf)
	for i := 0; i < len(kv); i += 2 {
		m.WriteField(kv[i], kv[i+1])
	}
	if archivo != nil {
		w, _ := m.CreateFormFile("archivos", "informe.pdf")
		w.Write(archivo)
	}
	m.Close()
	r, _ := http.NewRequest("POST", c.b.srv.URL+ruta, &buf)
	r.Header.Set("Content-Type", m.FormDataContentType())
	r.Header.Set("X-Parcial", "1")
	res, err := c.h.Do(r)
	if err != nil {
		c.b.t.Fatal(err)
	}
	defer res.Body.Close()
	var j map[string]string
	json.NewDecoder(res.Body).Decode(&j)
	return res.StatusCode, j
}

func (c *cliente) bien(ruta string, kv ...string) string {
	c.b.t.Helper()
	n, j := c.envia(ruta, nil, kv...)
	if n != 200 {
		c.b.t.Fatalf("POST %s: %d %v", ruta, n, j)
	}
	return j["ir"]
}

// mal comprueba que se rechaza con un mensaje que contiene el texto dado.
func (c *cliente) mal(codigo int, contiene, ruta string, kv ...string) {
	c.b.t.Helper()
	n, j := c.envia(ruta, nil, kv...)
	if n != codigo || !strings.Contains(j["error"], contiene) {
		c.b.t.Fatalf("POST %s: se esperaba %d «%s» y llegó %d %v", ruta, codigo, contiene, n, j)
	}
}

func (c *cliente) ve(ruta string) (int, string) {
	c.b.t.Helper()
	r, err := c.h.Get(c.b.srv.URL + ruta)
	if err != nil {
		c.b.t.Fatal(err)
	}
	defer r.Body.Close()
	x, _ := io.ReadAll(r.Body)
	return r.StatusCode, string(x)
}

func (b *banco) espacio(cod, tipo, esp string, cap, jaulas int) int64 {
	id := b.q.Exec("INSERT INTO espacios(codigo,nombre,tipo,especie,capacidad) VALUES(?,?,?,?,?)", cod, cod, tipo, esp, cap)
	for i := 1; i <= jaulas; i++ {
		b.q.Exec("INSERT INTO jaulas(espacio_id,codigo) VALUES(?,?)", id, fmt.Sprintf("J%d", i))
	}
	return id
}

// animal crea uno sano, vacunado y disponible, alojado si se indica espacio.
func (b *banco) animal(nombre, especie, felv string, espacio int64) int64 {
	id := b.q.Exec("INSERT INTO animales(especie,nombre,estado,ingreso,felv,vacunacion,creado,nacimiento,chip) VALUES(?,?,'disponible',?,?,'completa',?,?,?)",
		especie, nombre, sumaDias(hoy(), -60), felv, ahora(), sumaDias(hoy(), -900), "CHIP"+fmt.Sprintf("%08d", b.q.Int("SELECT count(*) FROM animales")))
	if espacio != 0 {
		b.q.Exec("UPDATE animales SET espacio_id=? WHERE id=?", espacio, id)
		b.q.Exec("INSERT INTO estancias(animal_id,espacio_id,desde,motivo) VALUES(?,?,?,'prueba')", id, espacio, sumaDias(hoy(), -30)+" 10:00")
	}
	return id
}

func (b *banco) agente(cod string) string {
	return b.q.Str("SELECT id FROM agentes WHERE codigo=?", cod)
}
func p(f string, a ...any) string     { return fmt.Sprintf(f, a...) }
func tiene(l []string, s string) bool { return strings.Contains(strings.Join(l, "|"), s) }

func TestEspecieCapacidadYEstadoSonFirmes(t *testing.T) {
	b := nuevo(t)
	perros, patio := b.espacio("P1", "habitacion", "perro", 1, 0), b.espacio("PAT", "patio", "ambas", 5, 0)
	gato := b.animal("Misi", "gato", "negativo", 0)
	if ev := evaluarTraslado(b.q, gato, perros, 0, false); !tiene(ev.Firmes, "solo para perros") || ev.Salvable() {
		t.Fatalf("gato en espacio de perros: %+v", ev)
	}
	b.animal("Toby", "perro", "desconocido", patio)
	if ev := evaluarTraslado(b.q, gato, patio, 0, false); !tiene(ev.Firmes, "otra especie") {
		t.Fatalf("mezcla en patio: %+v", ev)
	}
	b.animal("Rex", "perro", "desconocido", perros)
	otro := b.animal("Lur", "perro", "desconocido", 0)
	if ev := evaluarTraslado(b.q, otro, perros, 0, false); !tiene(ev.Firmes, "Capacidad completa") {
		t.Fatalf("capacidad: %+v", ev)
	}
	b.q.Exec("UPDATE espacios SET estado='limpieza',capacidad=9 WHERE id=?", perros)
	if ev := evaluarTraslado(b.q, otro, perros, 0, false); !tiene(ev.Firmes, "en limpieza") {
		t.Fatalf("limpieza: %+v", ev)
	}
	// Una excepción no puede saltarse un bloqueo firme, ni siquiera un administrador.
	b.entra("admin").mal(422, "no permitido", p("/animales/%d/trasladar", gato), "destino", p("%d:0", perros), "motivo", "x", "excepcion", "urgente", "excepcion_hasta", hoy())
}

func TestFeLVyFIVSeTratanDistinto(t *testing.T) {
	b := nuevo(t)
	sala := b.espacio("G1", "convivencia", "gato", 9, 0)
	felv := b.espacio("GF", "convivencia", "gato", 9, 0)
	b.q.Exec("UPDATE espacios SET agente_id=? WHERE id=?", b.agente("FELV"), felv)
	b.animal("Residente", "gato", "negativo", sala)
	pos, desc, neg := b.animal("Pos", "gato", "positivo", 0), b.animal("Desc", "gato", "desconocido", 0), b.animal("Neg", "gato", "negativo", 0)
	if ev := evaluarTraslado(b.q, pos, sala, 0, true); !tiene(ev.Sanitarios, "FeLV") {
		t.Fatalf("positivo con negativo: %+v", ev)
	}
	if ev := evaluarTraslado(b.q, desc, sala, 0, true); !tiene(ev.Sanitarios, "no tiene resultado de FeLV") {
		t.Fatalf("sin test: %+v", ev)
	}
	if ev := evaluarTraslado(b.q, neg, felv, 0, true); !tiene(ev.Sanitarios, "reservado a casos") {
		t.Fatalf("negativo en sala FeLV: %+v", ev)
	}
	if ev := evaluarTraslado(b.q, pos, felv, 0, true); ev.Bloquea() {
		t.Fatalf("positivo en sala FeLV: %+v", ev)
	}
	b.q.Exec("UPDATE animales SET fiv='positivo' WHERE id=?", neg)
	if ev := evaluarTraslado(b.q, neg, sala, 0, true); ev.Bloquea() || !tiene(ev.Avisos, "FIV") {
		t.Fatalf("FIV debe avisar, no bloquear: %+v", ev)
	}
}

func TestIngresoCuarentenaYAltaDocumentada(t *testing.T) {
	b := nuevo(t)
	rec, sala := b.espacio("ING", "ingreso", "gato", 4, 2), b.espacio("G1", "convivencia", "gato", 9, 0)
	c, j := b.entra("cuida"), b.entra("jefe")
	jaula := b.q.Int("SELECT min(id) FROM jaulas")
	// Basta con especie y fecha.
	base := []string{"especie", "gato", "sexo", "desconocido", "tamano", "desconocido", "vacunacion", "desconocida", "esterilizado", "desconocido", "ingreso", hoy()}
	c.mal(422, "elegir una jaula", "/animales/nuevo", append(base, "destino", p("%d:0", rec))...)
	c.mal(422, "cuarentena", "/animales/nuevo", append(base, "destino", p("%d:0", sala))...)
	if n := b.q.Int("SELECT count(*) FROM animales"); n != 0 {
		t.Fatalf("un ingreso rechazado no debe dejar datos: %d", n)
	}
	url := c.bien("/animales/nuevo", append(base, "destino", p("%d:%d", rec, jaula))...)
	id := strings.TrimPrefix(url, "/animales/")
	if e := b.q.Str("SELECT estado FROM animales WHERE id=?", id); e != "cuarentena" {
		t.Fatal(e)
	}
	r := b.q.Str("SELECT id FROM restricciones WHERE animal_id=?", id)
	alta := []string{"clinica", "Clínica Vet", "consulta", hoy(), "notas", "Sano"}
	c.mal(403, "autorización", "/restricciones/"+r+"/alta", alta...)
	j.mal(422, "clínica", "/restricciones/"+r+"/alta", "consulta", hoy(), "notas", "ok")
	c.mal(422, "admite", "/animales/"+id+"/reingreso", "motivo", "x")
	c.mal(422, "trámite", "/animales/"+id+"/estado", "estado", "disponible")
	j.bien("/restricciones/"+r+"/alta", alta...)
	if e := b.q.Str("SELECT estado FROM animales WHERE id=?", id); e != "evaluacion" {
		t.Fatal(e)
	}
}

func TestAislamientoBloqueaContactosYExcepciones(t *testing.T) {
	b := nuevo(t)
	sala, ais := b.espacio("G1", "convivencia", "gato", 9, 0), b.espacio("AIS", "aislamiento", "gato", 4, 2)
	otra := b.espacio("G2", "convivencia", "gato", 9, 0)
	enfermo, contacto := b.animal("Enfermo", "gato", "negativo", sala), b.animal("Contacto", "gato", "negativo", sala)
	c, j := b.entra("cuida"), b.entra("jefe")
	ruta := p("/animales/%d/aislar", enfermo)
	c.mal(422, "clínica", ruta, "agente", b.agente("PANLEU"), "certeza", "confirmado", "inicio", hoy(), "medidas", "x")
	c.mal(404, "esa enfermedad", ruta, "agente", b.agente("PARVO"), "certeza", "sospecha", "inicio", hoy(), "medidas", "x")
	c.bien(ruta, "agente", b.agente("PANLEU"), "certeza", "sospecha", "inicio", hoy(), "medidas", "Aislar")
	r := b.q.Int("SELECT max(id) FROM restricciones")
	if l := contactos(b.q, r); len(l) != 1 || l[0]["nombre"] != "Contacto" {
		t.Fatalf("contactos: %v", l)
	}
	if len(exposiciones(b.q, contacto)) != 1 || len(noAptos(b.q)) != 1 {
		t.Fatal("faltan la exposición o el aviso de ubicación no apta")
	}
	tr := p("/animales/%d/trasladar", enfermo)
	c.mal(422, "aislamiento activo", tr, "destino", p("%d:0", otra), "motivo", "x")
	exc := []string{"destino", p("%d:0", otra), "motivo", "x", "excepcion", "Avería", "excepcion_hasta", hoy()}
	c.mal(403, "autorización", tr, exc...)
	j.mal(422, "indicación veterinaria", tr, exc...)
	j.bien(tr, append(exc, "excepcion_vet", "Clínica, hoy")...)
	if b.q.Int("SELECT count(*) FROM auditoria WHERE detalle LIKE '%EXCEPCIÓN%'") != 1 {
		t.Fatal("la excepción no consta en auditoría")
	}
	c.bien(tr, "destino", p("%d:%d", ais, b.q.Int("SELECT min(id) FROM jaulas")), "motivo", "Aislar")
	if len(noAptos(b.q)) != 0 || b.q.Int("SELECT count(*) FROM estancias WHERE animal_id=? AND hasta IS NULL", enfermo) != 1 {
		t.Fatal("ubicación final incorrecta")
	}
	// Otro animal con distinta enfermedad no comparte jaula.
	if b.q.Exec("UPDATE jaulas SET capacidad=3"); !tiene(evaluarTraslado(b.q, contacto, ais, b.q.Int("SELECT min(id) FROM jaulas"), false).Sanitarios, "Compartiría") {
		t.Fatal("compartir jaula con un aislado debe bloquearse")
	}
}

func TestIntroduccionPorFases(t *testing.T) {
	b := nuevo(t)
	sala := b.espacio("G1", "convivencia", "gato", 9, 0)
	origen := b.espacio("G2", "habitacion", "gato", 2, 0)
	res, nue := b.animal("Residente", "gato", "negativo", sala), b.animal("Nuevo", "gato", "negativo", origen)
	c, j := b.entra("cuida"), b.entra("jefe")
	c.mal(422, "introducción progresiva", p("/animales/%d/trasladar", nue), "destino", p("%d:0", sala), "motivo", "x")
	url := c.bien(p("/animales/%d/introducir", nue), "espacio", p("%d", sala))
	c.mal(403, "autorización", url, "accion", "avanzar", "observaciones", "bien")
	j.bien(url, "accion", "avanzar", "observaciones", "bien")
	c.bien(url, "accion", "retroceder", "observaciones", "bufidos")
	j.bien(url, "accion", "avanzar", "observaciones", "mejor")
	j.mal(422, "fase de convivencia", url, "accion", "integrar", "observaciones", "x")
	// Una incompatibilidad registrada impide la convivencia.
	c.bien(p("/animales/%d/relacion", nue), "otro", p("%d", res), "valor", "incompatible", "motivo", "pelea")
	j.mal(422, "no pueden convivir", url, "accion", "avanzar", "observaciones", "x")
	c.bien(p("/animales/%d/relacion", nue), "otro", p("%d", res), "valor", "compatible", "motivo", "ya se toleran")
	j.bien(url, "accion", "avanzar", "observaciones", "tranquilos")
	if b.q.Int("SELECT espacio_id FROM animales WHERE id=?", nue) != sala {
		t.Fatal("la fase 3 debe trasladar al animal")
	}
	c.mal(422, "Primero traslada", url, "accion", "retirar", "observaciones", "x")
	j.bien(url, "accion", "integrar", "observaciones", "integrado")
	j.mal(422, "cerrada", url, "accion", "observar", "observaciones", "x")
}

func TestHistorialInalterableYTests(t *testing.T) {
	b := nuevo(t)
	id := b.animal("Misi", "gato", "desconocido", 0)
	c := b.entra("cuida")
	ruta := p("/animales/%d/salud", id)
	ev := func(kv ...string) []string {
		return append([]string{"fecha", hoy(), "origen", "veterinario", "clinica", "Vet", "descripcion", "d"}, kv...)
	}
	c.mal(422, "Un diagnóstico", ruta, "tipo", "diagnostico", "fecha", hoy(), "origen", "cuidador", "descripcion", "d")
	c.bien(ruta, ev("tipo", "prueba", "agente", b.agente("FELV"), "resultado", "pendiente")...)
	e1 := b.q.Str("SELECT max(id) FROM eventos_salud")
	if len(pruebasPendientes(b.q, id)) != 1 || b.q.Str("SELECT felv FROM animales WHERE id=?", id) != "pendiente" {
		t.Fatal("prueba pendiente no reflejada")
	}
	c.bien(ruta, ev("tipo", "prueba", "agente", b.agente("FELV"), "resultado", "negativo", "corrige", e1)...)
	if len(pruebasPendientes(b.q, id)) != 0 || b.q.Str("SELECT felv FROM animales WHERE id=?", id) != "negativo" || b.q.Str("SELECT fiv FROM animales WHERE id=?", id) != "desconocido" {
		t.Fatal("el resultado no actualiza solo FeLV")
	}
	for _, s := range []string{"DELETE FROM eventos_salud", "UPDATE eventos_salud SET descripcion='x'", "DELETE FROM auditoria", "UPDATE auditoria SET usuario='x'"} {
		if _, err := b.a.db.Exec(s); err == nil {
			t.Fatalf("la base de datos ha permitido: %s", s)
		}
	}
}

func TestAdopcionCompleta(t *testing.T) {
	b := nuevo(t)
	sala := b.espacio("G1", "convivencia", "gato", 9, 0)
	id := b.animal("Misi", "gato", "negativo", sala)
	a, c := b.entra("admin"), b.entra("cuida")
	for _, s := range []string{"Llamar al 612 345 678", "ana@example.com", "DNI 12345678Z", "X1234567L", "+34 93 123 45 67 no, 931234567"} {
		c.mal(422, "papel", "/adopciones", "animal", p("%d", id), "notas", s)
	}
	url := c.bien("/adopciones", "animal", p("%d", id), "notas", "Piso con balcón protegido, 2 gatos")
	otra := c.bien("/adopciones", "animal", p("%d", id))
	c.mal(403, "administrador", url+"/valorar", "valoracion", "aprobada", "motivo", "ok")
	a.mal(422, "aprobada", url+"/contrato")
	a.bien(url+"/valorar", "valoracion", "aprobada", "motivo", "Hogar adecuado")
	a.mal(422, "", otra+"/valorar", "valoracion", "aprobada", "motivo", "ok")
	a.bien(url + "/contrato")
	entrega := []string{"fecha", hoy(), "firmado", "1", "transporte", "1", "documentacion", "1", "medio", "efectivo", "donacion", "120,50"}
	a.mal(422, "Falta registrar la primera visita", url+"/formalizar", entrega...)
	b.q.Exec("UPDATE adopciones SET creada=?", sumaDias(hoy(), -20))
	c.bien(url+"/visita", "fecha", hoy(), "resultado", "favorable")
	a.mal(422, "mismo día de la primera visita", url+"/formalizar", entrega...)
	b.q.Exec("UPDATE adopciones SET visita1=? WHERE visita1 IS NOT NULL", sumaDias(hoy(), -2))
	a.mal(422, "periodo de reflexión", url+"/formalizar", entrega...)
	b.q.Exec("UPDATE adopciones SET visita1=? WHERE visita1 IS NOT NULL", sumaDias(hoy(), -8))
	for i, campo := range []string{"firmado", "transporte", "documentacion"} {
		k := append([]string{}, entrega...)
		k[3+2*i] = ""
		n, j := a.envia(url+"/formalizar", nil, k...)
		if n != 422 {
			t.Fatalf("sin %s se ha formalizado: %v", campo, j)
		}
	}
	a.bien(url+"/formalizar", entrega...)
	x := b.q.Fila("SELECT * FROM animales WHERE id=?", id)
	if x["estado"] != "adoptado" || x["espacio_id"] != "" || x["salida"] != hoy() {
		t.Fatalf("animal: %v", x)
	}
	if n := b.q.Int("SELECT importe_cent FROM apuntes WHERE categoria='donacion_adopcion'"); n != 12050 {
		t.Fatalf("donación: %d", n)
	}
	if l := b.q.Str("SELECT chip_limite FROM adopciones WHERE fecha IS NOT NULL"); l != sumaDias(hoy(), 30) {
		t.Fatalf("plazo de titularidad: %s", l)
	}
	if e := b.q.Str("SELECT estado FROM adopciones WHERE id<>?", strings.TrimPrefix(url, "/adopciones/")); e != "cancelada" {
		t.Fatalf("la otra solicitud sigue %s", e)
	}
	seg := b.q.Filas("SELECT * FROM seguimientos ORDER BY numero")
	if len(seg) != 3 || seg[0]["prevista"] != sumaMeses(hoy(), 3) || seg[1]["prevista"] != sumaMeses(hoy(), 6) || seg[2]["prevista"] != sumaMeses(hoy(), 12) {
		t.Fatalf("seguimientos: %v", seg)
	}
	c.mal(422, "teléfono", p("/seguimientos/%v", seg[0]["id"]), "fecha", hoy(), "notas", "tel 612345678")
	for _, s := range seg {
		c.bien(p("/seguimientos/%v", s["id"]), "fecha", hoy())
	}
	if e := b.q.Str("SELECT estado FROM adopciones WHERE fecha IS NOT NULL"); e != "completada" {
		t.Fatal(e)
	}
	c.bien(url+"/tramite", "tramite", "aiac", "fecha", hoy())
	a.bien(url+"/cerrar", "motivo", "Alergia")
	if e := b.q.Str("SELECT estado FROM animales WHERE id=?", id); e != "cuarentena" || b.q.Int("SELECT count(*) FROM restricciones WHERE animal_id=? AND fin IS NULL", id) != 1 {
		t.Fatalf("la devolución debe volver a cuarentena: %s", e)
	}
}

func TestSinCamposDeAdoptante(t *testing.T) {
	b := nuevo(t)
	for _, c := range b.q.Filas("SELECT name FROM pragma_table_info('adopciones')") {
		if regexp.MustCompile(`dni|nif|telefono|correo|email|direccion|domicilio|adoptante|apellido`).MatchString(c["name"].(string)) {
			t.Errorf("campo personal: %v", c["name"])
		}
	}
	if d := datoPersonal("Contrato C-2027-0001, chip 941000012345678, visita 2027-01-15 a las 10:30"); d != "" {
		t.Errorf("falso positivo: %s", d)
	}
}

func TestInventarioPorLotes(t *testing.T) {
	b := nuevo(t)
	a, c := b.entra("admin"), b.entra("cuida")
	sala, gato := b.espacio("G1", "convivencia", "gato", 9, 0), b.animal("Misi", "gato", "negativo", 0)
	url := a.bien("/productos", "nombre", "Pienso", "categoria", "alimentacion", "especie", "gato", "unidad", "kg", "minimo", "10")
	ent := func(or, n, imp, cad string) {
		a.bien(url+"/entrada", "origen", or, "fecha", hoy(), "cantidad", n, "importe", imp, "caducidad", cad, "medio", "tarjeta")
	}
	ent("compra", "10", "25,00", "2099-01-01")
	ent("donacion", "4,5", "", "2098-01-01")
	if n := b.q.Int("SELECT sum(importe_cent) FROM apuntes"); n != 2500 {
		t.Fatalf("solo la compra es un gasto: %d", n)
	}
	pr := strings.TrimPrefix(url, "/productos/")
	c.mal(422, "zona o el animal", "/consumos", "producto", pr, "cantidad", "1", "tipo", "consumo")
	c.mal(403, "administrador", "/consumos", "producto", pr, "cantidad", "1", "tipo", "perdida", "notas", "x")
	c.bien("/consumos", "producto", pr, "cantidad", "6", "tipo", "consumo", "espacio", p("%d", sala))
	if s := b.q.Filas("SELECT l.origen,s.cantidad FROM salidas s JOIN lotes l ON l.id=s.lote_id ORDER BY s.id"); len(s) != 2 || s[0]["origen"] != "donacion" || decimal(s[1]["cantidad"]) != 1.5 {
		t.Fatalf("debe salir antes lo que antes caduca: %v", s)
	}
	c.mal(422, "No hay suficiente: quedan 8,5 kg", "/consumos", "producto", pr, "cantidad", "9", "tipo", "consumo", "espacio", p("%d", sala))
	if n := b.q.Num("SELECT sum(restante) FROM lotes"); n != 8.5 {
		t.Fatalf("un consumo rechazado no debe descontar: %v", n)
	}
	a.bien("/pedidos/reponer")
	a.mal(422, "No falta nada", "/pedidos/reponer")
	o := b.q.Fila("SELECT * FROM pedidos")
	if decimal(o["cantidad"]) != 11.5 {
		t.Fatalf("recomendado: %v", o)
	}
	rec := []string{"accion", "recibir", "fecha", hoy(), "medio", "tarjeta", "cantidad"}
	a.bien(p("/pedidos/%v", o["id"]), append(rec, "5")...)
	if e := b.q.Str("SELECT estado FROM pedidos"); e != "solicitado" {
		t.Fatalf("recepción parcial: %s", e)
	}
	a.bien(p("/pedidos/%v", o["id"]), append(rec, "6,5")...)
	if e := b.q.Str("SELECT estado FROM pedidos"); e != "recibido" {
		t.Fatal(e)
	}
	med := strings.TrimPrefix(a.bien("/productos", "nombre", "Pastillas", "categoria", "veterinaria", "especie", "gato", "unidad", "uds"), "/productos/")
	a.bien("/productos/"+med+"/entrada", "origen", "donacion", "fecha", hoy(), "cantidad", "5")
	c.mal(422, "por animal", "/consumos", "producto", med, "cantidad", "1", "tipo", "consumo", "espacio", p("%d", sala))
	c.bien("/consumos", "producto", med, "cantidad", "1", "tipo", "consumo", "animal", p("%d", gato))
}

func TestEconomiaYExportaciones(t *testing.T) {
	b := nuevo(t)
	a := b.entra("admin")
	mov := func(tipo, imp, con string) {
		a.bien("/economia", "tipo", tipo, "fecha", hoy(), "importe", imp, "categoria", "otros", "concepto", con, "medio", "bizum")
	}
	mov("ingreso", "1234,56", "Donació Plaça ñ €")
	mov("gasto", "34.5", "=1+1")
	mov("gasto", "99", "Error")
	a.mal(422, "importe", "/economia", "tipo", "gasto", "fecha", hoy(), "importe", "1.234,56", "categoria", "otros", "concepto", "x", "medio", "bizum")
	a.bien(p("/apuntes/%d/anular", b.q.Int("SELECT max(id) FROM apuntes")), "motivo", "duplicado")
	_, pag := a.ve("/economia")
	if !strings.Contains(pag, "1.200,06 €") {
		t.Fatal("balance incorrecto")
	}
	n, x := a.ve("/economia/informe.xlsx")
	f, err := excelize.OpenReader(strings.NewReader(x))
	if n != 200 || err != nil {
		t.Fatal(n, err)
	}
	if v, _ := f.GetCellValue("Resumen", "C6", excelize.Options{RawCellValue: true}); v != "1200.06" {
		t.Fatalf("balance en Excel: %s", v)
	}
	if fo, _ := f.GetCellFormula("Movimientos", "E3"); fo != "" {
		t.Fatal("un concepto no debe convertirse en fórmula")
	}
	if n, x := a.ve("/economia/informe.pdf"); n != 200 || !strings.HasPrefix(x, "%PDF") {
		t.Fatal("PDF no válido")
	}
}

func TestPermisos(t *testing.T) {
	b := nuevo(t)
	a, c := b.entra("admin"), b.entra("cuida")
	pdf := []byte("%PDF-1.4 prueba")
	if n, j := a.envia("/economia", pdf, "tipo", "gasto", "fecha", hoy(), "importe", "1", "categoria", "otros", "concepto", "x", "medio", "bizum"); n != 200 {
		t.Fatal(j)
	}
	for _, r := range []string{"/economia", "/informes", "/usuarios", "/ajustes", "/auditoria", "/espacios/nuevo", "/economia/informe.xlsx", "/adjuntos/1"} {
		if n, _ := c.ve(r); n != 403 {
			t.Errorf("cuidador en %s: %d", r, n)
		}
		if n, _ := a.ve(r); n != 200 {
			t.Errorf("admin en %s: %d", r, n)
		}
	}
	for _, r := range []string{"/usuarios", "/ajustes", "/copias", "/productos", "/pedidos", "/espacios/nuevo", "/protocolos/1"} {
		c.mal(403, "administrador", r)
	}
	anon := &cliente{b, &http.Client{CheckRedirect: a.h.CheckRedirect}}
	if n, _ := anon.ve("/animales"); n != 303 {
		t.Errorf("sin sesión: %d", n)
	}
	anon.mal(401, "caducado", "/animales/nuevo")
	anon.mal(422, "ya está configurada", "/primer-uso")
	a.mal(422, "ti mismo", "/usuarios/1", "nombre", "Ada", "rol", "cuidador", "activo", "1")
	// Desactivar corta la sesión abierta.
	a.bien("/usuarios/2", "nombre", "Cuidador", "rol", "cuidador")
	if n, _ := c.ve("/animales"); n != 303 {
		t.Errorf("usuario desactivado: %d", n)
	}
	// Inactividad.
	b.q.Exec("UPDATE sesiones SET vista=?", time.Now().Add(-31*time.Minute).Format(fSesion))
	if n, _ := a.ve("/"); n != 303 {
		t.Errorf("sesión caducada: %d", n)
	}
	// Envíos desde otra web.
	r, _ := http.NewRequest("POST", b.srv.URL+"/entrar", strings.NewReader(url.Values{"usuario": {"admin"}, "clave": {claveTest}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Origin", "http://otra.example")
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 403 {
		t.Errorf("petición de otro origen: %d", res.StatusCode)
	}
	for range maxIntentos {
		anon.mal(422, "incorrectos", "/entrar", "usuario", "jefe", "clave", "no")
	}
	anon.mal(422, "Demasiados", "/entrar", "usuario", "jefe", "clave", claveTest)
}

func TestAdjuntosPorContenido(t *testing.T) {
	b := nuevo(t)
	c := b.entra("cuida")
	id := b.animal("Misi", "gato", "negativo", 0)
	ruta := p("/animales/%d/adjunto", id)
	if n, _ := c.envia(ruta, []byte("<html><script>alert(1)</script>"), "clase", "informe"); n != 422 {
		t.Fatalf("HTML con nombre .pdf aceptado: %d", n)
	}
	if n, j := c.envia(ruta, []byte("%PDF-1.4"), "clase", "informe"); n != 200 {
		t.Fatal(j)
	}
	l, _ := os.ReadDir(filepath.Join(b.a.dir, "adjuntos"))
	if len(l) != 1 {
		t.Fatalf("quedan %d archivos en disco", len(l))
	}
}

func TestCopiaYRestauracion(t *testing.T) {
	b := nuevo(t)
	c := b.entra("cuida")
	id := b.animal("Antes", "gato", "negativo", 0)
	if n, j := c.envia(p("/animales/%d/adjunto", id), []byte("%PDF-1.4 original"), "clase", "informe"); n != 200 {
		t.Fatal(j)
	}
	destino := t.TempDir()
	b.q.Exec("UPDATE ajustes SET valor=? WHERE clave='copia_destino'", destino)
	b.q.Exec("UPDATE ajustes SET valor='3' WHERE clave='copia_conservar'")
	for _, n := range []string{"protectora-20200101-000000.zip", "protectora-20200102-000000.zip", "protectora-20200103-000000.zip", "ajeno.zip"} {
		os.WriteFile(filepath.Join(destino, n), nil, 0o600)
	}
	if !b.a.tocaCopia(time.Now()) {
		t.Fatal("debería tocar copia")
	}
	zip, err := b.a.hacerCopia("manual")
	if err != nil {
		t.Fatal(err)
	}
	if b.a.tocaCopia(time.Now()) {
		t.Fatal("ya hay copia reciente")
	}
	l, _ := os.ReadDir(destino)
	if len(l) != 4 { // tres copias y el archivo ajeno
		t.Fatalf("conservación: %v", l)
	}
	// Restaurar en otra carpeta que ya tiene datos.
	dir := filepath.Join(t.TempDir(), "datos")
	os.MkdirAll(dir, 0o700)
	os.WriteFile(filepath.Join(dir, "viejo.txt"), []byte("x"), 0o600)
	previo, err := Restaurar(zip, dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(previo, "viejo.txt")); err != nil {
		t.Fatal("los datos anteriores deben conservarse")
	}
	r, err := Nueva(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Cerrar()
	q := Q{r.db}
	x, err := os.ReadFile(filepath.Join(dir, "adjuntos", q.Str("SELECT archivo FROM adjuntos")))
	if q.Str("SELECT nombre FROM animales") != "Antes" || err != nil || string(x) != "%PDF-1.4 original" {
		t.Fatal("la restauración no coincide")
	}
	// Una copia dañada no toca nada.
	crudo, _ := os.ReadFile(zip)
	mala := filepath.Join(t.TempDir(), "mala.zip")
	os.WriteFile(mala, crudo[:len(crudo)/2], 0o600)
	if _, err := Restaurar(mala, filepath.Join(t.TempDir(), "x")); err == nil {
		t.Fatal("se ha aceptado una copia dañada")
	}
	// El fallo queda registrado y se avisa.
	b.q.Exec("UPDATE ajustes SET valor=? WHERE clave='copia_destino'", filepath.Join(destino, "no-existe"))
	if _, err := b.a.hacerCopia("automática"); err == nil {
		t.Fatal("debería fallar")
	}
	if _, pag := b.entra("admin").ve("/"); !strings.Contains(pag, "La última copia de seguridad ha fallado") {
		t.Fatal("falta el aviso")
	}
}

func TestFechas(t *testing.T) {
	for _, x := range [][3]string{{"2026-11-30", "3", "2027-02-28"}, {"2027-01-31", "3", "2027-04-30"}, {"2028-02-29", "12", "2029-02-28"}, {"2027-01-15", "6", "2027-07-15"}} {
		if r := sumaMeses(x[0], int(entero(x[1]))); r != x[2] {
			t.Errorf("%s + %s meses = %s", x[0], x[1], r)
		}
	}
	if euros(int64(-123456789)) != "-1.234.567,89 €" {
		t.Error(euros(int64(-123456789)))
	}
}

// Recorre todas las páginas con los datos de ejemplo: ninguna debe fallar.
func TestTodasLasPaginas(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "demo")
	clave, err := Demo(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Demo(dir); err == nil {
		t.Fatal("no debe escribir sobre datos existentes")
	}
	a, err := Nueva(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(a.Handler())
	defer func() { s.Close(); a.Cerrar() }()
	b := &banco{t, a, Q{a.db}, s}
	j, _ := cookiejar.New(nil)
	c := &cliente{b, &http.Client{Jar: j}}
	c.bien("/entrar", "usuario", "admin", "clave", clave)
	canela := b.q.Int("SELECT id FROM animales WHERE nombre='Canela'")
	ad := c.bien("/adopciones", "animal", p("%d", canela))
	c.bien(ad+"/valorar", "valoracion", "aprobada", "motivo", "ok")
	c.bien(ad + "/contrato")
	rutas := []string{"/", "/buscar?q=can", "/animales", "/animales?estado=todos&ambito=gatos&edad=adulto&q=%25", "/animales/nuevo", p("/animales/%d/ficha", canela), "/espacios", "/espacios/nuevo", "/introducciones", "/adopciones",
		ad, ad + "/contrato", "/inventario", "/pedidos", "/economia", "/informes", "/protocolos", "/usuarios", "/ajustes", "/auditoria", "/mi-clave", "/evaluar?animal=1&destino=4:0"}
	for _, x := range b.q.Filas("SELECT id FROM animales") {
		rutas = append(rutas, p("/animales/%v", x["id"]), p("/animales/%v/editar", x["id"]))
	}
	for _, x := range b.q.Filas("SELECT id FROM espacios") {
		rutas = append(rutas, p("/espacios/%v", x["id"]), p("/espacios/%v/editar", x["id"]))
	}
	for _, x := range b.q.Filas("SELECT id FROM productos") {
		rutas = append(rutas, p("/productos/%v", x["id"]))
	}
	for _, r := range rutas {
		n, h := c.ve(r)
		if n != 200 || strings.Contains(h, "no value") || strings.Contains(h, "ZgotmplZ") {
			t.Errorf("%s: %d", r, n)
		}
	}
}

// RNF-03: biblioteca y ficha por debajo de 2 s con 10.000 animales.
func TestRendimiento(t *testing.T) {
	b := nuevo(t)
	tx, _ := b.a.db.Begin()
	q := Q{tx}
	for i := range 10000 {
		id := q.Exec("INSERT INTO animales(especie,nombre,estado,ingreso,creado,raza,chip) VALUES('gato',?,'evaluacion',?,?,'Común',?)", p("Gato %d", i), hoy(), ahora(), p("9410%011d", i))
		q.Exec("INSERT INTO conducta(animal_id,fecha,ambito,valor,confianza) VALUES(?,?,'gatos','compatible','alta')", id, ahora())
		q.Exec("INSERT INTO eventos_salud(animal_id,tipo,fecha,origen,descripcion,creado) VALUES(?,'visita',?,'cuidador','x',?)", id, hoy(), ahora())
	}
	tx.Commit()
	c := b.entra("cuida")
	for _, r := range []string{"/animales", "/animales?ambito=gatos&raza=com", "/animales/5000", "/buscar?q=941000000009999"} {
		t0 := time.Now()
		if n, _ := c.ve(r); n != 200 {
			t.Errorf("%s: %d", r, n)
		}
		if d := time.Since(t0); d > 2*time.Second {
			t.Errorf("%s tarda %v", r, d)
		} else {
			t.Logf("%s: %v", r, d)
		}
	}
}
