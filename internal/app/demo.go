package app

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Demo crea una protectora ficticia para aprender a usar la aplicación.
// Se niega a escribir sobre una carpeta que ya tenga contenido.
func Demo(dir string) (clave string, err error) {
	if l, e := os.ReadDir(dir); e == nil && len(l) > 0 {
		return "", errors.New("la carpeta de datos no está vacía; usa otra, por ejemplo -datos datos-demo")
	}
	a, err := Nueva(dir, false)
	if err != nil {
		return "", err
	}
	defer a.Cerrar()
	tx, err := a.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("datos de ejemplo: %v", p)
		}
	}()
	clave = strings.ToLower(rand.Text()[:12])
	h, err := bcrypt.GenerateFromPassword([]byte(clave), 11)
	if err != nil {
		return "", err
	}
	c := &Ctx{Q: Q{tx}, a: a, u: Usuario{ID: 1, Nombre: "Administración"}}
	d := func(n int) string { return time.Now().AddDate(0, 0, n).Format(fFecha) }
	c.inserta("usuarios", M{"usuario": "admin", "nombre": "Administración", "clave": string(h), "rol": "admin", "autoriza": 1, "creado": ahora()})
	c.inserta("usuarios", M{"usuario": "cuidador", "nombre": "Cuidador de prueba", "clave": string(h), "rol": "cuidador", "creado": ahora()})
	c.Exec("UPDATE ajustes SET valor='Protectora de ejemplo' WHERE clave='nombre'")
	felv := c.Int("SELECT id FROM agentes WHERE codigo='FELV'")
	esp := map[string]int64{}
	for _, e := range []struct {
		cod, nom, tipo, especie string
		cap, x, y, w, h, jaulas int
		agente                  int64
	}{
		{"G-ING", "Recepción de gatos", "ingreso", "gato", 8, 0, 0, 5, 3, 8, 0},
		{"G-AIS", "Aislamiento de gatos", "aislamiento", "gato", 4, 5, 0, 4, 3, 4, 0},
		{"G-FELV", "Gatos FeLV", "convivencia", "gato", 5, 9, 0, 3, 3, 0, felv},
		{"G-1", "Sala azul", "convivencia", "gato", 8, 0, 3, 4, 2, 0, 0},
		{"G-2", "Sala verde", "convivencia", "gato", 8, 4, 3, 4, 2, 0, 0},
		{"G-PAT", "Patio de gatos", "patio", "gato", 10, 8, 3, 4, 2, 0, 0},
		{"P-CUA", "Cuarentena de perros", "cuarentena", "perro", 5, 0, 5, 5, 3, 5, 0},
		{"P-AIS", "Aislamiento de perros", "aislamiento", "perro", 2, 5, 5, 3, 3, 2, 0},
		{"P-1", "Habitación de perros 1", "habitacion", "perro", 3, 8, 5, 2, 3, 0, 0},
		{"P-2", "Habitación de perros 2", "habitacion", "perro", 3, 10, 5, 2, 3, 0, 0},
		{"P-PAT", "Patio de perros", "patio", "perro", 8, 0, 8, 8, 2, 0, 0},
		{"AC-1", "Casa de acogida 1", "acogida", "ambas", 2, 8, 8, 4, 2, 0, 0},
	} {
		id := c.inserta("espacios", M{"codigo": e.cod, "nombre": e.nom, "tipo": e.tipo, "especie": e.especie, "capacidad": e.cap, "x": e.x, "y": e.y, "ancho": e.w, "alto": e.h, "agente_id": nulo(e.agente)})
		esp[e.cod] = id
		for j := 1; j <= e.jaulas; j++ {
			c.inserta("jaulas", M{"espacio_id": id, "codigo": fmt.Sprintf("J%02d", j)})
		}
	}
	for _, x := range []struct {
		nom, especie, sexo, raza, color, tam, estado, espacio, felv, vac, chip string
		jaula, meses, dias                                                     int
	}{
		{"Nube", "gato", "hembra", "Común europea", "Blanca y gris", "pequeno", "cuarentena", "G-ING", "pendiente", "pendiente", "", 1, 14, 6},
		{"Tigre", "gato", "macho", "Común europeo", "Atigrado", "mediano", "cuarentena", "G-ING", "negativo", "incompleta", "", 3, 30, 25},
		{"Canela", "gato", "hembra", "Común europea", "Naranja", "pequeno", "disponible", "G-1", "negativo", "completa", "941000000000011", 0, 26, 120},
		{"Simba", "gato", "macho", "Persa", "Crema", "mediano", "disponible", "G-1", "negativo", "completa", "941000000000012", 0, 50, 90},
		{"Luna", "gato", "hembra", "Siamesa", "Seal point", "pequeno", "evaluacion", "G-FELV", "positivo", "completa", "941000000000013", 0, 62, 200},
		{"Milo", "gato", "macho", "Común europeo", "Negro", "mediano", "aislamiento", "G-AIS", "negativo", "incompleta", "", 1, 8, 15},
		{"Bruno", "perro", "macho", "Mestizo de labrador", "Chocolate", "grande", "disponible", "P-1", "desconocido", "completa", "941000000000021", 0, 48, 75},
		{"Kira", "perro", "hembra", "Mestiza de podenco", "Canela y blanca", "mediano", "evaluacion", "P-2", "desconocido", "completa", "941000000000022", 0, 20, 40},
		{"Rocky", "perro", "macho", "Mestizo", "Negro y fuego", "mediano", "cuarentena", "P-CUA", "desconocido", "pendiente", "", 2, 84, 3},
	} {
		id := c.inserta("animales", M{"especie": x.especie, "nombre": x.nom, "sexo": x.sexo, "raza": x.raza, "color": x.color, "tamano": x.tam, "estado": x.estado, "felv": x.felv, "vacunacion": x.vac,
			"chip": nulo(x.chip), "nacimiento": time.Now().AddDate(0, -x.meses, 0).Format(fFecha), "ingreso": d(-x.dias), "procedencia": "Rescate en la calle", "municipio": "Barcelona", "creado": ahora(), "creado_por": 1,
			"relato": "Caso ficticio de ejemplo.", "descripcion": "Ficha de ejemplo para conocer la aplicación."})
		var j int64
		if x.jaula > 0 {
			j = c.Int("SELECT id FROM jaulas WHERE espacio_id=? AND codigo=?", esp[x.espacio], fmt.Sprintf("J%02d", x.jaula))
		}
		c.trasladar(id, esp[x.espacio], j, "Ingreso", "", "", "")
		c.Exec("UPDATE estancias SET desde=? WHERE animal_id=?", d(-x.dias)+" 10:00", id)
		if x.estado == "cuarentena" {
			c.abreCuarentena(id, d(-x.dias))
		}
		if x.estado == "aislamiento" {
			c.inserta("restricciones", M{"animal_id": id, "tipo": "aislamiento", "agente_id": c.Int("SELECT id FROM agentes WHERE codigo='RESPFEL'"), "certeza": "confirmado", "medidas": "Utensilios y ropa propios. Atender en último lugar.",
				"inicio": d(-4), "fin_prevista": d(5), "clinica": "Clínica de ejemplo", "consulta": d(-4), "creado_por": 1})
		}
		if x.felv != "desconocido" {
			c.inserta("eventos_salud", M{"animal_id": id, "tipo": "prueba", "fecha": d(-x.dias + 1), "origen": "veterinario", "clinica": "Clínica de ejemplo", "descripcion": "Test de FeLV", "agente_id": felv, "resultado": x.felv, "creado": ahora(), "creado_por": 1})
		}
		if x.vac != "completa" {
			c.inserta("eventos_salud", M{"animal_id": id, "tipo": "vacuna", "fecha": d(-x.dias + 1), "origen": "veterinario", "clinica": "Clínica de ejemplo", "descripcion": "Primera dosis", "producto": "Polivalente", "proxima": d(3), "creado": ahora(), "creado_por": 1})
		}
		if x.estado == "disponible" {
			c.inserta("conducta", M{"animal_id": id, "fecha": ahora(), "ambito": x.especie + "s", "valor": "compatible", "confianza": "alta", "usuario_id": 1})
			c.inserta("conducta", M{"animal_id": id, "fecha": ahora(), "ambito": "menores", "valor": "condiciones", "confianza": "media", "notas": "Con supervisión.", "usuario_id": 1})
		}
	}
	for _, p := range []struct {
		nom, cat, especie, uni string
		minimo, cant           float64
		coste, cad             int
		origen                 string
	}{
		{"Pienso de gato adulto", "alimentacion", "gato", "kg", 20, 32, 9600, 200, "compra"}, {"Pienso de perro adulto", "alimentacion", "perro", "kg", 30, 12, 3000, 150, "donacion"},
		{"Arena aglomerante", "higiene", "gato", "kg", 40, 60, 4200, 0, "compra"}, {"Desinfectante virucida", "limpieza", "ambas", "l", 5, 8, 7200, 400, "compra"},
		{"Antiparasitario externo", "veterinaria", "ambas", "uds", 10, 14, 11200, 20, "compra"}, {"Mantas", "accesorios", "ambas", "uds", 0, 25, 0, 0, "donacion"},
	} {
		id := c.inserta("productos", M{"nombre": p.nom, "categoria": p.cat, "especie": p.especie, "unidad": p.uni, "minimo": p.minimo, "ubicacion": "Almacén"})
		var cad any
		if p.cad > 0 {
			cad = d(p.cad)
		}
		l := c.inserta("lotes", M{"producto_id": id, "origen": p.origen, "fecha": hoy(), "cantidad": p.cant, "restante": p.cant, "coste_cent": p.coste, "caducidad": cad, "usuario_id": 1})
		if p.origen == "compra" {
			c.inserta("apuntes", M{"tipo": "gasto", "fecha": hoy(), "importe_cent": p.coste, "categoria": p.cat, "concepto": "Compra: " + p.nom, "medio": "tarjeta", "justificante": fmt.Sprintf("EJ-%03d", id), "lote_id": l, "creado": ahora(), "usuario_id": 1})
		}
	}
	c.inserta("apuntes", M{"tipo": "ingreso", "fecha": hoy(), "importe_cent": 45000, "categoria": "donacion", "concepto": "Donaciones de la hucha", "medio": "efectivo", "creado": ahora(), "usuario_id": 1})
	return clave, tx.Commit()
}
