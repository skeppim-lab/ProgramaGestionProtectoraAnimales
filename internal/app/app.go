// Package app contiene la aplicación web local de gestión de la protectora.
package app

import (
	"bytes"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web
var web embed.FS

const (
	fFecha = "2006-01-02"
	fHora  = "2006-01-02 15:04"
)

type App struct {
	db         *sql.DB
	dir        string // carpeta de datos
	seguro     bool   // servido por HTTPS
	plantillas map[string]*template.Template
	mux        *http.ServeMux
	intentos   map[string]intento
	mu         sync.Mutex
	copiaMu    sync.Mutex
}

// Nueva abre (o crea) la carpeta de datos y prepara las rutas.
func Nueva(dir string, seguro bool) (*App, error) {
	if err := os.MkdirAll(filepath.Join(dir, "adjuntos"), 0o700); err != nil {
		return nil, err
	}
	db, err := abrirBD(filepath.Join(dir, "protectora.db"))
	if err != nil {
		return nil, err
	}
	a := &App{db: db, dir: dir, seguro: seguro, mux: http.NewServeMux(), intentos: map[string]intento{}, plantillas: map[string]*template.Template{}}
	if err := a.cargarPlantillas(); err != nil {
		db.Close()
		return nil, err
	}
	a.rutas()
	return a, nil
}

func (a *App) Cerrar() error { return a.db.Close() }

func (a *App) Handler() http.Handler {
	h := http.NewCrossOriginProtection().Handler(a.mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := w.Header()
		s.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		s.Set("X-Content-Type-Options", "nosniff")
		s.Set("Referrer-Policy", "same-origin")
		h.ServeHTTP(w, r)
	})
}

func (a *App) cargarPlantillas() error {
	base, err := template.New("").Funcs(funciones).Option("missingkey=error").ParseFS(web, "web/plantillas/comun/*.html")
	if err != nil {
		return err
	}
	paginas, err := fs.Glob(web, "web/plantillas/*.html")
	if err != nil {
		return err
	}
	for _, p := range paginas {
		t, err := template.Must(base.Clone()).ParseFS(web, p)
		if err != nil {
			return err
		}
		a.plantillas[strings.TrimSuffix(path.Base(p), ".html")] = t
	}
	return nil
}

type Usuario struct {
	ID              int64
	Nombre, Rol     string
	Admin, Autoriza bool
}

// Ctx acompaña a una petición. En los POST, las consultas van dentro de una
// transacción que solo se confirma si el manejador termina bien.
type Ctx struct {
	Q
	a        *App
	w        http.ResponseWriter
	r        *http.Request
	u        Usuario
	destino  string
	mensaje  string
	archivos []string // ficheros escritos, que se retiran si la operación falla
}

// errorUsuario es un problema que la persona puede corregir.
type errorUsuario struct {
	codigo int
	msg    string
}

func (c *Ctx) falla(f string, args ...any) {
	panic(errorUsuario{http.StatusUnprocessableEntity, fmt.Sprintf(f, args...)})
}
func (c *Ctx) exige(ok bool, f string, args ...any) {
	if !ok {
		c.falla(f, args...)
	}
}
func (c *Ctx) hay(m M, que string) M {
	if m == nil {
		panic(errorUsuario{http.StatusNotFound, "No se encuentra " + que + "."})
	}
	return m
}
func (c *Ctx) soloAdmin() {
	if !c.u.Admin {
		panic(errorUsuario{http.StatusForbidden, "Solo un administrador puede hacer esto."})
	}
}
func (c *Ctx) soloAutoriza() {
	if !c.u.Autoriza {
		panic(errorUsuario{http.StatusForbidden, "Necesitas la autorización interna para gestionar alojamientos."})
	}
}

// ir indica a dónde volver tras guardar y qué mensaje mostrar.
func (c *Ctx) ir(destino, mensaje string) { c.destino, c.mensaje = destino, mensaje }

func (c *Ctx) f(k string) string { return strings.TrimSpace(c.r.FormValue(k)) }
func (c *Ctx) req(k, etiqueta string) string {
	v := c.f(k)
	c.exige(v != "", "Falta rellenar: %s.", etiqueta)
	return v
}
func (c *Ctx) marca(k string) int64 {
	if c.f(k) != "" {
		return 1
	}
	return 0
}
func (c *Ctx) num(k string) int64 { n, _ := strconv.ParseInt(c.f(k), 10, 64); return n }
func (c *Ctx) id() int64          { n, _ := strconv.ParseInt(c.r.PathValue("id"), 10, 64); return n }

// op valida que el valor pertenezca a una lista conocida.
func (c *Ctx) op(k, lista string) string {
	v := c.f(k)
	for _, x := range listas[lista] {
		if x[0] == v {
			return v
		}
	}
	c.falla("Elige un valor válido para «%s».", k)
	return ""
}

// fecha devuelve "" si está vacía; falla si no es una fecha real.
func (c *Ctx) fecha(k, etiqueta string) string {
	v := c.f(k)
	if v == "" {
		return ""
	}
	t, err := time.Parse(fFecha, v)
	c.exige(err == nil && t.Year() > 1980 && t.Year() < 2200, "La fecha de «%s» no es válida.", etiqueta)
	return v
}
func (c *Ctx) fechaReq(k, etiqueta string) string {
	c.req(k, etiqueta)
	return c.fecha(k, etiqueta)
}
func (c *Ctx) fechaPasada(k, etiqueta string) string {
	v := c.fechaReq(k, etiqueta)
	c.exige(v <= hoy(), "La fecha de «%s» no puede ser futura.", etiqueta)
	return v
}

var reNumero = regexp.MustCompile(`^\d{1,9}([.,]\d{1,3})?$`)

func (c *Ctx) cantidad(k, etiqueta string, obligatoria bool) float64 {
	v := c.f(k)
	if v == "" && !obligatoria {
		return 0
	}
	c.exige(reNumero.MatchString(v), "«%s» debe ser un número, por ejemplo 12,5.", etiqueta)
	n, _ := strconv.ParseFloat(strings.Replace(v, ",", ".", 1), 64)
	c.exige(!obligatoria || n > 0, "«%s» debe ser mayor que cero.", etiqueta)
	return n
}

var reImporte = regexp.MustCompile(`^\d{1,8}([.,]\d{1,2})?$`)

// centimos lee un importe en euros sin pasar por coma flotante.
func (c *Ctx) centimos(k, etiqueta string) int64 {
	v := c.f(k)
	if v == "" {
		return 0
	}
	c.exige(reImporte.MatchString(v), "«%s» debe ser un importe, por ejemplo 24,90 (sin puntos de millar).", etiqueta)
	ent, dec, _ := strings.Cut(strings.Replace(v, ",", ".", 1), ".")
	n, _ := strconv.ParseInt(ent+(dec + "00")[:2], 10, 64)
	return n
}

func hoy() string   { return time.Now().Format(fFecha) }
func ahora() string { return time.Now().Format(fHora) }
func sumaDias(f string, n int) string {
	t, err := time.Parse(fFecha, f[:min(10, len(f))])
	if err != nil {
		return ""
	}
	return t.AddDate(0, 0, n).Format(fFecha)
}

// sumaMeses no desborda al mes siguiente: 30/11 + 3 meses = 28/02.
func sumaMeses(f string, n int) string {
	t, err := time.Parse(fFecha, f)
	if err != nil {
		return ""
	}
	r := t.AddDate(0, n, 0)
	if r.Day() != t.Day() {
		r = r.AddDate(0, 0, -r.Day())
	}
	return r.Format(fFecha)
}

func (c *Ctx) audita(accion, entidad string, id int64, f string, args ...any) {
	c.Exec("INSERT INTO auditoria(fecha,usuario_id,usuario,accion,entidad,entidad_id,detalle) VALUES(?,?,?,?,?,?,?)",
		time.Now().Format("2006-01-02 15:04:05"), nulo(c.u.ID), c.u.Nombre, accion, entidad, id, fmt.Sprintf(f, args...))
}

// cambios describe las diferencias entre la fila anterior y los valores nuevos.
func cambios(antes, despues M) string {
	var s []string
	for _, k := range claves(despues) {
		if a, d := texto(antes[k]), texto(despues[k]); a != d {
			s = append(s, fmt.Sprintf("%s: «%s» → «%s»", k, a, d))
		}
	}
	return strings.Join(s, "; ")
}

// actualiza guarda los valores y deja en auditoría el antes y el después.
func (c *Ctx) actualiza(tabla string, id int64, antes, v M) {
	dif := cambios(antes, v)
	if dif == "" {
		return
	}
	var sets []string
	var args []any
	for _, k := range claves(v) {
		sets = append(sets, k+"=?")
		args = append(args, v[k])
	}
	c.Exec("UPDATE "+tabla+" SET "+strings.Join(sets, ",")+" WHERE id=?", append(args, id)...)
	c.audita("modificar", tabla, id, "%s", dif)
}
func (c *Ctx) inserta(tabla string, v M) int64 {
	ks := claves(v)
	var args []any
	for _, k := range ks {
		args = append(args, v[k])
	}
	return c.Exec("INSERT INTO "+tabla+"("+strings.Join(ks, ",")+") VALUES(?"+strings.Repeat(",?", len(ks)-1)+")", args...)
}

type manejador func(*Ctx)

const (
	publica = iota
	todos
	admin
)

// ruta registra un manejador con su permiso mínimo.
func (a *App) ruta(patron string, permiso int, h manejador) {
	a.mux.HandleFunc(patron, func(w http.ResponseWriter, r *http.Request) {
		c := &Ctx{Q: Q{a.db}, a: a, w: w, r: r}
		var tx *sql.Tx
		defer func() {
			if p := recover(); p != nil {
				if tx != nil {
					tx.Rollback()
				}
				for _, f := range c.archivos {
					os.Remove(f)
				}
				c.respondeError(p)
			}
		}()
		w.Header().Set("Cache-Control", "no-store")
		if permiso != publica {
			if !a.identifica(c) {
				if r.Method == "GET" && r.Header.Get("X-Parcial") == "" {
					http.Redirect(w, r, "/entrar", http.StatusSeeOther)
					return
				}
				panic(errorUsuario{http.StatusUnauthorized, "La sesión ha caducado. Abre otra pestaña, vuelve a entrar y guarda de nuevo: no perderás lo escrito."})
			}
			if permiso == admin {
				c.soloAdmin()
			}
		}
		if r.Method == "POST" {
			r.Body = http.MaxBytesReader(w, r.Body, maxAdjunto+1<<20)
			if err := r.ParseMultipartForm(8 << 20); err != nil && !errors.Is(err, http.ErrNotMultipart) {
				c.falla("No se ha podido leer el formulario. ¿El archivo supera los 25 MB?")
			}
			if r.MultipartForm != nil {
				defer r.MultipartForm.RemoveAll()
			}
			var err error
			if tx, err = a.db.Begin(); err != nil {
				panic(errorBD{err})
			}
			c.Q = Q{tx}
			h(c)
			if err := tx.Commit(); err != nil {
				panic(errorBD{err})
			}
			c.responde()
			return
		}
		h(c)
	})
}

func (c *Ctx) porJS() bool { return c.r.Header.Get("X-Parcial") != "" }

func (c *Ctx) responde() {
	if c.porJS() {
		c.w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(c.w).Encode(map[string]string{"ir": c.destino, "mensaje": c.mensaje})
		return
	}
	http.Redirect(c.w, c.r, c.destino, http.StatusSeeOther)
}

var unicos = map[string]string{
	"animales.chip":            "Ya existe un animal con ese número de microchip.",
	"usuarios.usuario":         "Ya existe ese nombre de usuario.",
	"espacios.codigo":          "Ya existe un espacio con ese código.",
	"jaulas.espacio_id":        "Ya existe una jaula con ese código en este espacio.",
	"productos.nombre":         "Ya existe un producto con ese nombre.",
	"introducciones.animal_id": "Este animal ya tiene una introducción en curso.",
	"adopciones.animal_id":     "Este animal ya está reservado o adoptado en otro expediente.",
	"adopciones.contrato":      "Ese número de contrato ya existe.",
}

func (c *Ctx) respondeError(p any) {
	e, ok := p.(errorUsuario)
	if !ok {
		e = errorUsuario{http.StatusInternalServerError, "Ha ocurrido un error interno y no se ha guardado nada. Inténtalo de nuevo; si se repite, avisa a quien administra el servidor."}
		if b, esBD := p.(errorBD); esBD {
			for k, m := range unicos {
				if strings.Contains(b.err.Error(), "UNIQUE constraint failed: "+k) {
					e = errorUsuario{http.StatusUnprocessableEntity, m}
				}
			}
			p = b.err
		}
		if e.codigo == 500 {
			log.Printf("ERROR %s %s: %v\n%s", c.r.Method, c.r.URL.Path, p, debug.Stack())
		}
	}
	if c.porJS() {
		c.w.Header().Set("Content-Type", "application/json; charset=utf-8")
		c.w.WriteHeader(e.codigo)
		json.NewEncoder(c.w).Encode(map[string]string{"error": e.msg})
		return
	}
	var b bytes.Buffer
	if err := a_error(c.a, &b, e.msg); err != nil {
		http.Error(c.w, e.msg, e.codigo)
		return
	}
	c.w.Header().Set("Content-Type", "text/html; charset=utf-8")
	c.w.WriteHeader(e.codigo)
	b.WriteTo(c.w)
}

func a_error(a *App, b *bytes.Buffer, msg string) error {
	return a.plantillas["error"].ExecuteTemplate(b, "suelta", M{"T": "No se ha podido completar", "Msg": msg})
}

// pinta genera una página completa; "suelta" es el marco sin menú (entrada e impresión).
func (c *Ctx) pinta(plantilla, titulo string, d M) { c.pintaEn("marco", plantilla, titulo, d) }
func (c *Ctx) pintaEn(marco, plantilla, titulo string, d M) {
	if d == nil {
		d = M{}
	}
	d["T"], d["U"], d["Ruta"] = titulo, c.u, c.r.URL.Path
	d["Entidad"] = c.Ajuste("nombre")
	var b bytes.Buffer
	if err := c.a.plantillas[plantilla].ExecuteTemplate(&b, marco, d); err != nil {
		panic(err)
	}
	c.w.Header().Set("Content-Type", "text/html; charset=utf-8")
	b.WriteTo(c.w)
}

func (a *App) rutas() {
	est, _ := fs.Sub(web, "web/estatico")
	a.mux.Handle("GET /estatico/", http.StripPrefix("/estatico/", http.FileServerFS(est)))
	a.rutasAcceso()
	a.ruta("GET /{$}", todos, panel)
	a.ruta("GET /buscar", todos, buscar)
	a.rutasAnimales()
	a.rutasSalud()
	a.rutasEspacios()
	a.rutasAdopciones()
	a.rutasInventario()
	a.rutasEconomia()
	a.rutasAdmin()
}
