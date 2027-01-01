package app

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	galleta        = "protectora"
	maxIntentos    = 5
	bloqueoIntento = 5 * time.Minute
	fSesion        = "2006-01-02 15:04:05"
)

type intento struct {
	n     int
	hasta time.Time
}

func (a *App) rutasAcceso() {
	a.ruta("GET /entrar", publica, func(c *Ctx) {
		if c.Int("SELECT count(*) FROM usuarios") == 0 {
			http.Redirect(c.w, c.r, "/primer-uso", http.StatusSeeOther)
			return
		}
		c.pintaEn("suelta", "entrar", "Entrar", nil)
	})
	a.ruta("POST /entrar", publica, entrar)
	a.ruta("GET /primer-uso", publica, func(c *Ctx) {
		c.primerUso()
		c.pintaEn("suelta", "primer_uso", "Primer uso", nil)
	})
	a.ruta("POST /primer-uso", publica, func(c *Ctx) {
		c.primerUso()
		c.u = Usuario{Nombre: "instalación"}
		id := c.creaUsuario("admin", 1)
		c.Exec("UPDATE ajustes SET valor=? WHERE clave='nombre'", c.req("entidad", "nombre de la protectora"))
		c.audita("crear", "usuarios", id, "primer administrador")
		c.ir("/entrar", "Administrador creado. Ya puedes entrar.")
	})
	a.ruta("POST /salir", todos, func(c *Ctx) {
		if k, err := c.r.Cookie(galleta); err == nil {
			c.Exec("DELETE FROM sesiones WHERE token_hash=?", huella(k.Value))
		}
		http.SetCookie(c.w, &http.Cookie{Name: galleta, Path: "/", MaxAge: -1})
		c.ir("/entrar", "")
	})
	a.ruta("GET /mi-clave", todos, func(c *Ctx) { c.pinta("mi_clave", "Cambiar mi contraseña", nil) })
	a.ruta("POST /mi-clave", todos, func(c *Ctx) {
		actual := c.Str("SELECT clave FROM usuarios WHERE id=?", c.u.ID)
		c.exige(bcrypt.CompareHashAndPassword([]byte(actual), []byte(c.r.FormValue("actual"))) == nil, "La contraseña actual no es correcta.")
		c.Exec("UPDATE usuarios SET clave=? WHERE id=?", c.cifraClave(), c.u.ID)
		c.Exec("DELETE FROM sesiones WHERE usuario_id=?", c.u.ID)
		c.audita("cambiar contraseña", "usuarios", c.u.ID, "")
		c.ir("/entrar", "Contraseña cambiada. Entra de nuevo.")
	})
}

// primerUso solo se permite sin usuarios y desde el propio servidor, para que
// nadie de la red pueda adelantarse a crear el administrador.
func (c *Ctx) primerUso() {
	c.exige(c.Int("SELECT count(*) FROM usuarios") == 0, "La aplicación ya está configurada.")
	ip := net.ParseIP(ipDe(c.r))
	c.exige(ip != nil && ip.IsLoopback(), "El primer administrador se crea desde el propio ordenador servidor, en http://localhost.")
}

func ipDe(r *http.Request) string {
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	return h
}

func huella(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }

func (c *Ctx) cifraClave() string {
	v := c.r.FormValue("clave")
	c.exige(utf8.RuneCountInString(v) >= 10, "La contraseña debe tener al menos 10 caracteres.")
	c.exige(len(v) <= 72, "La contraseña es demasiado larga (máximo 72 caracteres).")
	h, err := bcrypt.GenerateFromPassword([]byte(v), 11)
	if err != nil {
		panic(err)
	}
	return string(h)
}

func (c *Ctx) creaUsuario(rol string, autoriza int64) int64 {
	return c.inserta("usuarios", M{"usuario": c.req("usuario", "usuario"), "nombre": c.req("nombre", "nombre"),
		"clave": c.cifraClave(), "rol": rol, "autoriza": autoriza, "creado": ahora()})
}

// claveFalsa iguala el tiempo de respuesta cuando el usuario no existe.
var claveFalsa, _ = bcrypt.GenerateFromPassword([]byte("sin usuario"), 11)

func entrar(c *Ctx) {
	usuario := strings.ToLower(c.req("usuario", "usuario"))
	clave := ipDe(c.r) + "|" + usuario
	c.a.mu.Lock()
	i := c.a.intentos[clave]
	c.a.mu.Unlock()
	c.exige(i.n < maxIntentos || time.Now().After(i.hasta), "Demasiados intentos. Espera 5 minutos y vuelve a probar.")

	u := c.Fila("SELECT id,clave,nombre FROM usuarios WHERE usuario=? AND activo=1", usuario)
	h := claveFalsa
	if u != nil {
		h = []byte(u["clave"].(string))
	}
	if bcrypt.CompareHashAndPassword(h, []byte(c.r.FormValue("clave"))) != nil || u == nil {
		c.a.mu.Lock()
		if time.Now().After(i.hasta) {
			i.n = 0
		}
		c.a.intentos[clave] = intento{i.n + 1, time.Now().Add(bloqueoIntento)}
		c.a.mu.Unlock()
		c.falla("Usuario o contraseña incorrectos.")
	}
	c.a.mu.Lock()
	delete(c.a.intentos, clave)
	c.a.mu.Unlock()

	ficha := rand.Text()
	c.Exec("DELETE FROM sesiones WHERE vista<?", time.Now().AddDate(0, 0, -1).Format(fSesion))
	c.Exec("INSERT INTO sesiones VALUES(?,?,?)", huella(ficha), u["id"], time.Now().Format(fSesion))
	http.SetCookie(c.w, &http.Cookie{Name: galleta, Value: ficha, Path: "/", HttpOnly: true, Secure: c.a.seguro, SameSite: http.SameSiteStrictMode})
	c.u = Usuario{ID: u["id"].(int64), Nombre: u["nombre"].(string)}
	c.audita("entrar", "usuarios", c.u.ID, "desde %s", ipDe(c.r))
	c.ir("/", "")
}

// identifica carga el usuario de la sesión y la prolonga; caduca por inactividad.
func (a *App) identifica(c *Ctx) bool {
	k, err := c.r.Cookie(galleta)
	if err != nil {
		return false
	}
	h := huella(k.Value)
	limite := time.Now().Add(-time.Duration(c.AjusteInt("minutos_inactividad")) * time.Minute).Format(fSesion)
	u := c.Fila("SELECT u.id,u.nombre,u.rol,u.autoriza,s.vista FROM sesiones s JOIN usuarios u ON u.id=s.usuario_id WHERE s.token_hash=? AND s.vista>=? AND u.activo=1", h, limite)
	if u == nil {
		return false
	}
	// No escribir en disco en cada clic: basta con refrescar cada minuto.
	if u["vista"].(string) < time.Now().Add(-time.Minute).Format(fSesion) {
		c.Exec("UPDATE sesiones SET vista=? WHERE token_hash=?", time.Now().Format(fSesion), h)
	}
	esAdmin := u["rol"] == "admin"
	c.u = Usuario{ID: u["id"].(int64), Nombre: u["nombre"].(string), Rol: u["rol"].(string), Admin: esAdmin, Autoriza: esAdmin || entero(u["autoriza"]) == 1}
	return true
}
