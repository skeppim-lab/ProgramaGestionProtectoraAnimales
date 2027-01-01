package app

import (
	"fmt"
	"sort"
	"time"
)

// panel reúne todo lo que requiere atención. Cada aviso lleva a donde se resuelve.
func panel(c *Ctx) {
	h, semana := hoy(), sumaDias(hoy(), 7)
	criticos, tareas := []M{}, []M{}
	critico := func(t, det, url string) { criticos = append(criticos, M{"t": t, "det": det, "url": url}) }
	tarea := func(f any, t, det, url string, hecho any) {
		tareas = append(tareas, M{"f": f, "t": t, "det": det, "url": url, "hecho": hecho})
	}
	an := func(id any) string { return fmt.Sprintf("/animales/%v", id) }

	for _, x := range noAptos(c.Q) {
		critico(x["nombre"].(string)+" está en un espacio no apto", "Tiene "+texto(x["tipo"])+" abierta o activa y está en "+texto(x["codigo"])+".", an(x["id"])+"#alojamiento")
	}
	for _, x := range c.Filas("SELECT id,nombre FROM animales WHERE salida IS NULL AND espacio_id IS NULL") {
		critico(x["nombre"].(string)+" no tiene ubicación", "Asígnale un espacio.", an(x["id"])+"#alojamiento")
	}
	for _, x := range c.Filas(`SELECT e.id,e.codigo,e.capacidad,count(*) n FROM espacios e JOIN animales a ON a.espacio_id=e.id GROUP BY e.id HAVING n>e.capacidad`) {
		critico("Sobreocupación en "+x["codigo"].(string), fmt.Sprintf("%d animales para %d plazas.", x["n"], x["capacidad"]), fmt.Sprintf("/espacios/%v", x["id"]))
	}
	for _, x := range c.Filas(`SELECT a.id,a.nombre,s.excepcion_hasta FROM estancias s JOIN animales a ON a.id=s.animal_id WHERE s.hasta IS NULL AND s.excepcion<>'' AND s.excepcion_hasta<?`, h) {
		critico("Excepción de alojamiento caducada: "+x["nombre"].(string), "Terminaba el "+fechaES(x["excepcion_hasta"])+".", an(x["id"])+"#alojamiento")
	}
	if c.u.Admin {
		u := c.Fila("SELECT * FROM copias ORDER BY id DESC LIMIT 1")
		buena := c.Str("SELECT max(fecha) FROM copias WHERE ok=1")
		switch {
		case u != nil && entero(u["ok"]) == 0:
			critico("La última copia de seguridad ha fallado", texto(u["error"]), "/ajustes#copias")
		case buena != "" && buena < time.Now().Add(-48*time.Hour).Format(fSesion):
			critico("Hace más de dos días que no hay copia de seguridad", "Última: "+fechaES(buena)+".", "/ajustes#copias")
		}
		if c.Ajuste("copia_destino") == "" {
			critico("Las copias se guardan en este mismo ordenador", "Elige una carpeta en otro equipo o disco para estar a salvo de una avería.", "/ajustes#copias")
		}
	}

	for _, x := range c.Filas(`SELECT e.id,e.tipo,e.producto,e.proxima,a.id animal,a.nombre FROM eventos_salud e JOIN animales a ON a.id=e.animal_id WHERE e.proxima<=? AND e.proxima_hecha IS NULL AND a.salida IS NULL
		AND NOT EXISTS(SELECT 1 FROM eventos_salud s WHERE s.corrige_id=e.id)`, semana) {
		tarea(x["proxima"], etiqueta("evento", x["tipo"])+": "+texto(x["nombre"]), texto(x["producto"]), an(x["animal"])+"#salud", x["id"])
	}
	for _, x := range c.Filas(`SELECT e.hasta,e.producto,a.id animal,a.nombre FROM eventos_salud e JOIN animales a ON a.id=e.animal_id WHERE e.tipo='tratamiento' AND e.hasta BETWEEN ? AND ? AND a.salida IS NULL
		AND NOT EXISTS(SELECT 1 FROM eventos_salud s WHERE s.corrige_id=e.id)`, h, semana) {
		tarea(x["hasta"], "Termina el tratamiento de "+texto(x["nombre"]), texto(x["producto"]), an(x["animal"])+"#salud", "")
	}
	for _, x := range c.Filas(`SELECT r.tipo,r.fin_prevista,a.id,a.nombre FROM restricciones r JOIN animales a ON a.id=r.animal_id WHERE r.fin IS NULL AND r.fin_prevista<=? AND a.salida IS NULL`, semana) {
		t := "Revisar cuarentena de "
		if x["tipo"] == "aislamiento" {
			t = "Revisar aislamiento de "
		}
		tarea(x["fin_prevista"], t+texto(x["nombre"]), "El alta la indica el veterinario.", an(x["id"])+"#alojamiento", "")
	}
	for _, x := range c.Filas(`SELECT d.*,a.nombre FROM adopciones d JOIN animales a ON a.id=d.animal_id WHERE d.estado='abierta'`) {
		url := fmt.Sprintf("/adopciones/%v", x["id"])
		if p := texto(x["visita1_prevista"]); x["visita1"] == "" && p != "" && p <= semana {
			tarea(p, "Primera visita a "+texto(x["nombre"]), "No se entrega el animal.", url, "")
		}
		if p := texto(x["visita2_prevista"]); x["visita1"] != "" && p != "" && p <= semana {
			tarea(p, "Segunda cita para "+texto(x["nombre"]), "Firma y entrega.", url, "")
		}
	}
	// Titularidad: aviso desde el día 15 y crítico al vencer el plazo.
	for _, x := range c.Filas(`SELECT d.id,d.chip_limite,d.aiac,d.censo,a.nombre FROM adopciones d JOIN animales a ON a.id=d.animal_id WHERE d.estado IN('formalizada','completada') AND (d.aiac IS NULL OR d.censo IS NULL)`) {
		falta := "AIAC y censo municipal / ANICOM"
		if x["aiac"] != "" {
			falta = "Censo municipal / ANICOM"
		} else if x["censo"] != "" {
			falta = "AIAC"
		}
		lim, url := texto(x["chip_limite"]), fmt.Sprintf("/adopciones/%v#tramites", x["id"])
		if lim < h {
			critico("Cambio de titularidad vencido: "+texto(x["nombre"]), "Falta: "+falta+". Vencía el "+fechaES(lim)+".", url)
		} else if lim <= sumaDias(h, 15) {
			tarea(lim, "Cambio de titularidad de "+texto(x["nombre"]), "Falta: "+falta, url, "")
		}
	}
	for _, x := range c.Filas(`SELECT s.numero,s.prevista,d.id,a.nombre FROM seguimientos s JOIN adopciones d ON d.id=s.adopcion_id JOIN animales a ON a.id=d.animal_id WHERE d.estado='formalizada' AND s.hecho IS NULL AND s.prevista<=?`, sumaDias(h, 14)) {
		tarea(x["prevista"], fmt.Sprintf("Seguimiento %d de %s", x["numero"], x["nombre"]), "Por WhatsApp, fuera de la aplicación.", fmt.Sprintf("/adopciones/%v#seguimientos", x["id"]), "")
	}
	for _, x := range c.Filas(`SELECT p.id,p.nombre,min(l.caducidad) caducidad FROM lotes l JOIN productos p ON p.id=l.producto_id WHERE l.restante>0 AND l.caducidad<=? GROUP BY p.id`, sumaDias(h, 30)) {
		tarea(x["caducidad"], "Caduca: "+texto(x["nombre"]), "Úsalo primero o retíralo.", fmt.Sprintf("/productos/%v", x["id"]), "")
	}
	sort.SliceStable(tareas, func(i, j int) bool { return texto(tareas[i]["f"]) < texto(tareas[j]["f"]) })
	bajos := []M{}
	for _, p := range existencias(c.Q) {
		if p["bajo"].(bool) {
			bajos = append(bajos, p)
		}
	}
	c.pinta("panel", "Hoy", M{"Criticos": criticos, "Tareas": tareas, "Bajos": bajos, "Ocupacion": ocupacion(c.Q),
		"Limpieza": c.Filas("SELECT id,codigo,nombre,estado FROM espacios WHERE activo=1 AND estado<>'disponible' ORDER BY codigo"),
		"Intros":   c.Filas("SELECT i.id,i.fase,a.nombre,e.codigo FROM introducciones i JOIN animales a ON a.id=i.animal_id JOIN espacios e ON e.id=i.espacio_id WHERE i.estado='en_curso' ORDER BY a.nombre"),
		"Estados":  c.Filas("SELECT especie,estado,count(*) n FROM animales WHERE salida IS NULL GROUP BY especie,estado ORDER BY especie,n DESC")})
}
