package app

import (
	"database/sql"
	"embed"
	"fmt"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed migraciones/*.sql
var migraciones embed.FS

// M es una fila o un conjunto de datos para una plantilla. Los NULL llegan como "".
type M = map[string]any

type ejecutor interface {
	Query(string, ...any) (*sql.Rows, error)
	Exec(string, ...any) (sql.Result, error)
}

// Q ejecuta consultas. Un fallo de base de datos provoca un panic que recoge
// el envoltorio de la petición (ver ruta): deshace la transacción y responde con error.
type Q struct{ x ejecutor }

type errorBD struct{ err error }

func (e errorBD) Error() string { return e.err.Error() }

func (q Q) Filas(s string, args ...any) []M {
	rows, err := q.x.Query(s, args...)
	if err != nil {
		panic(errorBD{err})
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	res := []M{}
	for rows.Next() {
		v, p := make([]any, len(cols)), make([]any, len(cols))
		for i := range v {
			p[i] = &v[i]
		}
		if err := rows.Scan(p...); err != nil {
			panic(errorBD{err})
		}
		m := make(M, len(cols))
		for i, c := range cols {
			switch t := v[i].(type) {
			case nil:
				m[c] = ""
			case []byte:
				m[c] = string(t)
			default:
				m[c] = t
			}
		}
		res = append(res, m)
	}
	if err := rows.Err(); err != nil {
		panic(errorBD{err})
	}
	return res
}

// Fila devuelve la primera fila, o nil si no hay ninguna.
func (q Q) Fila(s string, args ...any) M {
	if f := q.Filas(s, args...); len(f) > 0 {
		return f[0]
	}
	return nil
}

func (q Q) valor(s string, args ...any) any {
	for _, v := range q.Fila(s, args...) {
		return v
	}
	return nil
}
func (q Q) Int(s string, args ...any) int64   { return entero(q.valor(s, args...)) }
func (q Q) Str(s string, args ...any) string  { return texto(q.valor(s, args...)) }
func (q Q) Num(s string, args ...any) float64 { return decimal(q.valor(s, args...)) }

// Exec devuelve el id insertado.
func (q Q) Exec(s string, args ...any) int64 {
	r, err := q.x.Exec(s, args...)
	if err != nil {
		panic(errorBD{err})
	}
	id, _ := r.LastInsertId()
	return id
}

func (q Q) Ajuste(k string) string { return q.Str("SELECT valor FROM ajustes WHERE clave=?", k) }
func (q Q) AjusteInt(k string) int { return int(entero(q.Ajuste(k))) }

func entero(v any) int64 {
	switch t := v.(type) {
	case int64:
		return t
	case int:
		return int64(t)
	case float64:
		return int64(t)
	case string:
		var n int64
		fmt.Sscan(t, &n)
		return n
	}
	return 0
}
func decimal(v any) float64 {
	switch t := v.(type) {
	case float64:
		return t
	case int64:
		return float64(t)
	}
	return 0
}
func texto(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

// nulo convierte "" y 0 en NULL.
func nulo(v any) any {
	if s := texto(v); s == "" || s == "0" {
		return nil
	}
	return v
}

func abrirBD(ruta string) (*sql.DB, error) {
	dsn := "file:" + (&url.URL{Path: filepath.ToSlash(ruta)}).EscapedPath() +
		"?_txlock=immediate&_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=synchronous(FULL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := migrar(db, ruta); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func migrar(db *sql.DB, ruta string) error {
	var actual int
	if err := db.QueryRow("PRAGMA user_version").Scan(&actual); err != nil {
		return err
	}
	archivos, err := migraciones.ReadDir("migraciones")
	if err != nil {
		return err
	}
	sort.Slice(archivos, func(i, j int) bool { return archivos[i].Name() < archivos[j].Name() })
	if actual > len(archivos) {
		return fmt.Errorf("la base de datos es de una versión más nueva de la aplicación (%d)", actual)
	}
	if actual > 0 && actual < len(archivos) { // salvaguarda antes de cambiar el esquema
		destino := fmt.Sprintf("%s.v%d-%s", strings.TrimSuffix(ruta, ".db"), actual, time.Now().Format("20060102-150405"))
		if _, err := db.Exec("VACUUM INTO ?", destino); err != nil {
			return fmt.Errorf("copia previa a la actualización: %w", err)
		}
	}
	for i := actual; i < len(archivos); i++ {
		guion, err := migraciones.ReadFile("migraciones/" + archivos[i].Name())
		if err != nil {
			return err
		}
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if _, err = tx.Exec(string(guion)); err == nil {
			_, err = tx.Exec(fmt.Sprintf("PRAGMA user_version=%d", i+1))
		}
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("migración %s: %w", archivos[i].Name(), err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}
