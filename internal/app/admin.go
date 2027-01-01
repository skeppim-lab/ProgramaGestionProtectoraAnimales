package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func (a *App) rutasAdmin() {
	a.ruta("GET /usuarios", admin, func(c *Ctx) {
		c.pinta("usuarios", "Usuarios", M{"Filas": c.Filas("SELECT * FROM usuarios ORDER BY activo DESC,nombre")})
	})
	a.ruta("POST /usuarios", admin, func(c *Ctx) {
		id := c.creaUsuario(c.op("rol", "rol"), c.marca("autoriza"))
		c.audita("crear", "usuarios", id, "%s, %s", c.f("usuario"), c.f("rol"))
		c.ir("/usuarios", "Usuario creado")
	})
	a.ruta("POST /usuarios/{id}", admin, func(c *Ctx) {
		u := c.hay(c.Fila("SELECT * FROM usuarios WHERE id=?", c.id()), "ese usuario")
		v := M{"nombre": c.req("nombre", "nombre"), "rol": c.op("rol", "rol"), "autoriza": c.marca("autoriza"), "activo": c.marca("activo")}
		if c.id() == c.u.ID {
			c.exige(v["rol"] == "admin" && v["activo"] == int64(1), "No puedes quitarte a ti mismo el acceso de administrador.")
		}
		c.actualiza("usuarios", c.id(), u, v)
		if c.r.FormValue("clave") != "" {
			c.Exec("UPDATE usuarios SET clave=? WHERE id=?", c.cifraClave(), c.id())
			c.audita("cambiar contraseña", "usuarios", c.id(), "por un administrador")
		}
		if c.r.FormValue("clave") != "" || v["activo"] == int64(0) {
			c.Exec("DELETE FROM sesiones WHERE usuario_id=? AND usuario_id<>?", c.id(), c.u.ID)
		}
		c.ir("/usuarios", "Usuario guardado")
	})
	a.ruta("GET /auditoria", admin, func(c *Ctx) {
		q := strings.TrimSpace(c.r.URL.Query().Get("q"))
		p := "%" + escapaLike(q) + "%"
		c.pinta("auditoria", "Auditoría", M{"Q": q, "Filas": c.Filas(`SELECT * FROM auditoria WHERE usuario LIKE ? ESCAPE '\' OR accion LIKE ? ESCAPE '\' OR entidad LIKE ? ESCAPE '\' OR detalle LIKE ? ESCAPE '\' ORDER BY id DESC LIMIT 300`, p, p, p, p)})
	})
	a.ruta("GET /protocolos", todos, func(c *Ctx) { c.pinta("protocolos", "Protocolos sanitarios", M{"Filas": c.agentes()}) })
	a.ruta("POST /protocolos/{id}", admin, func(c *Ctx) {
		g := c.hay(c.Fila("SELECT * FROM agentes WHERE id=?", c.id()), "ese protocolo")
		c.actualiza("agentes", c.id(), g, M{"transmision": c.req("transmision", "transmisión"), "regla": c.req("regla", "regla"), "alcance": c.op("alcance", "alcance"),
			"aprobado_por": c.req("aprobado_por", "veterinario o clínica que lo aprueba"), "vigente_desde": c.fechaReq("vigente_desde", "vigencia"), "version": entero(g["version"]) + 1})
		c.ir("/protocolos", "Protocolo actualizado a la versión "+texto(entero(g["version"])+1))
	})
	a.ruta("GET /ajustes", admin, func(c *Ctx) {
		v := M{}
		for _, f := range c.Filas("SELECT * FROM ajustes") {
			v[f["clave"].(string)] = f["valor"]
		}
		c.pinta("ajustes", "Ajustes y copias", M{"V": v, "Copias": c.Filas("SELECT * FROM copias ORDER BY id DESC LIMIT 40"), "Local": c.a.destinoCopias(c.Q)})
	})
	a.ruta("POST /ajustes", admin, guardarAjustes)
	// La copia no puede ir dentro de una transacción, así que se lanza aparte y la página muestra el resultado.
	a.ruta("POST /copias", admin, func(c *Ctx) {
		c.audita("solicitar copia", "copias", 0, "")
		go c.a.hacerCopia("manual")
		c.ir("/ajustes#copias", "Copia en marcha. Actualiza la página en unos segundos para ver el resultado.")
	})
}

var reHora = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

func guardarAjustes(c *Ctx) {
	v := M{"nombre": c.req("nombre", "nombre"), "felv_obligatorio": c.marca("felv_obligatorio"), "copia_hora": c.f("copia_hora")}
	c.exige(reHora.MatchString(c.f("copia_hora")), "La hora de la copia no es válida.")
	for k, r := range map[string][2]int64{"dias_observacion": {1, 180}, "dias_contactos": {0, 180}, "dias_reflexion": {1, 90}, "dias_censo": {1, 90}, "minutos_inactividad": {5, 480}, "copia_conservar": {3, 365}} {
		n := c.num(k)
		c.exige(n >= r[0] && n <= r[1], "«%s» debe estar entre %d y %d.", strings.ReplaceAll(k, "_", " "), r[0], r[1])
		v[k] = n
	}
	destino := c.f("copia_destino")
	if destino != "" {
		c.exige(filepath.IsAbs(destino), `Escribe la ruta completa de la carpeta, por ejemplo E:\Copias o \\OTRO-PC\Copias.`)
		datos, _ := filepath.Abs(c.a.dir)
		rel, err := filepath.Rel(datos, destino)
		c.exige(err != nil || strings.HasPrefix(rel, ".."), "La carpeta de copias no puede estar dentro de la carpeta de datos.")
		i, err := os.Stat(destino)
		c.exige(err == nil && i.IsDir(), "El servidor no puede abrir esa carpeta. Comprueba que existe y que tiene permiso.")
	}
	v["copia_destino"] = destino
	antes := M{}
	for k, n := range v {
		antes[k] = c.Ajuste(k)
		c.Exec("UPDATE ajustes SET valor=? WHERE clave=?", fmt.Sprint(n), k)
	}
	c.audita("modificar", "ajustes", 0, "%s", cambios(antes, v))
	c.ir("/ajustes", "Ajustes guardados")
}
