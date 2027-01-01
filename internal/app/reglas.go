package app

import (
	"fmt"
	"strings"
)

// Evaluacion es el resultado de comprobar un traslado. La aplicación no decide
// por el equipo: impide lo no permitido, avisa de lo dudoso y deja constancia.
type Evaluacion struct {
	Firmes     []string // no admiten excepción
	Sanitarios []string // excepción solo con autorización e indicación veterinaria
	Conducta   []string // excepción con autorización y motivo
	Avisos     []string // informan, no bloquean
}

func (e Evaluacion) Bloquea() bool { return len(e.Firmes)+len(e.Sanitarios)+len(e.Conducta) > 0 }
func (e Evaluacion) Salvable() bool {
	return len(e.Firmes) == 0 && len(e.Sanitarios)+len(e.Conducta) > 0
}

var (
	zonasObservacion = map[string]bool{"ingreso": true, "cuarentena": true, "aislamiento": true}
	zonasGrupo       = map[string]bool{"habitacion": true, "convivencia": true, "patio": true}
)

type restr struct {
	cuarentena bool
	aislado    bool
	agentes    string // ids de agentes de aislamiento, ordenados: "3,7"
	nombres    string
}

func restriccionesDe(q Q, animal any) restr {
	var r restr
	var ids, nom []string
	for _, f := range q.Filas(`SELECT r.tipo,coalesce(r.agente_id,0) ag,coalesce(a.nombre,'causa sin determinar') nombre FROM restricciones r
		LEFT JOIN agentes a ON a.id=r.agente_id WHERE r.animal_id=? AND r.fin IS NULL ORDER BY r.agente_id`, animal) {
		if f["tipo"] == "cuarentena" {
			r.cuarentena = true
			continue
		}
		r.aislado = true
		ids, nom = append(ids, texto(f["ag"])), append(nom, f["nombre"].(string))
	}
	r.agentes, r.nombres = strings.Join(ids, ","), strings.Join(nom, ", ")
	return r
}

func mismoGrupo(a, b M) bool {
	return a["grupo_origen"] != "" && strings.EqualFold(a["grupo_origen"].(string), b["grupo_origen"].(string))
}

// evaluarTraslado comprueba un destino para un animal (RF-013, RN-01 a RN-07).
// porIntroduccion indica que el paso llega autorizado desde una introducción progresiva.
func evaluarTraslado(q Q, animalID, espacioID, jaulaID int64, porIntroduccion bool) (ev Evaluacion) {
	firme := func(f string, x ...any) { ev.Firmes = append(ev.Firmes, fmt.Sprintf(f, x...)) }
	sanit := func(f string, x ...any) { ev.Sanitarios = append(ev.Sanitarios, fmt.Sprintf(f, x...)) }
	cond := func(f string, x ...any) { ev.Conducta = append(ev.Conducta, fmt.Sprintf(f, x...)) }
	aviso := func(f string, x ...any) { ev.Avisos = append(ev.Avisos, fmt.Sprintf(f, x...)) }

	a := q.Fila("SELECT * FROM animales WHERE id=?", animalID)
	e := q.Fila(`SELECT e.*,coalesce(g.codigo,'') ag_codigo,coalesce(g.nombre,'') ag_nombre FROM espacios e
		LEFT JOIN agentes g ON g.id=e.agente_id WHERE e.id=? AND e.activo=1`, espacioID)
	if a == nil || e == nil {
		firme("El animal o el espacio no existe.")
		return
	}
	if a["salida"] != "" {
		firme("%s ya no está en la protectora.", a["nombre"])
		return
	}
	tipo, especie := e["tipo"].(string), a["especie"].(string)

	// --- Bloqueos firmes: especie, estado del espacio y capacidad ---
	if e["especie"] != "ambas" && e["especie"] != especie {
		firme("Este espacio es solo para %s.", strings.ToLower(etiqueta("especieesp", e["especie"])))
	}
	if e["estado"] != "disponible" {
		firme("El espacio no está disponible: %s.", strings.ToLower(etiqueta("estadoesp", e["estado"])))
	}
	otros := q.Filas("SELECT * FROM animales WHERE espacio_id=? AND id<>? ORDER BY nombre", espacioID, animalID)
	for _, o := range otros {
		if o["especie"] != especie {
			firme("Ahora hay animales de la otra especie (%s). Perros y gatos no comparten alojamiento.", o["nombre"])
			break
		}
	}
	if int64(len(otros)) >= e["capacidad"].(int64) {
		firme("Capacidad completa: %d de %d plazas ocupadas.", len(otros), e["capacidad"])
	}
	hayJaulas := q.Int("SELECT count(*) FROM jaulas WHERE espacio_id=? AND activo=1", espacioID) > 0
	var juntos []M // los que tendrían contacto físico directo
	if jaulaID != 0 {
		j := q.Fila("SELECT * FROM jaulas WHERE id=? AND espacio_id=? AND activo=1", jaulaID, espacioID)
		if j == nil {
			firme("La jaula no pertenece a ese espacio.")
			return
		}
		for _, o := range otros {
			if igualID(o["jaula_id"], jaulaID) {
				juntos = append(juntos, o)
			}
		}
		if int64(len(juntos)) >= j["capacidad"].(int64) {
			firme("La jaula %s está completa.", j["codigo"])
		}
	} else {
		if hayJaulas && zonasObservacion[tipo] {
			firme("En esta zona hay que elegir una jaula concreta.")
		}
		for _, o := range otros {
			if o["jaula_id"] == "" {
				juntos = append(juntos, o)
			}
		}
	}

	// --- Reglas sanitarias ---
	mia := restriccionesDe(q, animalID)
	dedicado := entero(e["agente_id"])
	switch {
	case mia.aislado:
		if !(tipo == "aislamiento" || (dedicado != 0 && mia.agentes == texto(dedicado)) || (tipo == "acogida" && len(otros) == 0)) {
			sanit("%s tiene un aislamiento activo (%s) y este espacio no es de aislamiento.", a["nombre"], mia.nombres)
		}
	case mia.cuarentena:
		if !(zonasObservacion[tipo] || (tipo == "acogida" && len(otros) == 0)) {
			sanit("%s sigue en cuarentena, sin alta. Solo puede estar en recepción, cuarentena o aislamiento.", a["nombre"])
		}
	case tipo == "aislamiento":
		aviso("%s no tiene ningún aislamiento registrado y va a una zona de aislamiento.", a["nombre"])
	}
	if dedicado != 0 {
		apto := false
		switch e["ag_codigo"] {
		case "FELV":
			apto = a["felv"] == "positivo"
		case "FIV":
			apto = a["fiv"] == "positivo"
		default:
			apto = mia.agentes == texto(dedicado)
		}
		if !apto {
			sanit("Este espacio está reservado a casos de %s.", e["ag_nombre"])
		}
	}
	for _, o := range otros {
		suya := restriccionesDe(q, o["id"])
		if suya.aislado && suya.agentes != mia.agentes && !contiene(juntos, o) {
			aviso("En la misma sala está %s, con aislamiento por %s. Extrema la higiene entre jaulas.", o["nombre"], suya.nombres)
		}
	}
	for _, o := range juntos {
		suya := restriccionesDe(q, o["id"])
		if (suya.aislado || mia.aislado) && (suya.agentes != mia.agentes || strings.HasPrefix(mia.agentes, "0")) {
			quien, por := o["nombre"], suya.nombres
			if !suya.aislado {
				quien, por = a["nombre"], mia.nombres
			}
			sanit("Compartiría alojamiento con %s, y %s está en aislamiento por %s.", o["nombre"], quien, por)
		}
		if (suya.cuarentena || mia.cuarentena) && !mismoGrupo(a, o) {
			sanit("Compartiría alojamiento con %s durante la cuarentena y no llegaron juntos.", o["nombre"])
		}
		if especie == "gato" {
			mf, sf := a["felv"], o["felv"]
			switch {
			case (mf == "positivo") != (sf == "positivo"):
				sanit("FeLV: no se puede mezclar un gato positivo con otro negativo o sin test (%s y %s).", a["nombre"], o["nombre"])
			case zonasGrupo[tipo] && mf != "positivo" && mf != "negativo" && q.Ajuste("felv_obligatorio") == "1":
				sanit("%s no tiene resultado de FeLV. Hace falta antes de entrar en un grupo.", a["nombre"])
			case zonasGrupo[tipo] && mf == "negativo" && sf != "negativo":
				aviso("%s, que ya está en el grupo, no tiene resultado de FeLV.", o["nombre"])
			}
			if (a["fiv"] == "positivo") != (o["fiv"] == "positivo") {
				aviso("FIV: %s y %s tienen distinto estado. El riesgo son las mordeduras; valora si el grupo es estable.", a["nombre"], o["nombre"])
			}
		}
	}

	// --- Conducta y convivencia ---
	if len(juntos) > 0 {
		todosOrigen := true
		for _, o := range juntos {
			todosOrigen = todosOrigen && mismoGrupo(a, o)
			x, y := min(animalID, entero(o["id"])), max(animalID, entero(o["id"]))
			if r := q.Fila("SELECT * FROM relaciones WHERE animal_a=? AND animal_b=? AND valor='incompatible'", x, y); r != nil {
				cond("%s y %s no pueden convivir: %s", a["nombre"], o["nombre"], r["motivo"])
			}
		}
		if !todosOrigen {
			ambito := especie + "s"
			revisa := func(x M) {
				v := conductaActual(q, x["id"], ambito)
				switch v {
				case "incompatible":
					cond("%s está registrado como incompatible con otros %s.", x["nombre"], ambito)
				case "desconocida":
					aviso("No se ha evaluado a %s con otros %s. Desconocido no equivale a compatible.", x["nombre"], ambito)
				case "condiciones", "gradual":
					aviso("%s: %s con otros %s.", x["nombre"], strings.ToLower(etiqueta("compat", v)), ambito)
				}
			}
			revisa(a)
			for _, o := range juntos {
				revisa(o)
			}
			if zonasGrupo[tipo] && !porIntroduccion && !entero1(q.Int("SELECT count(*) FROM introducciones WHERE animal_id=? AND espacio_id=? AND estado='integrado'", animalID, espacioID)) {
				cond("Ya hay animales alojados: hace falta una introducción progresiva completada antes de la convivencia.")
			}
		}
	}

	// --- Avisos generales ---
	if zonasGrupo[tipo] && a["vacunacion"] != "completa" && a["vacunacion"] != "no_aplica" {
		aviso("Vacunación %s.", strings.ToLower(etiqueta("vacunacion", a["vacunacion"])))
	}
	if m := edadMeses(a["nacimiento"].(string)); m >= 0 && (m < 6 || m >= 120) {
		aviso("Edad vulnerable: %s.", strings.ToLower(edad(a["nacimiento"])))
	}
	if n := len(pruebasPendientes(q, animalID)); n > 0 {
		aviso("Tiene pruebas pendientes de resultado: %d.", n)
	}
	for _, x := range exposiciones(q, animalID) {
		aviso("Posible exposición: coincidió con %s (%s).", x["nombre"], x["agente"])
	}
	return
}

func igualID(v any, id int64) bool { return entero(v) == id && v != "" }
func entero1(n int64) bool         { return n > 0 }
func contiene(l []M, x M) bool {
	for _, o := range l {
		if o["id"] == x["id"] {
			return true
		}
	}
	return false
}

// conductaActual es la última evaluación de un ámbito; sin evaluar = "desconocida".
func conductaActual(q Q, animal any, ambito string) string {
	if v := q.Str("SELECT valor FROM conducta WHERE animal_id=? AND ambito=? ORDER BY fecha DESC,id DESC LIMIT 1", animal, ambito); v != "" {
		return v
	}
	return "desconocida"
}

func pruebasPendientes(q Q, animal any) []M {
	return q.Filas(`SELECT e.* FROM eventos_salud e WHERE e.animal_id=? AND e.tipo='prueba' AND e.resultado='pendiente'
		AND NOT EXISTS(SELECT 1 FROM eventos_salud s WHERE s.corrige_id=e.id) ORDER BY e.fecha`, animal)
}

const coincidencia = `FROM restricciones r JOIN estancias s ON s.animal_id=r.animal_id
	JOIN estancias o ON o.espacio_id=s.espacio_id AND o.animal_id<>r.animal_id
	 AND o.desde<coalesce(s.hasta,'9999') AND s.desde<coalesce(o.hasta,'9999')
	 AND min(coalesce(o.hasta,'9999'),coalesce(s.hasta,'9999'))>=date(r.inicio,'-'||(SELECT valor FROM ajustes WHERE clave='dias_contactos')||' days')
	 AND max(o.desde,s.desde)<=coalesce(r.fin||' 23:59','9999')
	LEFT JOIN agentes g ON g.id=r.agente_id`

// contactos son los animales que compartieron espacio con un caso aislado (RF-012, CU-02).
func contactos(q Q, restriccion any) []M {
	return q.Filas(`SELECT DISTINCT a.id,a.nombre,a.estado,e.codigo espacio,e.nombre espacio_nombre `+coincidencia+`
		JOIN animales a ON a.id=o.animal_id JOIN espacios e ON e.id=o.espacio_id WHERE r.id=? ORDER BY a.nombre`, restriccion)
}

// exposiciones son los casos aún aislados con los que coincidió un animal.
func exposiciones(q Q, animal any) []M {
	return q.Filas(`SELECT DISTINCT c.id,c.nombre,coalesce(g.nombre,'causa sin determinar') agente `+coincidencia+`
		JOIN animales c ON c.id=r.animal_id WHERE o.animal_id=? AND r.tipo='aislamiento' AND r.fin IS NULL
		AND NOT EXISTS(SELECT 1 FROM restricciones p WHERE p.animal_id=o.animal_id AND p.tipo='aislamiento' AND p.fin IS NULL AND p.agente_id IS r.agente_id)
		ORDER BY c.nombre`, animal)
}

// trasladar cierra la estancia actual y abre la nueva. Quien llama ya ha evaluado las reglas.
func (c *Ctx) trasladar(animalID, espacioID, jaulaID int64, motivo, obs, excepcion, hasta string) {
	ant := c.Fila("SELECT id FROM estancias WHERE animal_id=? AND hasta IS NULL", animalID)
	var antID any
	if ant != nil {
		antID = ant["id"]
		c.Exec("UPDATE estancias SET hasta=? WHERE id=?", ahora(), antID)
	}
	c.inserta("estancias", M{"animal_id": animalID, "espacio_id": espacioID, "jaula_id": nulo(jaulaID), "anterior_id": antID, "desde": ahora(),
		"motivo": motivo, "observaciones": obs, "usuario_id": c.u.ID, "excepcion": excepcion, "excepcion_hasta": nulo(hasta)})
	c.Exec("UPDATE animales SET espacio_id=?,jaula_id=? WHERE id=?", espacioID, nulo(jaulaID), animalID)
	det := motivo
	if excepcion != "" {
		det += ". EXCEPCIÓN hasta " + fechaES(hasta) + ": " + excepcion
	}
	c.audita("trasladar", "animales", animalID, "a %s. %s", c.Str("SELECT codigo FROM espacios WHERE id=?", espacioID), det)
}

func (c *Ctx) desalojar(animalID int64) {
	c.Exec("UPDATE estancias SET hasta=? WHERE animal_id=? AND hasta IS NULL", ahora(), animalID)
	c.Exec("UPDATE animales SET espacio_id=NULL,jaula_id=NULL WHERE id=?", animalID)
	for _, i := range c.Filas("SELECT id,fase FROM introducciones WHERE animal_id=? AND estado='en_curso'", animalID) {
		c.Exec("UPDATE introducciones SET estado='retirado' WHERE id=?", i["id"])
		c.inserta("introduccion_pasos", M{"introduccion_id": i["id"], "fecha": ahora(), "fase": i["fase"], "accion": "Retirada", "observaciones": "El animal deja la protectora.", "usuario_id": c.u.ID})
	}
}
