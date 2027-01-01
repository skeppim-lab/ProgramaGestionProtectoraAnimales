package app

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

func (a *App) rutasAdopciones() {
	a.ruta("GET /adopciones", todos, func(c *Ctx) {
		e := c.r.URL.Query().Get("estado")
		c.pinta("adopciones", "Adopciones", M{"E": e, "Filas": c.Filas(`SELECT d.*,a.nombre,a.especie,(SELECT min(prevista) FROM seguimientos s WHERE s.adopcion_id=d.id AND s.hecho IS NULL) siguiente
			FROM adopciones d JOIN animales a ON a.id=d.animal_id WHERE ?='' OR d.estado=? ORDER BY CASE d.estado WHEN 'abierta' THEN 0 WHEN 'formalizada' THEN 1 ELSE 2 END,d.id DESC LIMIT 300`, e, e),
			"Animales": c.Filas("SELECT id,nombre,especie FROM animales WHERE estado IN('disponible','evaluacion','reservado') ORDER BY nombre")})
	})
	a.ruta("POST /adopciones", todos, func(c *Ctx) {
		x := c.hay(c.Fila("SELECT * FROM animales WHERE id=? AND estado IN('disponible','evaluacion','reservado')", c.num("animal")), "un animal disponible")
		id := c.inserta("adopciones", M{"animal_id": x["id"], "creada": hoy(), "creada_por": c.u.ID, "notas": c.sinDatos("notas"), "visita1_prevista": nulo(c.fecha("visita1_prevista", "primera visita"))})
		c.audita("abrir adopción", "adopciones", id, "%s", x["nombre"])
		c.ir(fmt.Sprintf("/adopciones/%d", id), "Expediente abierto")
	})
	a.ruta("GET /adopciones/{id}", todos, func(c *Ctx) {
		d := c.adopcion()
		c.pinta("adopcion", "Adopción de "+d["nombre"].(string), M{"D": d, "Impedimentos": impedimentos(c.Q, d),
			"Seguimientos": c.Filas("SELECT s.*,coalesce(u.nombre,'') autor FROM seguimientos s LEFT JOIN usuarios u ON u.id=s.hecho_por WHERE adopcion_id=? ORDER BY numero", c.id()),
			"Reflexion":    sumaDias(texto(d["visita1"]), c.AjusteInt("dias_reflexion"))})
	})
	a.ruta("POST /adopciones/{id}/valorar", admin, valorar)
	a.ruta("POST /adopciones/{id}/citas", todos, func(c *Ctx) {
		d := c.adopcionEn("abierta")
		v := M{"visita1_prevista": nulo(c.fecha("visita1_prevista", "primera visita")), "visita2_prevista": nulo(c.fecha("visita2_prevista", "segunda cita")), "notas": c.sinDatos("notas")}
		if d["visita1"] != "" && v["visita2_prevista"] != nil {
			c.exige(texto(v["visita2_prevista"]) > d["visita1"].(string), "La segunda cita debe ser posterior a la primera visita.")
		}
		c.actualiza("adopciones", c.id(), d, v)
		c.irAdopcion("Citas guardadas")
	})
	a.ruta("POST /adopciones/{id}/visita", todos, func(c *Ctx) {
		d := c.adopcionEn("abierta")
		r := c.op("resultado", "visita")
		f := c.fechaPasada("fecha", "fecha de la visita")
		c.exige(f >= d["creada"].(string), "La visita no puede ser anterior a la solicitud (%s).", fechaES(d["creada"]))
		v := M{"visita1_resultado": r, "visita1_notas": c.sinDatos("visita_notas")}
		if r == "no_presentado" {
			v["visita1"], v["visita2_prevista"] = nil, nil
		} else {
			v["visita1"] = f
			v["visita2_prevista"] = sumaDias(f, c.AjusteInt("dias_reflexion"))
		}
		c.actualiza("adopciones", c.id(), d, v)
		msg := "Primera visita registrada. El animal no se entrega en esta cita."
		if r == "no_presentado" {
			msg = "Ausencia registrada. Programa una nueva primera visita."
		}
		c.irAdopcion(msg)
	})
	a.ruta("POST /adopciones/{id}/contrato", admin, func(c *Ctx) {
		d := c.adopcionEn("abierta")
		c.exige(d["valoracion"] == "aprobada", "La solicitud debe estar aprobada antes de preparar el contrato.")
		n := strings.ToUpper(c.f("contrato"))
		if n == "" {
			pre := "C-" + time.Now().Format("2006") + "-"
			n = fmt.Sprintf("%s%04d", pre, 1+c.Int("SELECT coalesce(max(CAST(substr(contrato,?) AS INTEGER)),0) FROM adopciones WHERE contrato LIKE ?", len(pre)+1, pre+"%"))
		}
		c.exige(reContrato.MatchString(n), "El número de contrato solo puede llevar letras, números, guiones y barras.")
		c.exige(!reDNI.MatchString(n), "El número de contrato no puede ser un DNI o NIE.")
		c.actualiza("adopciones", c.id(), d, M{"contrato": n})
		c.irAdopcion("Contrato " + n + " preparado. Imprímelo y complétalo en papel.")
	})
	a.ruta("GET /adopciones/{id}/contrato", admin, func(c *Ctx) {
		d := c.adopcion()
		c.exige(d["contrato"] != "", "Primero asigna un número de contrato.")
		c.pintaEn("suelta", "contrato", "Contrato "+d["contrato"].(string), M{"D": d, "A": c.Fila("SELECT * FROM animales WHERE id=?", d["animal_id"])})
	})
	a.ruta("POST /adopciones/{id}/formalizar", admin, formalizar)
	a.ruta("POST /adopciones/{id}/cerrar", admin, cerrarAdopcion)
	a.ruta("POST /adopciones/{id}/tramite", todos, func(c *Ctx) {
		d := c.adopcion()
		c.exige(d["estado"] == "formalizada" || d["estado"] == "completada", "El trámite se marca después de formalizar la adopción.")
		t := c.f("tramite")
		c.exige(t == "aiac" || t == "censo" || t == "contrato_archivado", "Trámite no válido.")
		c.exige(d[t] == "" || igualID(d[t], 0), "Este trámite ya estaba marcado.")
		if t == "contrato_archivado" {
			c.Exec("UPDATE adopciones SET contrato_archivado=1 WHERE id=?", c.id())
		} else {
			f := c.fechaPasada("fecha", "fecha del trámite")
			c.exige(f >= d["fecha"].(string), "El trámite no puede ser anterior a la adopción.")
			c.Exec("UPDATE adopciones SET "+t+"=?,"+t+"_por=? WHERE id=?", f, c.u.ID, c.id())
		}
		c.audita("completar trámite", "adopciones", c.id(), "%s", t)
		c.irAdopcion("Trámite marcado como hecho")
	})
	a.ruta("POST /seguimientos/{id}", todos, func(c *Ctx) {
		s := c.hay(c.Fila("SELECT s.*,d.estado,d.fecha FROM seguimientos s JOIN adopciones d ON d.id=s.adopcion_id WHERE s.id=?", c.id()), "ese seguimiento")
		c.exige(s["hecho"] == "" && s["estado"] == "formalizada", "Este seguimiento no está pendiente.")
		f := c.fechaPasada("fecha", "fecha del seguimiento")
		c.exige(f >= s["fecha"].(string), "El seguimiento no puede ser anterior a la adopción.")
		c.Exec("UPDATE seguimientos SET hecho=?,hecho_por=?,notas=? WHERE id=?", f, c.u.ID, c.sinDatos("notas"), c.id())
		id, msg := entero(s["adopcion_id"]), "Seguimiento marcado como realizado"
		if c.Int("SELECT count(*) FROM seguimientos WHERE adopcion_id=? AND hecho IS NULL", id) == 0 {
			c.Exec("UPDATE adopciones SET estado='completada',cierre=? WHERE id=?", hoy(), id)
			msg = "Último seguimiento realizado. El proceso queda cerrado."
		}
		c.audita("marcar seguimiento", "adopciones", id, "número %d", s["numero"])
		c.ir(fmt.Sprintf("/adopciones/%d", id), msg)
	})
}

func (c *Ctx) irAdopcion(msg string) { c.ir(fmt.Sprintf("/adopciones/%d", c.id()), msg) }
func (c *Ctx) adopcion() M {
	return c.hay(c.Fila(`SELECT d.*,a.nombre,a.especie,a.estado animal_estado,coalesce(a.chip,'') chip,coalesce(u.nombre,'') valorada_por FROM adopciones d JOIN animales a ON a.id=d.animal_id
		LEFT JOIN usuarios u ON u.id=d.valoracion_por WHERE d.id=?`, c.id()), "ese expediente")
}
func (c *Ctx) adopcionEn(estado string) M {
	d := c.adopcion()
	c.exige(d["estado"] == estado, "El expediente está «%s» y no admite este cambio.", etiqueta("adopcion", d["estado"]))
	return d
}

var (
	reContrato = regexp.MustCompile(`^[A-Z0-9][A-Z0-9/_-]{2,29}$`)
	reDNI      = regexp.MustCompile(`(?i)\b(\d{8}|[XYZ]\d{7})[\s-]?[A-Z]\b`)
	reCorreo   = regexp.MustCompile(`[^\s@]+@[^\s@]+\.[^\s@]+`)
	reTelefono = regexp.MustCompile(`(?:^|\D)(?:\+?34[\s.-]?)?[6789](?:[\s.-]?\d){8}(?:\D|$)`)
)

// datoPersonal detecta los descuidos más habituales. No puede reconocer nombres
// ni direcciones: por eso cada campo lleva además un recordatorio.
func datoPersonal(s string) string {
	switch {
	case reDNI.MatchString(s):
		return "un DNI o NIE"
	case reCorreo.MatchString(s):
		return "un correo electrónico"
	case reTelefono.MatchString(s):
		return "un teléfono"
	}
	return ""
}
func (c *Ctx) sinDatos(k string) string {
	v := c.f(k)
	d := datoPersonal(v)
	c.exige(d == "", "Parece que has escrito %s. Los datos del adoptante solo van en el contrato en papel: quítalo para guardar.", d)
	return v
}

func valorar(c *Ctx) {
	d := c.adopcionEn("abierta")
	v := c.op("valoracion", "valoracion")
	motivo := c.sinDatos("motivo")
	c.exige(motivo != "" || v == "pendiente", "Explica el motivo de la decisión.")
	if v == "aprobada" {
		c.exige(d["animal_estado"] == "disponible" || d["valoracion"] == "aprobada", "El animal debe estar «Disponible» para reservarlo. Ahora está «%s».", etiqueta("estado", d["animal_estado"]))
	}
	campos := M{"valoracion": v, "valoracion_motivo": motivo, "valoracion_por": c.u.ID}
	if v == "denegada" {
		campos["estado"], campos["cierre"], campos["cierre_motivo"] = "denegada", hoy(), motivo
	}
	c.actualiza("adopciones", c.id(), d, campos)
	if v == "aprobada" {
		c.Exec("UPDATE animales SET estado='reservado' WHERE id=?", d["animal_id"])
	} else if d["valoracion"] == "aprobada" {
		c.liberaReserva(d["animal_id"])
	}
	c.irAdopcion("Valoración guardada: " + etiqueta("valoracion", v))
}

func (c *Ctx) liberaReserva(animal any) {
	r := restriccionesDe(c.Q, animal)
	e := "disponible"
	if r.aislado {
		e = "aislamiento"
	} else if r.cuarentena {
		e = "cuarentena"
	}
	c.Exec("UPDATE animales SET estado=? WHERE id=? AND estado='reservado'", e, animal)
}

// impedimentos enumera lo que falta para la entrega (RF-021, RF-025, RN-08).
func impedimentos(q Q, d M) (r []string) {
	if d["estado"] != "abierta" {
		return
	}
	if d["valoracion"] != "aprobada" {
		r = append(r, "La solicitud no está aprobada.")
	}
	if d["visita1"] == "" {
		r = append(r, "Falta registrar la primera visita.")
	} else if d["visita1"].(string) >= hoy() {
		r = append(r, "No se puede entregar el animal el mismo día de la primera visita.")
	}
	if d["visita1_resultado"] == "desfavorable" {
		r = append(r, "La primera visita fue desfavorable.")
	}
	if d["contrato"] == "" {
		r = append(r, "Falta asignar el número de contrato.")
	}
	if d["chip"] == "" {
		r = append(r, "El animal no tiene microchip registrado.")
	}
	if x := restriccionesDe(q, d["animal_id"]); x.aislado || x.cuarentena {
		r = append(r, "El animal tiene una cuarentena o un aislamiento abierto.")
	}
	return
}

func formalizar(c *Ctx) {
	d := c.adopcionEn("abierta")
	if f := impedimentos(c.Q, d); len(f) > 0 {
		c.falla("No se puede formalizar. %s", strings.Join(f, " "))
	}
	f := c.fechaPasada("fecha", "fecha de firma y entrega")
	c.exige(f > d["visita1"].(string), "La entrega debe ser posterior al día de la primera visita.")
	c.exige(c.f("firmado") != "", "Confirma que el contrato en papel está firmado.")
	c.exige(c.f("transporte") != "", "Confirma el transportín (gato) o el transporte seguro (perro).")
	c.exige(c.f("documentacion") != "", "Confirma la entrega de la información sanitaria, de conducta y de bienestar.")
	motivo := c.sinDatos("reflexion_motivo")
	fin := sumaDias(d["visita1"].(string), c.AjusteInt("dias_reflexion"))
	c.exige(f >= fin || motivo != "", "El periodo de reflexión termina el %s. Para adelantar la entrega, explica el motivo.", fechaES(fin))
	imp := c.centimos("donacion", "donación")
	animal := entero(d["animal_id"])
	c.actualiza("adopciones", c.id(), d, M{"estado": "formalizada", "fecha": f, "contrato_firma": f, "contrato_archivado": c.marca("archivado"), "transporte": 1, "documentacion": 1,
		"equipamiento": c.sinDatos("equipamiento"), "reflexion_motivo": motivo, "chip_limite": sumaDias(f, c.AjusteInt("dias_censo"))})
	for i, m := range []int{3, 6, 12} {
		c.inserta("seguimientos", M{"adopcion_id": c.id(), "numero": i + 1, "prevista": sumaMeses(f, m)})
	}
	if imp > 0 { // la donación es un apunte aparte, nunca el precio del animal (RN-10)
		c.inserta("apuntes", M{"tipo": "ingreso", "fecha": f, "importe_cent": imp, "categoria": "donacion_adopcion", "concepto": "Donación vinculada al contrato " + texto(d["contrato"]),
			"medio": c.op("medio", "medio"), "justificante": "", "animal_id": animal, "adopcion_id": c.id(), "creado": ahora(), "usuario_id": c.u.ID})
	}
	c.Exec("UPDATE adopciones SET estado='cancelada',cierre=?,cierre_motivo='El animal ha sido adoptado en otro expediente' WHERE animal_id=? AND id<>? AND estado='abierta'", hoy(), animal, c.id())
	c.desalojar(animal)
	c.Exec("UPDATE animales SET estado='adoptado',salida=?,salida_motivo=? WHERE id=?", f, "Adopción, contrato "+texto(d["contrato"]), animal)
	c.audita("formalizar adopción", "adopciones", c.id(), "%s, contrato %s", d["nombre"], d["contrato"])
	c.irAdopcion("Adopción formalizada. Quedan programados los seguimientos y el cambio de titularidad.")
}

func cerrarAdopcion(c *Ctx) {
	d := c.adopcion()
	motivo := c.sinDatos("motivo")
	c.exige(motivo != "", "Explica el motivo.")
	switch d["estado"] {
	case "abierta":
		c.actualiza("adopciones", c.id(), d, M{"estado": "cancelada", "cierre": hoy(), "cierre_motivo": motivo})
		if d["valoracion"] == "aprobada" {
			c.liberaReserva(d["animal_id"])
		}
		c.irAdopcion("Expediente cancelado")
	case "formalizada", "completada":
		c.actualiza("adopciones", c.id(), d, M{"estado": "devuelta", "cierre": hoy(), "cierre_motivo": motivo})
		c.reingresar(entero(d["animal_id"]), "Devolución de la adopción: "+motivo)
		c.ir(fmt.Sprintf("/animales/%v", d["animal_id"]), "Devolución registrada. El animal vuelve en cuarentena y sin ubicación.")
	default:
		c.falla("El expediente ya está cerrado.")
	}
}
