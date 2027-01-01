package app

// Pruebas funcionales: comprueban cada requisito desde fuera, con las mismas
// peticiones que hace el navegador. El número RF o RN remite a docs/REQUISITOS.md.
// Las reglas de alojamiento en detalle están en app_test.go.

import (
	"strings"
	"testing"
	"time"
)

// muestra comprueba que la página se abre y contiene todos los textos.
func (c *cliente) muestra(ruta string, textos ...string) string {
	c.b.t.Helper()
	n, h := c.ve(ruta)
	if n != 200 {
		c.b.t.Fatalf("GET %s: %d", ruta, n)
	}
	for _, s := range textos {
		if !strings.Contains(h, s) {
			c.b.t.Errorf("GET %s: falta «%s»", ruta, s)
		}
	}
	return h
}

// oculta comprueba que la página se abre y no contiene ninguno de los textos.
func (c *cliente) oculta(ruta string, textos ...string) {
	c.b.t.Helper()
	h := c.muestra(ruta)
	for _, s := range textos {
		if strings.Contains(h, s) {
			c.b.t.Errorf("GET %s: no debería aparecer «%s»", ruta, s)
		}
	}
}

func (b *banco) igual(quiero, sql string, args ...any) {
	b.t.Helper()
	if r := b.q.Str(sql, args...); r != quiero {
		b.t.Errorf("%s %v = «%s», se esperaba «%s»", sql, args, r, quiero)
	}
}

// ficha devuelve un formulario de animal válido con los cambios indicados.
func ficha(kv ...string) []string {
	v := map[string]string{"especie": "gato", "nombre": "Nina", "sexo": "hembra", "tamano": "pequeno", "vacunacion": "desconocida", "esterilizado": "desconocido", "ingreso": hoy()}
	for i := 0; i < len(kv); i += 2 {
		v[kv[i]] = kv[i+1]
	}
	var r []string
	for k, x := range v {
		r = append(r, k, x)
	}
	return r
}

func TestFuncionalUsuarios(t *testing.T) { // RF-001, RF-002, RNF-04
	t.Parallel()
	b := nuevo(t)
	a := b.entra("admin")
	alta := func(usuario, clave string) []string {
		return []string{"usuario", usuario, "nombre", "Persona de prueba", "clave", clave, "rol", "cuidador"}
	}
	a.mal(422, "al menos 10 caracteres", "/usuarios", alta("nuevo", "corta")...)
	a.bien("/usuarios", alta("nuevo", claveTest)...)
	a.mal(422, "Ya existe ese nombre de usuario", "/usuarios", alta("NUEVO", claveTest)...)
	c := b.entra("nuevo")
	c.mal(422, "actual no es correcta", "/mi-clave", "actual", "otra", "clave", "clave-cambiada-1")
	c.bien("/mi-clave", "actual", claveTest, "clave", "clave-cambiada-1")
	if n, _ := c.ve("/"); n != 303 {
		t.Errorf("cambiar la contraseña debe cerrar la sesión: %d", n)
	}
	c.mal(422, "incorrectos", "/entrar", "usuario", "nuevo", "clave", claveTest)
	c.bien("/entrar", "usuario", "nuevo", "clave", "clave-cambiada-1")
	// Un administrador puede poner otra contraseña a quien la ha olvidado.
	id := b.q.Str("SELECT id FROM usuarios WHERE usuario='nuevo'")
	a.bien("/usuarios/"+id, "nombre", "Persona de prueba", "rol", "cuidador", "activo", "1", "clave", "clave-repuesta-2")
	if n, _ := c.ve("/"); n != 303 {
		t.Errorf("reponer la contraseña debe cerrar las sesiones abiertas: %d", n)
	}
	c.bien("/entrar", "usuario", "nuevo", "clave", "clave-repuesta-2")
	c.bien("/salir")
	if n, _ := c.ve("/"); n != 303 {
		t.Errorf("salir debe cerrar la sesión: %d", n)
	}
	if n := b.q.Int("SELECT count(*) FROM usuarios WHERE clave LIKE '%clave-%'"); n != 0 {
		t.Error("hay contraseñas guardadas sin cifrar")
	}
}

func TestFuncionalMenuSegunPerfil(t *testing.T) { // RF-002
	t.Parallel()
	b := nuevo(t)
	b.entra("admin").muestra("/", `href="/economia"`, `href="/usuarios"`, `href="/auditoria"`)
	c := b.entra("cuida")
	c.oculta("/", `href="/economia"`, `href="/usuarios"`, `href="/ajustes"`, `href="/auditoria"`)
	c.oculta("/inventario", "Valor estimado")
}

func TestFuncionalFichaDelAnimal(t *testing.T) { // RF-003, RF-004, RF-005
	t.Parallel()
	b := nuevo(t)
	c := b.entra("cuida")
	for _, x := range []struct{ error, campo, valor string }{
		{"microchip", "chip", "123"}, {"futura", "ingreso", sumaDias(hoy(), 1)}, {"futura", "nacimiento", sumaDias(hoy(), 1)},
		{"no es válida", "ingreso", "2027-02-30"}, {"edad estimada", "edad", "900"}, {"valor válido", "especie", "loro"}, {"Falta rellenar", "ingreso", ""},
	} {
		c.mal(422, x.error, "/animales/nuevo", ficha(x.campo, x.valor)...)
	}
	b.igual("0", "SELECT count(*) FROM animales")
	url := c.bien("/animales/nuevo", ficha("chip", "941 000-000.123.456", "edad", "2", "edad_unidad", "anos", "procedencia", "Calle", "municipio", "Barcelona", "relato", "Apareció en un portal")...)
	c.muestra(url, "Nina", "941000000123456", "Apareció en un portal", "2 años")
	c.mal(422, "ese número de microchip", "/animales/nuevo", ficha("nombre", "Otra", "chip", "941000000123456")...)
	c.bien(url+"/editar", ficha("nombre", "Nina", "color", "Tricolor", "chip", "941000000123456")...)
	c.muestra(url, "Tricolor")
	c.bien("/animales/nuevo", ficha("nombre", "")...)
	b.igual("Sin nombre", "SELECT nombre FROM animales ORDER BY id DESC LIMIT 1")
	if n, _ := c.ve("/animales/9999"); n != 404 {
		t.Errorf("animal inexistente: %d", n)
	}
}

func TestFuncionalEstadosYSalidas(t *testing.T) { // RF-006, RN-13
	t.Parallel()
	b := nuevo(t)
	a, c := b.entra("admin"), b.entra("cuida")
	sala := b.espacio("G1", "convivencia", "gato", 9, 0)
	id := b.animal("Misi", "gato", "negativo", sala)
	r := p("/animales/%d", id)
	c.bien(r+"/estado", "estado", "evaluacion")
	c.mal(422, "estado válido", r+"/estado", "estado", "adoptado")
	salida := []string{"estado", "trasladado", "fecha", hoy(), "motivo", "Otra entidad"}
	c.mal(403, "administrador", r+"/salida", salida...)
	a.mal(422, "motivo", r+"/salida", "estado", "trasladado", "fecha", hoy())
	a.mal(422, "anterior al ingreso", r+"/salida", "estado", "trasladado", "fecha", "2020-01-01", "motivo", "x")
	a.bien(r+"/salida", salida...)
	a.mal(422, "ya tiene registrada", r+"/salida", salida...)
	b.igual("0", "SELECT count(*) FROM estancias WHERE animal_id=? AND hasta IS NULL", id)
	c.oculta("/animales", "Misi")
	c.muestra("/animales?estado=todos", "Misi")
	c.mal(422, "ya no está", r+"/trasladar", "destino", p("%d:0", sala), "motivo", "x")
	c.bien(r+"/reingreso", "motivo", "Devuelto por la otra entidad")
	b.igual("cuarentena", "SELECT estado FROM animales WHERE id=?", id)
}

func TestFuncionalHistorialYAvisos(t *testing.T) { // RF-007, RF-039, RN-14
	t.Parallel()
	b := nuevo(t)
	c := b.entra("cuida")
	id := b.animal("Misi", "gato", "negativo", 0)
	otro := b.animal("Otro", "gato", "negativo", 0)
	r := p("/animales/%d/salud", id)
	ev := func(kv ...string) []string {
		return append([]string{"fecha", hoy(), "origen", "veterinario", "clinica", "Clínica", "descripcion", "Dato"}, kv...)
	}
	for _, e := range listas["evento"] {
		kv := ev("tipo", e[0])
		if e[0] == "prueba" {
			c.mal(422, "resultado de la prueba", r, kv...)
			kv = append(kv, "resultado", "otro")
		}
		c.bien(r, kv...)
	}
	b.igual("si", "SELECT esterilizado FROM animales WHERE id=?", id)
	c.mal(422, "clínica veterinaria", r, "tipo", "visita", "fecha", hoy(), "origen", "veterinario", "descripcion", "x")
	c.mal(422, "no parece correcto", r, ev("tipo", "peso", "peso", "900")...)
	c.mal(422, "no parece correcto", r, ev("tipo", "visita", "temperatura", "3")...)
	c.mal(404, "registro que se corrige", p("/animales/%d/salud", otro), ev("tipo", "visita", "corrige", "1")...)

	c.bien(r, ev("tipo", "vacuna", "producto", "Trivalente", "proxima", sumaDias(hoy(), 2))...)
	c.bien(r, ev("tipo", "vacuna", "producto", "Lejana", "proxima", sumaDias(hoy(), 60))...)
	c.muestra("/", "Trivalente")
	c.oculta("/", "Lejana")
	aviso := b.q.Int("SELECT id FROM eventos_salud WHERE producto='Trivalente'")
	if d := c.bien(p("/salud/%d/hecho", aviso), "volver", "panel"); d != "/" {
		t.Errorf("debe volver al panel: %s", d)
	}
	c.oculta("/", "Trivalente")
	c.mal(422, "ya estaba", p("/salud/%d/hecho", aviso))
}

func TestFuncionalAislamiento(t *testing.T) { // RF-008, RF-009, RN-04, RN-06
	t.Parallel()
	b := nuevo(t)
	c, j := b.entra("cuida"), b.entra("jefe")
	id := b.animal("Misi", "gato", "negativo", 0)
	r := p("/animales/%d", id)
	abre := []string{"agente", b.agente("RESPFEL"), "certeza", "sospecha", "inicio", sumaDias(hoy(), -2), "medidas", "Guantes y bata"}
	c.mal(422, "medidas", r+"/aislar", "certeza", "sospecha", "inicio", hoy())
	c.bien(r+"/aislar", abre...)
	c.mal(422, "Ya hay un aislamiento", r+"/aislar", abre...)
	c.muestra(r, "Guantes y bata", "En aislamiento")
	c.bien(r+"/aislar", "certeza", "expuesto", "inicio", hoy(), "medidas", "Vigilar")
	alta := func(consulta string) []string {
		return []string{"clinica", "Clínica", "consulta", consulta, "notas", "Recuperado"}
	}
	primera, segunda := p("/restricciones/%d/alta", b.q.Int("SELECT min(id) FROM restricciones")), p("/restricciones/%d/alta", b.q.Int("SELECT max(id) FROM restricciones"))
	j.mal(422, "anterior al inicio", primera, alta(sumaDias(hoy(), -5))...)
	j.bien(primera, alta(hoy())...)
	b.igual("aislamiento", "SELECT estado FROM animales WHERE id=?", id) // queda el otro motivo abierto
	j.bien(segunda, alta(hoy())...)
	b.igual("evaluacion", "SELECT estado FROM animales WHERE id=?", id)
	j.mal(404, "restricción abierta", segunda, alta(hoy())...)
}

func TestFuncionalConductaYBuscador(t *testing.T) { // RF-010, RF-011, RF-016, RN-07
	t.Parallel()
	b := nuevo(t)
	c := b.entra("cuida")
	uno, dos := b.animal("Apto", "gato", "negativo", 0), b.animal("Dudoso", "gato", "negativo", 0)
	tres := b.animal("Ladrador", "perro", "desconocido", 0)
	b.q.Exec("UPDATE animales SET raza='Siamés',sexo='macho',tamano='grande',nacimiento=? WHERE id=?", sumaDias(hoy(), -100), uno)
	b.q.Exec("UPDATE animales SET nacimiento=NULL,color='100% negro' WHERE id=?", dos)
	conducta := func(id int64, valor string) {
		c.bien(p("/animales/%d/conducta", id), "ambito", "menores", "valor", valor, "confianza", "alta", "notas", "Visita de una familia")
	}
	conducta(uno, "incompatible")
	conducta(uno, "compatible") // manda la última evaluación
	for filtro, ve := range map[string][3]bool{
		"":                 {true, true, true},
		"especie=gato":     {true, true, false},
		"raza=siam":        {true, false, false},
		"sexo=macho":       {true, false, false},
		"tamano=grande":    {true, false, false},
		"edad=cachorro":    {true, false, false},
		"edad=joven":       {false, false, true},
		"edad=desconocida": {false, true, false},
		"q=100%25":         {false, true, false}, // el % se busca como texto
		"ambito=menores":   {true, false, false}, // sin evaluar no equivale a compatible
		"estado=reservado": {false, false, false},
	} {
		_, h := c.ve("/animales?" + filtro)
		for i, n := range []string{"Apto", "Dudoso", "Ladrador"} {
			if strings.Contains(h, ">"+n+"<") != ve[i] {
				t.Errorf("filtro «%s»: %s visible=%v", filtro, n, !ve[i])
			}
		}
	}
	rel := p("/animales/%d/relacion", uno)
	c.mal(422, "misma especie", rel, "otro", p("%d", tres), "valor", "incompatible", "motivo", "x")
	c.mal(422, "distinto", rel, "otro", p("%d", uno), "valor", "incompatible", "motivo", "x")
	c.mal(422, "motivo", rel, "otro", p("%d", dos), "valor", "incompatible")
	c.bien(rel, "otro", p("%d", dos), "valor", "incompatible", "motivo", "Se pelean")
	c.muestra(p("/animales/%d", dos), "Se pelean") // se ve desde las dos fichas
}

func TestFuncionalEspacios(t *testing.T) { // RF-012
	t.Parallel()
	b := nuevo(t)
	a, c, j := b.entra("admin"), b.entra("cuida"), b.entra("jefe")
	esp := func(kv ...string) []string {
		v := map[string]string{"codigo": "G9", "nombre": "Sala nueva", "tipo": "cuarentena", "especie": "gato", "capacidad": "3", "ancho": "3", "alto": "2"}
		for i := 0; i < len(kv); i += 2 {
			v[kv[i]] = kv[i+1]
		}
		var r []string
		for k, x := range v {
			r = append(r, k, x)
		}
		return r
	}
	a.mal(422, "ambas especies", "/espacios/nuevo", esp("especie", "ambas")...)
	a.mal(422, "capacidad", "/espacios/nuevo", esp("capacidad", "0")...)
	a.bien("/espacios/nuevo", esp("jaulas", "3")...)
	a.mal(422, "ese código", "/espacios/nuevo", esp("codigo", "g9")...)
	id := b.q.Int("SELECT id FROM espacios WHERE codigo='G9'")
	r := p("/espacios/%d", id)
	b.igual("3", "SELECT count(*) FROM jaulas WHERE espacio_id=?", id)
	gato := b.animal("Misi", "gato", "negativo", 0)
	jaula := b.q.Int("SELECT min(id) FROM jaulas")
	c.bien(p("/animales/%d/trasladar", gato), "destino", p("%d:%d", id, jaula), "motivo", "Revisión")
	c.muestra("/espacios", "Sala nueva", "1/3", "Misi")
	a.mal(422, "Con animales alojados", r+"/editar", esp("especie", "perro")...)
	a.mal(422, "ocupada", p("/jaulas/%d/retirar", jaula))
	a.mal(422, "Traslada antes", r+"/retirar")
	c.bien(r+"/estado", "estado", "limpieza", "notas", "Desinfección")
	c.muestra("/", "Espacios no disponibles", "Sala nueva")
	c.mal(422, "ya está en ese estado", r+"/estado", "estado", "limpieza")
	c.mal(403, "autorización", r+"/estado", "estado", "cerrado")
	j.bien(r+"/estado", "estado", "cerrado")
	// Plano
	c.mal(403, "administrador", "/espacios/plano", "posiciones", p("%d,1,1,3,2", id))
	for _, malo := range []string{"x", p("%d,11,0,4,2", id), p("%d,-1,0,4,2", id), p("%d,0,0,1,2", id)} {
		a.mal(422, "no es válido", "/espacios/plano", "posiciones", malo)
	}
	a.bien("/espacios/plano", "posiciones", p("%d,4,2,5,3", id))
	b.igual("4,2,5,3", "SELECT x||','||y||','||ancho||','||alto FROM espacios WHERE id=?", id)
	// Retirar conserva el historial y libera el código.
	libre := b.espacio("LIBRE", "habitacion", "gato", 1, 0)
	a.bien(p("/espacios/%d/retirar", libre))
	a.bien("/espacios/nuevo", esp("codigo", "LIBRE", "tipo", "habitacion")...)
}

func TestFuncionalTrasladosYOcupacion(t *testing.T) { // RF-013, RF-014, RF-015, RN-01
	t.Parallel()
	b := nuevo(t)
	c := b.entra("cuida")
	uno, dos := b.espacio("H1", "habitacion", "gato", 1, 0), b.espacio("H2", "habitacion", "gato", 1, 0)
	gato := b.animal("Misi", "gato", "negativo", 0)
	r := p("/animales/%d/trasladar", gato)
	c.muestra("/", "no tiene ubicación")
	c.mal(422, "espacio de destino", r, "motivo", "x")
	c.mal(422, "motivo del traslado", r, "destino", p("%d:0", uno))
	c.bien(r, "destino", p("%d:0", uno), "motivo", "Primera habitación", "observaciones", "Tranquila")
	c.oculta("/", "no tiene ubicación")
	c.mal(422, "Ya está en ese sitio", r, "destino", p("%d:0", uno), "motivo", "x")
	c.muestra(p("/evaluar?animal=%d&destino=%d:0", gato, dos), "Cumple las reglas")
	c.bien(r, "destino", p("%d:0", dos), "motivo", "Más luz")
	c.muestra(p("/animales/%d", gato), "Primera habitación", "Más luz", "Tranquila")
	c.muestra(p("/espacios/%d", uno), "Primera habitación") // el historial del espacio también lo recuerda
	b.igual("1", "SELECT count(*) FROM estancias WHERE animal_id=? AND hasta IS NULL", gato)
	b.q.Exec("UPDATE animales SET espacio_id=? WHERE id=?", dos, b.animal("Intruso", "gato", "negativo", 0))
	c.muestra("/", "Sobreocupación en H2")
}

func TestFuncionalFichaPublica(t *testing.T) { // RF-017
	t.Parallel()
	b := nuevo(t)
	c := b.entra("cuida")
	id := b.animal("Misi", "gato", "negativo", 0)
	b.q.Exec("UPDATE animales SET relato='RELATO-INTERNO',entregado_por='PERSONA-QUE-ENTREGA',salud_inicial='SALUD-INTERNA',procedencia='ORIGEN-INTERNO',descripcion='Muy cariñosa' WHERE id=?", id)
	r := p("/animales/%d/ficha", id)
	c.muestra(r, "Misi", "Muy cariñosa")
	c.oculta(r, "RELATO-INTERNO", "PERSONA-QUE-ENTREGA", "SALUD-INTERNA", "ORIGEN-INTERNO", "CHIP0")
	b.q.Exec("UPDATE animales SET estado='cuarentena' WHERE id=?", id)
	if n, _ := c.ve(r); n != 422 {
		t.Errorf("ficha de un animal en cuarentena: %d", n)
	}
}

func TestFuncionalCitasYReserva(t *testing.T) { // RF-018 a RF-021, RN-08
	t.Parallel()
	b := nuevo(t)
	a, c := b.entra("admin"), b.entra("cuida")
	id := b.animal("Misi", "gato", "negativo", 0)
	abre := func() string { return c.bien("/adopciones", "animal", p("%d", id), "notas", "Familia tranquila") }
	u := abre()
	c.bien(u+"/citas", "visita1_prevista", sumaDias(hoy(), 1), "notas", "Por la tarde")
	c.muestra("/", "Primera visita a Misi")
	c.bien(u+"/visita", "fecha", hoy(), "resultado", "no_presentado")
	c.muestra(u, "Falta registrar la primera visita")
	c.bien(u+"/visita", "fecha", hoy(), "resultado", "favorable")
	b.igual(sumaDias(hoy(), 7), "SELECT visita2_prevista FROM adopciones WHERE id=1")
	c.mal(422, "posterior a la primera", u+"/citas", "visita2_prevista", hoy())
	a.mal(422, "motivo de la decisión", u+"/valorar", "valoracion", "aprobada")
	a.bien(u+"/valorar", "valoracion", "aprobada", "motivo", "Bien")
	b.igual("reservado", "SELECT estado FROM animales WHERE id=?", id)
	a.bien(u+"/valorar", "valoracion", "falta_info", "motivo", "Falta ver el balcón")
	b.igual("disponible", "SELECT estado FROM animales WHERE id=?", id)
	a.bien(u+"/valorar", "valoracion", "aprobada", "motivo", "Balcón protegido")
	a.bien(u+"/cerrar", "motivo", "Se lo han pensado mejor")
	b.igual("disponible", "SELECT estado FROM animales WHERE id=?", id)
	a.mal(422, "ya está cerrado", u+"/cerrar", "motivo", "x")
	c.mal(422, "no admite este cambio", u+"/citas")
	u = abre()
	a.bien(u+"/valorar", "valoracion", "denegada", "motivo", "No encaja")
	b.igual("denegada", "SELECT estado FROM adopciones WHERE id=2")
}

func TestFuncionalContrato(t *testing.T) { // RF-023, RN-09
	t.Parallel()
	b := nuevo(t)
	a, c := b.entra("admin"), b.entra("cuida")
	var u []string
	for i := range 3 {
		u = append(u, c.bien("/adopciones", "animal", p("%d", b.animal(p("Gato%d", i), "gato", "negativo", 0))))
		a.bien(u[i]+"/valorar", "valoracion", "aprobada", "motivo", "Bien")
	}
	if n, _ := a.ve(u[0] + "/contrato"); n != 422 {
		t.Errorf("contrato sin número: %d", n)
	}
	a.bien(u[0] + "/contrato")
	a.bien(u[1] + "/contrato")
	anyo := time.Now().Format("2006")
	b.igual("C-"+anyo+"-0001,C-"+anyo+"-0002", "SELECT group_concat(contrato) FROM adopciones WHERE contrato IS NOT NULL")
	a.mal(422, "número de contrato ya existe", u[2]+"/contrato", "contrato", "c-"+anyo+"-0001")
	a.mal(422, "DNI", u[2]+"/contrato", "contrato", "12345678Z")
	a.mal(422, "solo puede llevar", u[2]+"/contrato", "contrato", "a b")
	a.bien(u[2]+"/contrato", "contrato", "papel/77")
	a.muestra(u[2]+"/contrato", "PAPEL/77", "Gato2", "Nombre y apellidos", "DNI / NIE")
	if n, _ := c.ve(u[2] + "/contrato"); n != 403 {
		t.Errorf("un cuidador no debe ver el contrato: %d", n)
	}
	c.muestra("/buscar?q=papel", "Gato2") // RF-038
}

// formaliza deja una adopción firmada hoy.
func (b *banco) formaliza(nombre string) (url string, animal int64) {
	a := b.entra("admin")
	animal = b.animal(nombre, "gato", "negativo", 0)
	url = a.bien("/adopciones", "animal", p("%d", animal))
	a.bien(url+"/valorar", "valoracion", "aprobada", "motivo", "Bien")
	a.bien(url + "/contrato")
	b.q.Exec("UPDATE adopciones SET creada=?,visita1=?,visita1_resultado='favorable' WHERE animal_id=?", sumaDias(hoy(), -20), sumaDias(hoy(), -10), animal)
	a.bien(url+"/formalizar", "fecha", hoy(), "firmado", "1", "transporte", "1", "documentacion", "1")
	return
}

func TestFuncionalTitularidadYSeguimiento(t *testing.T) { // RF-024 a RF-029, RN-11, RN-12
	t.Parallel()
	b := nuevo(t)
	u, _ := b.formaliza("Misi")
	c := b.entra("cuida")
	c.oculta("/", "Cambio de titularidad")
	b.q.Exec("UPDATE adopciones SET chip_limite=?", sumaDias(hoy(), 15))
	c.muestra("/", "Cambio de titularidad de Misi")
	b.q.Exec("UPDATE adopciones SET chip_limite=?", sumaDias(hoy(), -1))
	c.muestra("/", "Cambio de titularidad vencido: Misi")
	c.mal(422, "anterior a la adopción", u+"/tramite", "tramite", "aiac", "fecha", sumaDias(hoy(), -3))
	c.bien(u+"/tramite", "tramite", "aiac", "fecha", hoy())
	c.muestra("/", "Censo municipal / ANICOM") // falta uno de los dos
	c.bien(u+"/tramite", "tramite", "censo", "fecha", hoy())
	c.oculta("/", "Cambio de titularidad")
	c.mal(422, "ya estaba marcado", u+"/tramite", "tramite", "censo", "fecha", hoy())
	c.bien(u+"/tramite", "tramite", "contrato_archivado")
	b.igual("0", "SELECT count(*) FROM apuntes") // sin donación no hay apunte económico
	b.q.Exec("UPDATE seguimientos SET prevista=? WHERE numero=1", sumaDias(hoy(), 5))
	c.muestra("/", "Seguimiento 1 de Misi")
	c.bien("/seguimientos/1", "fecha", hoy(), "notas", "Come bien y duerme en el sofá")
	c.muestra(u, "Come bien y duerme en el sofá")
	c.mal(422, "no está pendiente", "/seguimientos/1", "fecha", hoy())
}

func TestFuncionalDevolucion(t *testing.T) { // RF-029
	t.Parallel()
	b := nuevo(t)
	u, id := b.formaliza("Misi")
	a := b.entra("admin")
	a.mal(422, "no admite reingreso", p("/animales/%d/reingreso", id), "motivo", "x")
	a.bien(u+"/cerrar", "motivo", "Alergia en casa")
	b.igual("cuarentena", "SELECT estado FROM animales WHERE id=?", id)
	a.muestra("/", "Misi no tiene ubicación")
}

func TestFuncionalInventarioYPedidos(t *testing.T) { // RF-031, RF-032, RF-033
	t.Parallel()
	b := nuevo(t)
	a, c := b.entra("admin"), b.entra("cuida")
	prod := func(n, min string) []string {
		return []string{"nombre", n, "categoria", "limpieza", "especie", "ambas", "unidad", "l", "minimo", min, "ubicacion", "Estante 2"}
	}
	u := a.bien("/productos", prod("Lejía", "5")...)
	a.mal(422, "producto con ese nombre", "/productos", prod("lejía", "1")...)
	id := strings.TrimPrefix(u, "/productos/")
	c.muestra("/inventario", "Lejía", "Reponer", "Estante 2")
	c.muestra("/", "Falta reponer")
	ent := func(n string) []string {
		return []string{"origen", "donacion", "fecha", hoy(), "cantidad", n, "caducidad", sumaDias(hoy(), 10)}
	}
	for _, n := range []string{"", "0", "-3", "1e5", "1,2345", "abc"} {
		if k, _ := a.envia(u+"/entrada", nil, ent(n)...); k != 422 {
			t.Errorf("cantidad «%s» aceptada", n)
		}
	}
	a.bien(u+"/entrada", ent("8")...)
	c.muestra("/", "Caduca: Lejía")
	a.mal(422, "motivo", "/consumos", "producto", id, "cantidad", "1", "tipo", "perdida")
	a.bien("/consumos", "producto", id, "cantidad", "4", "tipo", "perdida", "notas", "Bidón roto")
	a.bien(u, prod("Lejía concentrada", "5")...)
	a.bien("/pedidos", "producto", id, "cantidad", "6", "prioridad", "urgente", "notas", "Antes del viernes")
	c.muestra("/pedidos", "Lejía concentrada", "Urgente", "Antes del viernes")
	c.mal(403, "administrador", "/pedidos/1", "accion", "solicitar")
	a.bien("/pedidos/1", "accion", "solicitar")
	a.mal(422, "ya estaba solicitado", "/pedidos/1", "accion", "solicitar")
	a.bien("/pedidos/1", "accion", "cancelar")
	a.mal(404, "pedido abierto", "/pedidos/1", "accion", "recibir")
}

func TestFuncionalEconomiaEInformes(t *testing.T) { // RF-030, RF-034, RF-037, RN-10
	t.Parallel()
	b := nuevo(t)
	a := b.entra("admin")
	id := b.animal("Misi", "gato", "negativo", 0)
	mov := func(kv ...string) []string {
		return append([]string{"fecha", hoy(), "categoria", "veterinaria", "medio", "tarjeta"}, kv...)
	}
	a.bien("/economia", mov("tipo", "gasto", "importe", "45,30", "concepto", "Consulta", "animal", p("%d", id))...)
	a.mal(422, "mayor que cero", "/economia", mov("tipo", "gasto", "importe", "0", "concepto", "x")...)
	a.mal(422, "futura", "/economia", "tipo", "gasto", "importe", "1", "concepto", "x", "categoria", "otros", "medio", "tarjeta", "fecha", sumaDias(hoy(), 1))
	a.muestra("/economia", "Consulta", "45,30")
	a.muestra("/informes", "Gasto por animal", "Misi", "45,30")
	a.oculta("/economia?desde=2020-01-01&hasta=2020-12-31", "Consulta")
	for _, q := range []string{"desde=2027-02-01&hasta=2027-01-01", "desde=ayer"} {
		if n, _ := a.ve("/economia?" + q); n != 422 {
			t.Errorf("periodo %s: %d", q, n)
		}
	}
	a.mal(422, "motivo", "/apuntes/1/anular")
	a.bien("/apuntes/1/anular", "motivo", "Duplicado")
	a.oculta("/informes", "45,30")
	a.muestra("/economia", "Duplicado") // se anula, no se borra
}

func TestFuncionalDocumentos(t *testing.T) { // RF-035, RNF-17
	t.Parallel()
	b := nuevo(t)
	c := b.entra("cuida")
	id := b.animal("Misi", "gato", "negativo", 0)
	r := p("/animales/%d/adjunto", id)
	png := []byte("\x89PNG\r\n\x1a\n0000")
	if n, j := c.envia(r, png, "clase", "foto"); n != 200 {
		t.Fatal(j)
	}
	b.igual("1", "SELECT foto_id FROM animales WHERE id=?", id)
	res, err := c.h.Get(b.srv.URL + "/adjuntos/1")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	// El tipo sale del contenido: el archivo se llamaba informe.pdf.
	if k := res.Header.Get("Content-Type"); k != "image/png" || res.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("tipo servido: %s", k)
	}
	c.mal(422, "al menos un archivo", r, "clase", "informe")
	c.mal(422, "valor válido", r, "clase", "inventada")
}

func TestFuncionalAuditoriaYProtocolos(t *testing.T) { // RF-036, RF-040, RNF-07
	t.Parallel()
	b := nuevo(t)
	a, c := b.entra("admin"), b.entra("cuida")
	id := b.animal("Misi", "gato", "negativo", 0)
	c.bien(p("/animales/%d/editar", id), ficha("nombre", "Misifú", "especie", "gato")...)
	a.muestra("/auditoria?q=Misif", "Cuidador", "«Misi» → «Misifú»")
	g := b.agente("FELV")
	a.mal(422, "aprueba", "/protocolos/"+g, "transmision", "x", "regla", "Nueva regla", "alcance", "misma_especie", "vigente_desde", hoy())
	a.bien("/protocolos/"+g, "transmision", "Saliva", "regla", "Nueva regla", "alcance", "misma_especie", "vigente_desde", hoy(), "aprobado_por", "Clínica de prueba")
	c.muestra("/protocolos", "Nueva regla", "Clínica de prueba")
	b.igual("2", "SELECT version FROM agentes WHERE id=?", g)
}

func TestFuncionalAjustes(t *testing.T) { // RNF-08
	t.Parallel()
	b := nuevo(t)
	a := b.entra("admin")
	aj := func(kv ...string) []string {
		v := map[string]string{"nombre": "Refugio de prueba", "minutos_inactividad": "30", "dias_observacion": "14", "dias_contactos": "21", "dias_reflexion": "7", "dias_censo": "30", "copia_hora": "21:30", "copia_conservar": "10"}
		for i := 0; i < len(kv); i += 2 {
			v[kv[i]] = kv[i+1]
		}
		var r []string
		for k, x := range v {
			r = append(r, k, x)
		}
		return r
	}
	a.mal(422, "ruta completa", "/ajustes", aj("copia_destino", "copias")...)
	a.mal(422, "no puede abrir", "/ajustes", aj("copia_destino", b.a.dir+"-inexistente")...)
	a.mal(422, "dentro de la carpeta de datos", "/ajustes", aj("copia_destino", b.a.dir)...)
	a.mal(422, "hora de la copia", "/ajustes", aj("copia_hora", "25:00")...)
	if n, _ := a.envia("/ajustes", nil, aj("copia_conservar", "0")...); n != 422 {
		t.Errorf("conservar 0 copias: %d", n)
	}
	a.bien("/ajustes", aj("copia_destino", t.TempDir())...)
	a.muestra("/", "Refugio de prueba")
	// El plazo nuevo se aplica al siguiente ingreso.
	b.entra("cuida").bien("/animales/nuevo", ficha()...)
	b.igual(sumaDias(hoy(), 14), "SELECT fin_prevista FROM restricciones")
}

// Ninguna pantalla debe interpretar como código lo que alguien escribe.
func TestFuncionalTextosPeligrosos(t *testing.T) {
	t.Parallel()
	b := nuevo(t)
	c := b.entra("cuida")
	malo := `<script>alert(1)</script>'"; DROP TABLE animales;--`
	u := c.bien("/animales/nuevo", ficha("nombre", malo, "relato", malo, "color", malo)...)
	for _, r := range []string{u, u + "/editar", "/animales", "/", "/buscar?q=%3Cscript%3Ealert(1)", "/inventario"} {
		c.oculta(r, "<script>alert(1)")
	}
	b.igual("1", "SELECT count(*) FROM animales")
	res, err := c.h.Get(b.srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if s := res.Header.Get("Content-Security-Policy"); !strings.Contains(s, "default-src 'self'") {
		t.Errorf("política de contenido: %s", s)
	}
}

// Un cuidador no puede usar ninguna ruta de administración, tampoco escribiéndola a mano.
func TestFuncionalRutasDeAdministracion(t *testing.T) { // RF-002
	t.Parallel()
	b := nuevo(t)
	c := b.entra("cuida")
	for _, r := range strings.Fields(`/usuarios /usuarios/1 /protocolos/1 /ajustes /copias /adopciones/1/valorar /adopciones/1/contrato /adopciones/1/formalizar
		/adopciones/1/cerrar /animales/1/salida /economia /apuntes/1/anular /espacios/nuevo /espacios/1/editar /espacios/1/jaula /jaulas/1/retirar
		/espacios/1/retirar /espacios/plano /productos /productos/1 /productos/1/entrada /pedidos /pedidos/reponer /pedidos/1`) {
		if n, _ := c.envia(r, nil); n != 403 {
			t.Errorf("POST %s: %d", r, n)
		}
	}
	for _, r := range strings.Fields("/usuarios /auditoria /ajustes /economia /economia/informe.xlsx /economia/informe.pdf /informes /espacios/nuevo /espacios/1/editar /adopciones/1/contrato") {
		if n, _ := c.ve(r); n != 403 {
			t.Errorf("GET %s: %d", r, n)
		}
	}
}
