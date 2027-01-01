package app

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

func (a *App) rutasAnimales() {
	a.ruta("GET /animales", todos, biblioteca)
	a.ruta("GET /animales/nuevo", todos, func(c *Ctx) {
		c.pinta("animal_form", "Registrar ingreso", M{"A": animalVacio(), "Nuevo": true, "Destinos": destinos(c.Q)})
	})
	a.ruta("POST /animales/nuevo", todos, registrarIngreso)
	a.ruta("GET /animales/{id}", todos, fichaAnimal)
	a.ruta("GET /animales/{id}/editar", todos, func(c *Ctx) {
		x := c.animal()
		c.pinta("animal_form", "Editar a "+x["nombre"].(string), M{"A": x, "Nuevo": false, "Destinos": nil})
	})
	a.ruta("POST /animales/{id}/editar", todos, func(c *Ctx) {
		x := c.animal()
		c.actualiza("animales", c.id(), x, c.leeAnimal())
		c.ir(c.r.URL.Path[:strings.LastIndex(c.r.URL.Path, "/")], "Ficha guardada")
	})
	a.ruta("POST /animales/{id}/estado", todos, cambiarEstado)
	a.ruta("POST /animales/{id}/salida", admin, registrarSalida)
	a.ruta("POST /animales/{id}/reingreso", todos, func(c *Ctx) {
		x := c.animal()
		c.exige(x["estado"] == "perdido" || x["estado"] == "trasladado" || x["estado"] == "baja", "Este animal no admite reingreso. Si es una adopción devuelta, regístralo en el expediente de adopción.")
		c.reingresar(c.id(), "Reingreso: "+c.req("motivo", "motivo"))
		c.ir(fmt.Sprintf("/animales/%d", c.id()), "Reingreso registrado. Queda en cuarentena y sin ubicación.")
	})
	a.ruta("POST /animales/{id}/observacion", todos, func(c *Ctx) {
		c.animal()
		id := c.inserta("observaciones", M{"animal_id": c.id(), "fecha": ahora(), "tipo": c.op("tipo", "observacion"), "texto": c.req("texto", "observación"), "usuario_id": c.u.ID})
		c.audita("añadir observación", "animales", c.id(), "observación %d", id)
		c.ir(c.volver("#seguimiento"), "Observación guardada")
	})
	a.ruta("POST /animales/{id}/conducta", todos, func(c *Ctx) {
		c.animal()
		v := M{"animal_id": c.id(), "fecha": ahora(), "ambito": c.op("ambito", "ambito"), "valor": c.op("valor", "compat"), "confianza": c.op("confianza", "confianza"),
			"detonantes": c.f("detonantes"), "notas": c.f("notas"), "usuario_id": c.u.ID}
		c.inserta("conducta", v)
		c.audita("evaluar conducta", "animales", c.id(), "%s: %s", etiqueta("ambito", v["ambito"]), etiqueta("compat", v["valor"]))
		c.ir(c.volver("#conducta"), "Evaluación guardada")
	})
	a.ruta("POST /animales/{id}/relacion", todos, func(c *Ctx) {
		x, otro := c.animal(), c.num("otro")
		o := c.hay(c.Fila("SELECT * FROM animales WHERE id=?", otro), "el otro animal")
		c.exige(otro != c.id(), "Elige un animal distinto.")
		c.exige(o["especie"] == x["especie"], "Solo se registra convivencia entre animales de la misma especie.")
		v := c.op("valor", "relacion")
		c.Exec(`INSERT INTO relaciones VALUES(?,?,?,?,?,?) ON CONFLICT DO UPDATE SET valor=excluded.valor,motivo=excluded.motivo,fecha=excluded.fecha,usuario_id=excluded.usuario_id`,
			min(otro, c.id()), max(otro, c.id()), v, c.req("motivo", "motivo"), hoy(), c.u.ID)
		c.audita("registrar convivencia", "animales", c.id(), "con %s (%d): %s. %s", o["nombre"], otro, etiqueta("relacion", v), c.f("motivo"))
		c.ir(c.volver("#conducta"), "Convivencia registrada")
	})
	a.ruta("POST /animales/{id}/adjunto", todos, func(c *Ctx) {
		c.animal()
		clase := c.op("clase", "clase")
		ids := c.guardaAdjuntos("archivos", M{"clase": clase, "animal_id": c.id()})
		c.exige(len(ids) > 0, "Elige al menos un archivo.")
		if clase == "foto" && c.Str("SELECT mime FROM adjuntos WHERE id=?", ids[0]) != "application/pdf" && (c.f("principal") != "" || c.Str("SELECT foto_id FROM animales WHERE id=?", c.id()) == "") {
			c.Exec("UPDATE animales SET foto_id=? WHERE id=?", ids[0], c.id())
		}
		c.audita("adjuntar", "animales", c.id(), "%d archivo(s), %s", len(ids), etiqueta("clase", clase))
		c.ir(c.volver("#documentos"), "Archivos guardados")
	})
	a.ruta("GET /animales/{id}/ficha", todos, func(c *Ctx) {
		x := c.animal()
		c.exige(x["estado"] == "disponible" || x["estado"] == "reservado", "La ficha de adopción solo se genera para animales disponibles o reservados.")
		c.pintaEn("suelta", "ficha_adopcion", x["nombre"].(string), M{"A": x, "Conducta": conductas(c.Q, c.id())})
	})
	a.ruta("GET /adjuntos/{id}", todos, servirAdjunto)
}

func (c *Ctx) animal() M {
	return c.hay(c.Fila(`SELECT a.*,coalesce(e.codigo,'') espacio,coalesce(e.nombre,'') espacio_nombre,coalesce(e.tipo,'') espacio_tipo,coalesce(j.codigo,'') jaula
		FROM animales a LEFT JOIN espacios e ON e.id=a.espacio_id LEFT JOIN jaulas j ON j.id=a.jaula_id WHERE a.id=?`, c.id()), "ese animal")
}
func (c *Ctx) volver(ancla string) string { return fmt.Sprintf("/animales/%d%s", c.id(), ancla) }

func animalVacio() M {
	m := M{"ingreso": hoy(), "nacimiento_estimado": int64(1), "chip_verificado": int64(0), "especie": "gato", "sexo": "desconocido", "tamano": "desconocido",
		"vacunacion": "desconocida", "esterilizado": "desconocido"}
	for _, k := range strings.Fields("nombre raza color nacimiento chip chip_fecha chip_centro chip_registro procedencia municipio entregado_por relato grupo_origen salud_inicial conducta_inicial descripcion id") {
		m[k] = ""
	}
	return m
}

var reChip = regexp.MustCompile(`^[0-9A-Z]{9,15}$`)

// leeAnimal lee la ficha. Solo la especie y la fecha son imprescindibles:
// nunca se impide un ingreso por falta de información.
func (c *Ctx) leeAnimal() M {
	nombre := c.f("nombre")
	if nombre == "" {
		nombre = "Sin nombre"
	}
	chip := strings.ToUpper(strings.NewReplacer(" ", "", "-", "", ".", "").Replace(c.f("chip")))
	c.exige(chip == "" || reChip.MatchString(chip), "El microchip debe tener entre 9 y 15 letras o números (lo habitual son 15 cifras).")
	nac := c.fecha("nacimiento", "nacimiento")
	if nac == "" && c.f("edad") != "" {
		n := int(c.num("edad"))
		c.exige(n > 0 && n < 400, "La edad estimada no es válida.")
		if c.f("edad_unidad") == "anos" {
			n *= 12
		}
		nac = time.Now().AddDate(0, -n, 0).Format(fFecha)
	}
	c.exige(nac <= hoy(), "La fecha de nacimiento no puede ser futura.")
	return M{"especie": c.op("especie", "especie"), "nombre": nombre, "sexo": c.op("sexo", "sexo"), "raza": c.f("raza"), "tamano": c.op("tamano", "tamano"), "color": c.f("color"),
		"nacimiento": nulo(nac), "nacimiento_estimado": c.marca("nacimiento_estimado"), "chip": nulo(chip), "chip_fecha": nulo(c.fecha("chip_fecha", "implantación del microchip")),
		"chip_centro": c.f("chip_centro"), "chip_registro": c.f("chip_registro"), "chip_verificado": c.marca("chip_verificado"), "ingreso": c.fechaPasada("ingreso", "fecha de entrada"),
		"procedencia": c.f("procedencia"), "municipio": c.f("municipio"), "entregado_por": c.f("entregado_por"), "relato": c.f("relato"), "grupo_origen": c.f("grupo_origen"),
		"vacunacion": c.op("vacunacion", "vacunacion"), "esterilizado": c.op("esterilizado", "sino"), "salud_inicial": c.f("salud_inicial"), "conducta_inicial": c.f("conducta_inicial"), "descripcion": c.f("descripcion")}
}

func registrarIngreso(c *Ctx) {
	v := c.leeAnimal()
	v["estado"], v["creado"], v["creado_por"] = "cuarentena", ahora(), c.u.ID
	id := c.inserta("animales", v)
	c.audita("registrar ingreso", "animales", id, "%s, %s", v["nombre"], v["especie"])
	c.abreCuarentena(id, v["ingreso"].(string))
	if fotos := c.guardaAdjuntos("fotos", M{"clase": "foto", "animal_id": id}); len(fotos) > 0 {
		c.Exec("UPDATE animales SET foto_id=? WHERE id=?", fotos[0], id)
	}
	msg := "Ingreso registrado. Empieza la cuarentena."
	if e, j := c.destinoElegido(); e != 0 {
		ev := evaluarTraslado(c.Q, id, e, j, false)
		c.exige(!ev.Bloquea(), "No se puede alojar ahí: %s Elige otro espacio o déjalo sin ubicación.", strings.Join(append(append(ev.Firmes, ev.Sanitarios...), ev.Conducta...), " "))
		c.trasladar(id, e, j, "Ingreso", "", "", "")
	} else {
		msg += " Falta asignarle un espacio."
	}
	c.ir(fmt.Sprintf("/animales/%d", id), msg)
}

// abreCuarentena aplica RN-03: todo animal entrante empieza en observación.
func (c *Ctx) abreCuarentena(id int64, desde string) {
	c.inserta("restricciones", M{"animal_id": id, "tipo": "cuarentena", "inicio": desde, "fin_prevista": sumaDias(desde, c.AjusteInt("dias_observacion")),
		"medidas": "Observación inicial", "creado_por": c.u.ID})
}

func (c *Ctx) reingresar(id int64, motivo string) {
	// Pudo salir con restricciones abiertas: siguen vigentes, no se duplican ni se ocultan.
	r, estado := restriccionesDe(c.Q, id), "cuarentena"
	if r.aislado {
		estado = "aislamiento"
	}
	c.Exec("UPDATE animales SET estado=?,salida=NULL,salida_motivo='' WHERE id=?", estado, id)
	if r.cuarentena {
		c.Exec("UPDATE restricciones SET fin_prevista=? WHERE animal_id=? AND tipo='cuarentena' AND fin IS NULL", sumaDias(hoy(), c.AjusteInt("dias_observacion")), id)
	} else {
		c.abreCuarentena(id, hoy())
	}
	c.inserta("observaciones", M{"animal_id": id, "fecha": ahora(), "tipo": "otro", "texto": motivo, "usuario_id": c.u.ID})
	c.audita("reingresar", "animales", id, "%s", motivo)
}

func cambiarEstado(c *Ctx) {
	x, v := c.animal(), c.f("estado")
	c.exige(v == "disponible" || v == "evaluacion", "Elige un estado válido.")
	c.exige(x["estado"] == "disponible" || x["estado"] == "evaluacion", "Desde «%s» el estado cambia con su propio trámite (alta sanitaria, adopción o salida).", etiqueta("estado", x["estado"]))
	r := restriccionesDe(c.Q, c.id())
	c.exige(!r.aislado && !r.cuarentena, "Tiene una cuarentena o un aislamiento sin cerrar.")
	c.Exec("UPDATE animales SET estado=? WHERE id=?", v, c.id())
	c.audita("cambiar estado", "animales", c.id(), "%s → %s", x["estado"], v)
	c.ir(c.volver(""), "Estado cambiado a «"+etiqueta("estado", v)+"»")
}

func registrarSalida(c *Ctx) {
	x := c.animal()
	c.exige(x["salida"] == "", "Este animal ya tiene registrada su salida.")
	estado, f, motivo := c.op("estado", "salida"), c.fechaPasada("fecha", "fecha de salida"), c.req("motivo", "motivo")
	c.exige(f >= x["ingreso"].(string), "La salida no puede ser anterior al ingreso.")
	c.desalojar(c.id())
	c.Exec("UPDATE animales SET estado=?,salida=?,salida_motivo=? WHERE id=?", estado, f, motivo, c.id())
	c.Exec("UPDATE adopciones SET estado='cancelada',cierre=?,cierre_motivo='Salida del animal' WHERE animal_id=? AND estado='abierta'", hoy(), c.id())
	if estado == "fallecido" { // no tiene sentido mantener restricciones abiertas
		c.Exec("UPDATE restricciones SET fin=?,fin_notas='Fallecimiento',fin_por=? WHERE animal_id=? AND fin IS NULL", f, c.u.ID, c.id())
	}
	c.audita("registrar salida", "animales", c.id(), "%s el %s: %s", etiqueta("salida", estado), fechaES(f), motivo)
	c.ir(c.volver(""), "Salida registrada")
}

func conductas(q Q, id any) []M {
	r := []M{}
	for _, l := range listas["ambito"] {
		f := q.Fila("SELECT c.*,u.nombre autor FROM conducta c LEFT JOIN usuarios u ON u.id=c.usuario_id WHERE animal_id=? AND ambito=? ORDER BY fecha DESC,c.id DESC LIMIT 1", id, l[0])
		if f == nil {
			f = M{"ambito": l[0], "valor": "desconocida", "confianza": "", "detonantes": "", "notas": "", "fecha": "", "autor": ""}
		}
		r = append(r, f)
	}
	return r
}

const filtroCompat = `coalesce((SELECT valor FROM conducta k WHERE k.animal_id=a.id AND k.ambito=? ORDER BY fecha DESC,id DESC LIMIT 1),'desconocida')`

func biblioteca(c *Ctx) {
	g := c.r.URL.Query()
	w, args := []string{"1=1"}, []any{}
	add := func(s string, v ...any) { w, args = append(w, s), append(args, v...) }
	F := M{}
	for _, k := range strings.Fields("q especie sexo tamano estado raza edad espacio ambito") {
		F[k] = strings.TrimSpace(g.Get(k))
	}
	for _, k := range []string{"especie", "sexo", "tamano"} {
		if F[k] != "" {
			add("a."+k+"=?", F[k])
		}
	}
	switch F["estado"] {
	case "":
		add("a.salida IS NULL")
	case "todos":
	default:
		add("a.estado=?", F["estado"])
	}
	if s := F["q"].(string); s != "" {
		p := "%" + escapaLike(s) + "%"
		add(`(a.nombre LIKE ? ESCAPE '\' OR a.chip LIKE ? ESCAPE '\' OR a.color LIKE ? ESCAPE '\')`, p, p, p)
	}
	if s := F["raza"].(string); s != "" {
		add(`a.raza LIKE ? ESCAPE '\'`, "%"+escapaLike(s)+"%")
	}
	if F["espacio"] != "" {
		add("a.espacio_id=?", F["espacio"])
	}
	tramo := func(desde, hasta int) { // meses [desde,hasta)
		n := time.Now()
		add("a.nacimiento<=? AND a.nacimiento>?", n.AddDate(0, -desde, 0).Format(fFecha), n.AddDate(0, -hasta, 0).Format(fFecha))
	}
	switch F["edad"] {
	case "cachorro":
		tramo(0, 12)
	case "joven":
		tramo(12, 36)
	case "adulto":
		tramo(36, 96)
	case "mayor":
		tramo(96, 600)
	case "desconocida":
		add("a.nacimiento IS NULL")
	}
	// "No evaluado" nunca se muestra como compatible (RN-07).
	if s := F["ambito"].(string); s != "" {
		add(filtroCompat+" IN('compatible','condiciones')", s)
	}
	filas := c.Filas(`SELECT a.*,coalesce(e.codigo,'') espacio,coalesce(j.codigo,'') jaula FROM animales a LEFT JOIN espacios e ON e.id=a.espacio_id
		LEFT JOIN jaulas j ON j.id=a.jaula_id WHERE `+strings.Join(w, " AND ")+` ORDER BY a.nombre COLLATE NOCASE,a.id LIMIT 301`, args...)
	mas := len(filas) > 300
	if mas {
		filas = filas[:300]
	}
	if s, _ := F["ambito"].(string); s != "" {
		for _, f := range filas {
			k := c.Fila("SELECT valor,confianza FROM conducta WHERE animal_id=? AND ambito=? ORDER BY fecha DESC,id DESC LIMIT 1", f["id"], s)
			f["compat"] = etiqueta("compat", k["valor"]) + ". Confianza " + strings.ToLower(etiqueta("confianza", k["confianza"]))
		}
	}
	c.pinta("animales", "Animales", M{"Filas": filas, "Mas": mas, "F": F, "Espacios": c.Filas("SELECT id,codigo,nombre FROM espacios WHERE activo=1 ORDER BY codigo")})
}

func escapaLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(s)
}

func fichaAnimal(c *Ctx) {
	x, id := c.animal(), c.id()
	restr := c.Filas(`SELECT r.*,coalesce(g.nombre,'') agente,coalesce(g.regla,'') regla,coalesce(u.nombre,'') autor,coalesce(f.nombre,'') cerrado_por FROM restricciones r LEFT JOIN agentes g ON g.id=r.agente_id
		LEFT JOIN usuarios u ON u.id=r.creado_por LEFT JOIN usuarios f ON f.id=r.fin_por WHERE r.animal_id=? ORDER BY r.fin IS NOT NULL,r.inicio DESC,r.id DESC`, id)
	for _, r := range restr {
		r["contactos"] = []M{}
		if r["tipo"] == "aislamiento" && r["fin"] == "" {
			r["contactos"] = contactos(c.Q, r["id"])
		}
	}
	eventos := c.Filas(`SELECT e.*,coalesce(g.nombre,'') agente,coalesce(u.nombre,'') autor,coalesce(p.nombre,'') hecha_por,
		coalesce((SELECT max(s.id) FROM eventos_salud s WHERE s.corrige_id=e.id),0) sustituido
		FROM eventos_salud e LEFT JOIN agentes g ON g.id=e.agente_id LEFT JOIN usuarios u ON u.id=e.creado_por LEFT JOIN usuarios p ON p.id=e.proxima_por
		WHERE e.animal_id=? ORDER BY e.fecha DESC,e.id DESC`, id)
	for _, e := range eventos {
		e["adjuntos"] = c.Filas("SELECT id,nombre FROM adjuntos WHERE evento_id=?", e["id"])
	}
	c.pinta("animal", x["nombre"].(string), M{"A": x, "Restricciones": restr, "Eventos": eventos, "Conducta": conductas(c.Q, id),
		"Exposiciones":  exposiciones(c.Q, id),
		"Observaciones": c.Filas("SELECT o.*,coalesce(u.nombre,'') autor FROM observaciones o LEFT JOIN usuarios u ON u.id=o.usuario_id WHERE animal_id=? ORDER BY fecha DESC,o.id DESC LIMIT 200", id),
		"Estancias": c.Filas(`SELECT s.*,e.codigo,e.nombre espacio,coalesce(j.codigo,'') jaula,coalesce(u.nombre,'') autor,coalesce(pe.codigo,'') origen FROM estancias s JOIN espacios e ON e.id=s.espacio_id
			LEFT JOIN jaulas j ON j.id=s.jaula_id LEFT JOIN usuarios u ON u.id=s.usuario_id LEFT JOIN estancias p ON p.id=s.anterior_id LEFT JOIN espacios pe ON pe.id=p.espacio_id
			WHERE s.animal_id=? ORDER BY s.desde DESC,s.id DESC`, id),
		"Relaciones":     c.Filas(`SELECT r.*,a.id otro_id,a.nombre FROM relaciones r JOIN animales a ON a.id=CASE WHEN r.animal_a=? THEN r.animal_b ELSE r.animal_a END WHERE ? IN(r.animal_a,r.animal_b) ORDER BY a.nombre`, id, id),
		"Companeros":     c.Filas("SELECT id,nombre FROM animales WHERE especie=? AND salida IS NULL AND id<>? ORDER BY nombre", x["especie"], id),
		"Introducciones": c.Filas("SELECT i.*,e.codigo,e.nombre espacio FROM introducciones i JOIN espacios e ON e.id=i.espacio_id WHERE i.animal_id=? ORDER BY i.id DESC", id),
		"Adopciones":     c.Filas("SELECT * FROM adopciones WHERE animal_id=? ORDER BY id DESC", id),
		"Adjuntos":       c.Filas("SELECT * FROM adjuntos WHERE animal_id=? AND apunte_id IS NULL ORDER BY fecha DESC,id DESC", id),
		"Agentes":        c.Filas("SELECT * FROM agentes WHERE especie IN(?,'ambas') ORDER BY nombre", x["especie"]),
		"Destinos":       destinosPara(c.Q, x["especie"].(string)), "Grupos": gruposPara(c.Q, x["especie"].(string)),
	})
}

func buscar(c *Ctx) {
	s := strings.TrimSpace(c.r.URL.Query().Get("q"))
	d := M{"Q": s, "Animales": []M{}, "Adopciones": []M{}}
	if s != "" {
		p := "%" + escapaLike(s) + "%"
		d["Animales"] = c.Filas(`SELECT id,nombre,especie,estado,coalesce(chip,'') chip FROM animales WHERE nombre LIKE ? ESCAPE '\' OR chip LIKE ? ESCAPE '\' OR id=? ORDER BY salida IS NOT NULL,nombre LIMIT 50`, p, p, entero(s))
		d["Adopciones"] = c.Filas(`SELECT d.id,d.contrato,d.estado,a.nombre FROM adopciones d JOIN animales a ON a.id=d.animal_id WHERE d.contrato LIKE ? ESCAPE '\' ORDER BY d.id DESC LIMIT 50`, p)
	}
	c.pinta("buscar", "Buscar", d)
}
