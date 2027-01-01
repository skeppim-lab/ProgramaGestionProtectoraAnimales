package app

import (
	"fmt"
	"strconv"
	"strings"
)

func (a *App) rutasEspacios() {
	a.ruta("GET /espacios", todos, plano)
	a.ruta("GET /espacios/nuevo", admin, func(c *Ctx) {
		c.pinta("espacio_form", "Nuevo espacio", M{"E": M{"id": "", "codigo": "", "nombre": "", "tipo": "habitacion", "especie": "gato", "capacidad": 1, "agente_id": "", "equipamiento": "", "notas": "", "ancho": 3, "alto": 2, "jaulas": 0}, "Agentes": c.agentes()})
	})
	a.ruta("POST /espacios/nuevo", admin, func(c *Ctx) {
		v := c.leeEspacio()
		v["y"] = c.Int("SELECT coalesce(max(y+alto),0) FROM espacios WHERE activo=1")
		id := c.inserta("espacios", v)
		n := c.num("jaulas")
		c.exige(n >= 0 && n <= 60, "El número de jaulas debe estar entre 0 y 60.")
		for i := int64(1); i <= n; i++ {
			c.inserta("jaulas", M{"espacio_id": id, "codigo": fmt.Sprintf("J%02d", i)})
		}
		c.audita("crear", "espacios", id, "%s, %d jaulas", v["codigo"], n)
		c.ir("/espacios", "Espacio creado. Colócalo en el plano con «Editar plano».")
	})
	a.ruta("GET /espacios/{id}", todos, fichaEspacio)
	a.ruta("GET /espacios/{id}/editar", admin, func(c *Ctx) {
		e := c.espacio()
		e["jaulas"] = 0
		c.pinta("espacio_form", "Editar "+e["codigo"].(string), M{"E": e, "Agentes": c.agentes()})
	})
	a.ruta("POST /espacios/{id}/editar", admin, func(c *Ctx) {
		e, v := c.espacio(), c.leeEspacio()
		n := c.Int("SELECT count(*) FROM animales WHERE espacio_id=?", c.id())
		c.exige(v["capacidad"].(int64) >= n, "Ahora hay %d animales: la capacidad no puede ser menor.", n)
		c.exige(n == 0 || (v["especie"] == e["especie"] && v["tipo"] == e["tipo"] && texto(nulo(v["agente_id"])) == texto(nulo(e["agente_id"]))), "Con animales alojados no se puede cambiar el tipo, la especie ni la reserva sanitaria. Trasládalos antes.")
		c.actualiza("espacios", c.id(), e, v)
		c.ir(fmt.Sprintf("/espacios/%d", c.id()), "Espacio guardado")
	})
	a.ruta("POST /espacios/{id}/estado", todos, func(c *Ctx) {
		e, v := c.espacio(), c.op("estado", "estadoesp")
		if v == "reservado" || v == "cerrado" || e["estado"] == "reservado" || e["estado"] == "cerrado" {
			c.soloAutoriza()
		}
		c.exige(e["estado"] != v, "El espacio ya está en ese estado.")
		c.Exec("UPDATE espacios SET estado=? WHERE id=?", v, c.id())
		c.audita("cambiar estado", "espacios", c.id(), "%s → %s. %s", etiqueta("estadoesp", e["estado"]), etiqueta("estadoesp", v), c.f("notas"))
		c.ir(fmt.Sprintf("/espacios/%d", c.id()), "Estado del espacio: "+etiqueta("estadoesp", v))
	})
	a.ruta("POST /espacios/{id}/jaula", admin, func(c *Ctx) {
		c.espacio()
		n := c.num("capacidad")
		c.exige(n > 0 && n < 50, "La capacidad de la jaula debe ser al menos 1.")
		j := c.inserta("jaulas", M{"espacio_id": c.id(), "codigo": c.req("codigo", "código"), "capacidad": n})
		c.audita("añadir jaula", "espacios", c.id(), "%s (%d)", c.f("codigo"), j)
		c.ir(fmt.Sprintf("/espacios/%d", c.id()), "Jaula añadida")
	})
	a.ruta("POST /jaulas/{id}/retirar", admin, func(c *Ctx) {
		j := c.hay(c.Fila("SELECT * FROM jaulas WHERE id=? AND activo=1", c.id()), "esa jaula")
		c.exige(c.Int("SELECT count(*) FROM animales WHERE jaula_id=?", c.id()) == 0, "La jaula está ocupada.")
		c.Exec("UPDATE jaulas SET activo=0,codigo=codigo||' (retirada '||id||')' WHERE id=?", c.id())
		c.audita("retirar jaula", "espacios", entero(j["espacio_id"]), "%s", j["codigo"])
		c.ir(fmt.Sprintf("/espacios/%v", j["espacio_id"]), "Jaula retirada")
	})
	a.ruta("POST /espacios/{id}/retirar", admin, func(c *Ctx) {
		c.espacio()
		c.exige(c.Int("SELECT count(*) FROM animales WHERE espacio_id=?", c.id()) == 0, "Traslada antes a los animales alojados.")
		c.exige(c.Int("SELECT count(*) FROM introducciones WHERE espacio_id=? AND estado='en_curso'", c.id()) == 0, "Hay una introducción en curso hacia este espacio.")
		c.Exec("UPDATE espacios SET activo=0,codigo=codigo||' (retirado '||id||')' WHERE id=?", c.id())
		c.audita("retirar", "espacios", c.id(), "")
		c.ir("/espacios", "Espacio retirado. Su historial se conserva.")
	})
	a.ruta("POST /espacios/plano", admin, func(c *Ctx) {
		for _, p := range strings.Split(c.req("posiciones", "posiciones"), ";") {
			var v [5]int64
			partes := strings.Split(p, ",")
			c.exige(len(partes) == 5, "El plano recibido no es válido.")
			for i, s := range partes {
				n, err := strconv.ParseInt(s, 10, 64)
				c.exige(err == nil && n >= 0 && n < 1_000_000, "El plano recibido no es válido.")
				v[i] = n
			}
			c.exige(v[3] >= 2 && v[3] <= 12 && v[4] >= 1 && v[4] <= 12 && v[1]+v[3] <= 12 && v[2] < 200, "El plano recibido no es válido.")
			c.Exec("UPDATE espacios SET x=?,y=?,ancho=?,alto=? WHERE id=?", v[1], v[2], v[3], v[4], v[0])
		}
		c.audita("modificar plano", "espacios", 0, "")
		c.ir("/espacios", "Plano guardado")
	})
	a.ruta("GET /evaluar", todos, func(c *Ctx) { // comprobación previa mientras se elige destino
		an, _ := strconv.ParseInt(c.r.URL.Query().Get("animal"), 10, 64)
		e, j := partesDestino(c.r.URL.Query().Get("destino"))
		c.pintaEn("evaluacion", "fragmentos", "", M{"Ev": evaluarTraslado(c.Q, an, e, j, false)})
	})
	a.ruta("POST /animales/{id}/trasladar", todos, mover)
	a.ruta("GET /introducciones", todos, func(c *Ctx) {
		c.pinta("introducciones", "Introducciones", M{"Filas": c.Filas(`SELECT i.*,a.nombre,e.codigo,e.nombre espacio FROM introducciones i JOIN animales a ON a.id=i.animal_id JOIN espacios e ON e.id=i.espacio_id
			ORDER BY i.estado<>'en_curso',i.id DESC LIMIT 200`)})
	})
	a.ruta("POST /animales/{id}/introducir", todos, iniciarIntroduccion)
	a.ruta("GET /introducciones/{id}", todos, func(c *Ctx) {
		i := c.introduccion()
		var ev Evaluacion
		if i["estado"] == "en_curso" {
			ev = evaluarTraslado(c.Q, entero(i["animal_id"]), entero(i["espacio_id"]), 0, true)
		}
		c.pinta("introduccion", "Introducción de "+i["nombre"].(string), M{"I": i, "Ev": ev,
			"Pasos": c.Filas("SELECT p.*,coalesce(u.nombre,'') autor FROM introduccion_pasos p LEFT JOIN usuarios u ON u.id=p.usuario_id WHERE introduccion_id=? ORDER BY p.id DESC", c.id())})
	})
	a.ruta("POST /introducciones/{id}", todos, pasoIntroduccion)
}

func (c *Ctx) agentes() []M { return c.Filas("SELECT * FROM agentes ORDER BY nombre") }
func (c *Ctx) espacio() M {
	return c.hay(c.Fila(`SELECT e.*,coalesce(g.nombre,'') agente FROM espacios e LEFT JOIN agentes g ON g.id=e.agente_id WHERE e.id=? AND e.activo=1`, c.id()), "ese espacio")
}

func (c *Ctx) leeEspacio() M {
	cap, ancho, alto := c.num("capacidad"), c.num("ancho"), c.num("alto")
	c.exige(cap > 0 && cap <= 200, "La capacidad debe ser al menos 1.")
	c.exige(ancho >= 2 && ancho <= 12 && alto >= 1 && alto <= 12, "El tamaño en el plano debe estar entre 2 y 12 de ancho y entre 1 y 12 de alto.")
	tipo, esp := c.op("tipo", "tipoesp"), c.op("especie", "especieesp")
	c.exige(esp != "ambas" || tipo == "patio" || tipo == "acogida", "Solo los patios y las casas de acogida pueden admitir ambas especies, y nunca a la vez.")
	if ag := c.num("agente"); ag != 0 {
		c.hay(c.Fila("SELECT id FROM agentes WHERE id=? AND (especie=? OR especie='ambas')", ag, esp), "esa enfermedad para la especie del espacio")
	}
	return M{"codigo": c.req("codigo", "código"), "nombre": c.req("nombre", "nombre"), "tipo": tipo, "especie": esp, "capacidad": cap, "agente_id": nulo(c.num("agente")),
		"equipamiento": c.f("equipamiento"), "notas": c.f("notas"), "ancho": ancho, "alto": alto}
}

// partesDestino interpreta "espacio:jaula".
func partesDestino(s string) (e, j int64) {
	a, b, _ := strings.Cut(s, ":")
	e, _ = strconv.ParseInt(a, 10, 64)
	j, _ = strconv.ParseInt(b, 10, 64)
	return
}
func (c *Ctx) destinoElegido() (int64, int64) { return partesDestino(c.f("destino")) }

func destinos(q Q) []M { return destinosPara(q, "") }

// destinosPara lista espacios (y sus jaulas) con su ocupación. Sin especie, todos.
func destinosPara(q Q, especie string) []M {
	r := q.Filas(`SELECT e.*,(SELECT count(*) FROM animales a WHERE a.espacio_id=e.id) ocupadas FROM espacios e WHERE activo=1 AND (?='' OR especie IN(?,'ambas')) ORDER BY especie,codigo`, especie, especie)
	for _, e := range r {
		e["jaulas"] = q.Filas(`SELECT j.*,(SELECT group_concat(nombre,', ') FROM animales a WHERE a.jaula_id=j.id) quien FROM jaulas j WHERE espacio_id=? AND activo=1 ORDER BY codigo`, e["id"])
	}
	return r
}
func gruposPara(q Q, especie string) []M {
	return q.Filas(`SELECT e.*,(SELECT count(*) FROM animales a WHERE a.espacio_id=e.id) ocupadas FROM espacios e WHERE activo=1 AND especie IN(?,'ambas') AND tipo IN('habitacion','convivencia','patio') ORDER BY codigo`, especie)
}

// noAptos son animales cuya ubicación actual incumple una restricción sanitaria.
func noAptos(q Q) []M {
	return q.Filas(`SELECT DISTINCT a.id,a.nombre,e.codigo,r.tipo,e.id espacio_id FROM animales a JOIN restricciones r ON r.animal_id=a.id AND r.fin IS NULL JOIN espacios e ON e.id=a.espacio_id
		WHERE e.tipo<>'acogida' AND ((r.tipo='aislamiento' AND e.tipo<>'aislamiento' AND coalesce(e.agente_id,0)<>coalesce(r.agente_id,-1)) OR (r.tipo='cuarentena' AND e.tipo NOT IN('ingreso','cuarentena','aislamiento')
		 AND NOT EXISTS(SELECT 1 FROM restricciones x WHERE x.animal_id=a.id AND x.tipo='aislamiento' AND x.fin IS NULL))) ORDER BY a.nombre`)
}

func plano(c *Ctx) {
	filas := destinosPara(c.Q, "")
	mal := map[any]bool{}
	for _, n := range noAptos(c.Q) {
		mal[n["espacio_id"]] = true
	}
	for _, e := range filas {
		e["sueltos"] = c.Filas("SELECT id,nombre FROM animales WHERE espacio_id=? AND jaula_id IS NULL ORDER BY nombre", e["id"])
		for _, j := range e["jaulas"].([]M) {
			j["animales"] = c.Filas("SELECT id,nombre FROM animales WHERE jaula_id=? ORDER BY nombre", j["id"])
		}
		e["agente"] = c.Str("SELECT nombre FROM agentes WHERE id=?", e["agente_id"])
		e["mal"] = mal[e["id"]]
	}
	c.pinta("espacios", "Plano de espacios", M{"Filas": filas, "Ocupacion": ocupacion(c.Q),
		"SinSitio": c.Filas("SELECT id,nombre,especie FROM animales WHERE salida IS NULL AND espacio_id IS NULL ORDER BY nombre")})
}

// ocupacion descuenta las plazas de espacios que no están disponibles.
func ocupacion(q Q) []M {
	return q.Filas(`SELECT especie,sum(capacidad) total,sum(ocupadas) ocupadas,sum(CASE WHEN estado='disponible' THEN max(capacidad-ocupadas,0) ELSE 0 END) libres FROM
		(SELECT e.*,(SELECT count(*) FROM animales a WHERE a.espacio_id=e.id) ocupadas FROM espacios e WHERE activo=1 AND tipo NOT IN('patio','acogida')) GROUP BY especie ORDER BY especie`)
}

func fichaEspacio(c *Ctx) {
	e, id := c.espacio(), c.id()
	c.pinta("espacio", e["codigo"].(string)+" "+e["nombre"].(string), M{"E": e,
		"Jaulas":    c.Filas("SELECT j.*,(SELECT count(*) FROM animales a WHERE a.jaula_id=j.id) ocupadas FROM jaulas j WHERE espacio_id=? AND activo=1 ORDER BY codigo", id),
		"Animales":  c.Filas("SELECT a.*,coalesce(j.codigo,'') jaula FROM animales a LEFT JOIN jaulas j ON j.id=a.jaula_id WHERE a.espacio_id=? ORDER BY j.codigo,a.nombre", id),
		"Historial": c.Filas(`SELECT s.*,a.nombre,coalesce(u.nombre,'') autor FROM estancias s JOIN animales a ON a.id=s.animal_id LEFT JOIN usuarios u ON u.id=s.usuario_id WHERE s.espacio_id=? ORDER BY s.desde DESC,s.id DESC LIMIT 100`, id),
		"Cambios":   c.Filas("SELECT * FROM auditoria WHERE entidad='espacios' AND entidad_id=? AND accion='cambiar estado' ORDER BY id DESC LIMIT 30", id)})
}

func mover(c *Ctx) {
	x := c.animal()
	e, j := c.destinoElegido()
	c.exige(e != 0, "Elige el espacio de destino.")
	c.exige(!(igualID(x["espacio_id"], e) && entero(x["jaula_id"]) == j), "Ya está en ese sitio.")
	motivo := c.req("motivo", "motivo del traslado")
	ev := evaluarTraslado(c.Q, c.id(), e, j, false)
	exc, hasta := "", ""
	if ev.Bloquea() {
		c.exige(ev.Salvable(), "Traslado no permitido. %s", strings.Join(ev.Firmes, " "))
		razones := strings.Join(append(ev.Sanitarios, ev.Conducta...), " ")
		c.exige(c.f("excepcion") != "", "Traslado bloqueado. %s Si es imprescindible, una persona autorizada puede registrar una excepción.", razones)
		c.soloAutoriza()
		exc, hasta = c.f("excepcion"), c.fechaReq("excepcion_hasta", "fin de la excepción")
		c.exige(hasta >= hoy(), "El fin de la excepción no puede ser una fecha pasada.")
		if len(ev.Sanitarios) > 0 {
			exc += ". Indicación veterinaria: " + c.req("excepcion_vet", "indicación veterinaria (clínica y fecha)")
		}
		exc += " [" + razones + "]"
	}
	c.trasladar(c.id(), e, j, motivo, c.f("observaciones"), exc, hasta)
	c.ir(c.volver("#alojamiento"), "Traslado registrado")
}

func (c *Ctx) introduccion() M {
	return c.hay(c.Fila(`SELECT i.*,a.nombre,a.especie,a.espacio_id actual,e.codigo,e.nombre espacio,coalesce(u.nombre,'') autor FROM introducciones i JOIN animales a ON a.id=i.animal_id
		JOIN espacios e ON e.id=i.espacio_id LEFT JOIN usuarios u ON u.id=i.usuario_id WHERE i.id=?`, c.id()), "esa introducción")
}

func iniciarIntroduccion(c *Ctx) {
	x := c.animal()
	e := c.hay(c.Fila("SELECT * FROM espacios WHERE id=? AND activo=1 AND tipo IN('habitacion','convivencia','patio')", c.num("espacio")), "el espacio de destino")
	c.exige(x["salida"] == "", "Este animal ya no está en la protectora.")
	c.exige(e["especie"] == x["especie"] || e["especie"] == "ambas", "Ese espacio es de otra especie.")
	c.exige(!igualID(x["espacio_id"], entero(e["id"])), "Ya está en ese espacio.")
	r := restriccionesDe(c.Q, c.id())
	c.exige(!r.aislado && !r.cuarentena, "No se puede empezar una introducción con una cuarentena o un aislamiento abiertos.")
	var grupo []string
	for _, o := range c.Filas("SELECT nombre FROM animales WHERE espacio_id=? ORDER BY nombre", e["id"]) {
		grupo = append(grupo, o["nombre"].(string))
	}
	c.exige(len(grupo) > 0, "Ese espacio está vacío: puedes trasladarlo directamente.")
	id := c.inserta("introducciones", M{"animal_id": c.id(), "espacio_id": e["id"], "companeros": strings.Join(grupo, ", "), "inicio": hoy(), "usuario_id": c.u.ID})
	c.inserta("introduccion_pasos", M{"introduccion_id": id, "fecha": ahora(), "fase": 1, "accion": "Inicio: contacto visual", "observaciones": c.f("observaciones"), "usuario_id": c.u.ID})
	c.audita("iniciar introducción", "animales", c.id(), "hacia %s con %s", e["codigo"], strings.Join(grupo, ", "))
	c.ir(fmt.Sprintf("/introducciones/%d", id), "Introducción iniciada en fase de contacto visual")
}

// pasoIntroduccion registra seguimiento, avance, retroceso o retirada.
// Avanzar requiere autorización; llegar a la fase 3 traslada al animal pasando por las reglas.
func pasoIntroduccion(c *Ctx) {
	i := c.introduccion()
	c.exige(i["estado"] == "en_curso", "Esta introducción ya está cerrada.")
	obs, fase, animalID, accion := c.req("observaciones", "observaciones"), entero(i["fase"]), entero(i["animal_id"]), ""
	estado := "en_curso"
	switch c.f("accion") {
	case "observar":
		accion = "Observación"
	case "avanzar":
		c.soloAutoriza()
		c.exige(fase < 3, "Ya está en la última fase.")
		fase++
		accion = "Avanza a " + strings.ToLower(etiqueta("fase", fase))
		if fase == 3 {
			ev := evaluarTraslado(c.Q, animalID, entero(i["espacio_id"]), 0, true)
			c.exige(!ev.Bloquea(), "No puede pasar a convivencia. %s", strings.Join(append(append(ev.Firmes, ev.Sanitarios...), ev.Conducta...), " "))
			c.trasladar(animalID, entero(i["espacio_id"]), 0, "Introducción progresiva, fase de convivencia", obs, "", "")
		}
	case "retroceder":
		c.exige(fase > 1, "Ya está en la primera fase.")
		if fase == 3 {
			c.vuelveDeConvivencia(i)
		}
		fase--
		accion = "Retrocede a " + strings.ToLower(etiqueta("fase", fase))
	case "integrar":
		c.soloAutoriza()
		c.exige(fase == 3, "La integración se confirma desde la fase de convivencia.")
		c.exige(igualID(i["actual"], entero(i["espacio_id"])), "El animal ya no está en ese espacio.")
		estado, accion = "integrado", "Integración satisfactoria"
	case "retirar":
		if fase == 3 {
			c.vuelveDeConvivencia(i)
		}
		estado, accion = "retirado", "Retirada"
	default:
		c.falla("Elige una acción.")
	}
	c.Exec("UPDATE introducciones SET fase=?,estado=? WHERE id=?", fase, estado, c.id())
	c.inserta("introduccion_pasos", M{"introduccion_id": c.id(), "fecha": ahora(), "fase": fase, "accion": accion, "observaciones": obs, "usuario_id": c.u.ID})
	c.audita("introducción", "animales", animalID, "%s: %s", i["codigo"], accion)
	c.ir(fmt.Sprintf("/introducciones/%d", c.id()), accion)
}

// vuelveDeConvivencia exige haber sacado antes al animal del grupo: la aplicación
// no inventa un destino.
func (c *Ctx) vuelveDeConvivencia(i M) {
	c.exige(!igualID(i["actual"], entero(i["espacio_id"])), "Primero traslada a %s fuera de %s desde su ficha y después registra este paso.", i["nombre"], i["codigo"])
}
