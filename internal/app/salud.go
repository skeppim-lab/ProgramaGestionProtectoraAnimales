package app

import (
	"fmt"
	"strconv"
	"strings"
)

func (a *App) rutasSalud() {
	a.ruta("POST /animales/{id}/salud", todos, registrarEvento)
	a.ruta("POST /salud/{id}/hecho", todos, func(c *Ctx) {
		e := c.hay(c.Fila("SELECT * FROM eventos_salud WHERE id=?", c.id()), "ese registro")
		c.exige(e["proxima_hecha"] == "", "Este aviso ya estaba marcado como hecho.")
		c.Exec("UPDATE eventos_salud SET proxima_hecha=?,proxima_por=? WHERE id=?", ahora(), c.u.ID, c.id())
		c.audita("marcar aviso hecho", "animales", entero(e["animal_id"]), "%s previsto el %s", etiqueta("evento", e["tipo"]), fechaES(e["proxima"]))
		c.ir(c.origenSeguro(fmt.Sprintf("/animales/%v#salud", e["animal_id"])), "Aviso marcado como hecho")
	})
	a.ruta("POST /animales/{id}/aislar", todos, aislar)
	a.ruta("POST /restricciones/{id}/alta", todos, altaSanitaria)
}

// origenSeguro vuelve al panel si la acción se hizo desde allí.
func (c *Ctx) origenSeguro(defecto string) string {
	if c.f("volver") == "panel" {
		return "/"
	}
	return defecto
}

// registrarEvento añade al historial. Nada se sobrescribe: una corrección es
// otro registro que apunta al anterior.
func registrarEvento(c *Ctx) {
	x, id := c.animal(), c.id()
	v := M{"animal_id": id, "tipo": c.op("tipo", "evento"), "fecha": c.fechaPasada("fecha", "fecha"), "origen": c.op("origen", "origen"), "clinica": c.f("clinica"),
		"descripcion": c.req("descripcion", "descripción"), "agente_id": nulo(c.num("agente")), "resultado": c.op("resultado", "resultado"), "producto": c.f("producto"),
		"dosis": c.f("dosis"), "frecuencia": c.f("frecuencia"), "hasta": nulo(c.fecha("hasta", "fin del tratamiento")), "peso": c.medida("peso", "peso", 0.02, 120), "temperatura": c.medida("temperatura", "temperatura", 25, 45),
		"proxima": nulo(c.fecha("proxima", "próxima fecha")), "corrige_id": nulo(c.num("corrige")), "creado": ahora(), "creado_por": c.u.ID}
	if v["origen"] == "veterinario" {
		c.exige(v["clinica"] != "", "Indica la clínica veterinaria que comunica este dato.")
	}
	if v["tipo"] == "diagnostico" {
		c.exige(v["origen"] == "veterinario", "Un diagnóstico debe venir del veterinario. Si es algo que has observado, regístralo como «Síntoma».")
	}
	if v["tipo"] == "prueba" {
		c.exige(v["resultado"] != "", "Indica el resultado de la prueba, aunque esté pendiente.")
	}
	if k := c.num("corrige"); k != 0 {
		c.hay(c.Fila("SELECT id FROM eventos_salud WHERE id=? AND animal_id=?", k, id), "el registro que se corrige")
	}
	if ag := c.num("agente"); ag != 0 {
		c.hay(c.Fila("SELECT id FROM agentes WHERE id=? AND especie IN(?,'ambas')", ag, x["especie"]), "esa enfermedad para esta especie")
	}
	ev := c.inserta("eventos_salud", v)
	c.guardaAdjuntos("archivos", M{"clase": "informe", "animal_id": id, "evento_id": ev})
	c.audita("añadir a historial", "animales", id, "%s (registro %d)", etiqueta("evento", v["tipo"]), ev)
	msg := "Registro añadido al historial"
	if v["tipo"] == "prueba" || v["corrige_id"] != nil {
		c.recalculaTests(id)
	}
	if v["tipo"] == "esterilizacion" {
		c.Exec("UPDATE animales SET esterilizado='si' WHERE id=?", id)
	}
	if v["resultado"] == "positivo" && v["agente_id"] != nil {
		msg += ". Resultado positivo: valora con el veterinario si hace falta un aislamiento"
	}
	c.ir(c.volver("#salud"), msg)
}

func (c *Ctx) medida(k, et string, minimo, maximo float64) any {
	v := c.f(k)
	if v == "" {
		return nil
	}
	n, err := strconv.ParseFloat(strings.Replace(v, ",", ".", 1), 64)
	c.exige(err == nil && n >= minimo && n <= maximo, "El valor de «%s» no parece correcto.", et)
	return n
}

// recalculaTests deriva FeLV y FIV del último test vigente (no corregido).
func (c *Ctx) recalculaTests(id int64) {
	for codigo, campo := range map[string]string{"FELV": "felv", "FIV": "fiv"} {
		r := c.Str(`SELECT e.resultado FROM eventos_salud e JOIN agentes g ON g.id=e.agente_id WHERE e.animal_id=? AND e.tipo='prueba' AND g.codigo=? AND e.resultado IN('pendiente','negativo','positivo')
			AND NOT EXISTS(SELECT 1 FROM eventos_salud s WHERE s.corrige_id=e.id) ORDER BY e.fecha DESC,e.id DESC LIMIT 1`, id, codigo)
		if r == "" {
			r = "desconocido"
		}
		c.Exec("UPDATE animales SET "+campo+"=? WHERE id=?", r, id)
	}
}

func aislar(c *Ctx) {
	x, id, ag := c.animal(), c.id(), c.num("agente")
	c.exige(x["salida"] == "", "Este animal ya no está en la protectora.")
	certeza, clinica := c.op("certeza", "certeza"), c.f("clinica")
	if certeza == "confirmado" {
		c.exige(clinica != "" && ag != 0, "Una enfermedad confirmada necesita la enfermedad y la clínica que la comunica.")
	}
	if ag != 0 {
		c.hay(c.Fila("SELECT id FROM agentes WHERE id=? AND especie IN(?,'ambas')", ag, x["especie"]), "esa enfermedad para esta especie")
	}
	c.exige(c.Int("SELECT count(*) FROM restricciones WHERE animal_id=? AND tipo='aislamiento' AND fin IS NULL AND agente_id IS ?", id, nulo(ag)) == 0, "Ya hay un aislamiento abierto por ese motivo.")
	r := c.inserta("restricciones", M{"animal_id": id, "tipo": "aislamiento", "agente_id": nulo(ag), "certeza": certeza, "medidas": c.req("medidas", "medidas"), "inicio": c.fechaPasada("inicio", "inicio"),
		"fin_prevista": nulo(c.fecha("fin_prevista", "revisión prevista")), "clinica": clinica, "consulta": nulo(c.fecha("consulta", "fecha de consulta")), "creado_por": c.u.ID})
	if x["estado"] != "aislamiento" {
		if x["estado"] == "reservado" {
			c.audita("aviso", "animales", id, "aislado estando reservado")
		} else {
			c.Exec("UPDATE animales SET estado='aislamiento' WHERE id=?", id)
		}
	}
	n := len(contactos(c.Q, r))
	c.audita("iniciar aislamiento", "animales", id, "%s: %s", etiqueta("certeza", certeza), c.Str("SELECT nombre FROM agentes WHERE id=?", ag))
	msg := "Aislamiento registrado."
	if n > 0 {
		msg += fmt.Sprintf(" Contactos que conviene vigilar: %d.", n)
	}
	c.ir(c.volver("#alojamiento"), msg+" Comprueba que está en un espacio adecuado.")
}

// altaSanitaria cierra una cuarentena o aislamiento. Siempre exige la indicación
// veterinaria documentada (RN-06); el paso del tiempo nunca da un alta.
func altaSanitaria(c *Ctx) {
	c.soloAutoriza()
	r := c.hay(c.Fila("SELECT * FROM restricciones WHERE id=? AND fin IS NULL", c.id()), "esa restricción abierta")
	id := entero(r["animal_id"])
	consulta := c.fechaPasada("consulta", "fecha de la consulta")
	c.exige(consulta >= r["inicio"].(string), "La consulta no puede ser anterior al inicio de la restricción.")
	clinica, notas := c.req("clinica", "clínica que indica el alta"), c.req("notas", "indicación del veterinario")
	c.Exec("UPDATE restricciones SET fin=?,fin_clinica=?,fin_consulta=?,fin_notas=?,fin_por=? WHERE id=?", hoy(), clinica, consulta, notas, c.u.ID, c.id())
	ev := c.inserta("eventos_salud", M{"animal_id": id, "tipo": "revision", "fecha": consulta, "origen": "veterinario", "clinica": clinica, "agente_id": nulo(r["agente_id"]),
		"descripcion": "Alta de " + texto(r["tipo"]) + ". " + notas, "creado": ahora(), "creado_por": c.u.ID})
	c.guardaAdjuntos("archivos", M{"clase": "informe", "animal_id": id, "evento_id": ev})
	q := restriccionesDe(c.Q, id)
	estado := "evaluacion"
	if q.aislado {
		estado = "aislamiento"
	} else if q.cuarentena {
		estado = "cuarentena"
	}
	c.Exec("UPDATE animales SET estado=? WHERE id=? AND estado IN('cuarentena','aislamiento')", estado, id)
	c.audita("dar alta sanitaria", "animales", id, "%s. %s, %s: %s", r["tipo"], clinica, fechaES(consulta), notas)
	c.ir(fmt.Sprintf("/animales/%d#alojamiento", id), "Alta registrada. Ahora está «"+etiqueta("estado", c.Str("SELECT estado FROM animales WHERE id=?", id))+"»")
}
