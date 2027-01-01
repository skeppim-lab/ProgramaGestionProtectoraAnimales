package app

import (
	"archive/zip"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

var reCopia = regexp.MustCompile(`^protectora-\d{8}-\d{6}\.zip$`)

// destinoCopias es la carpeta configurada o, mientras no se configure, una junto
// a los datos (que no protege frente a una avería del servidor: el panel lo avisa).
func (a *App) destinoCopias(q Q) string {
	if d := q.Ajuste("copia_destino"); d != "" {
		return d
	}
	abs, err := filepath.Abs(a.dir)
	if err != nil {
		abs = a.dir
	}
	return abs + "-copias"
}

// ProgramarCopias hace una copia diaria a la hora fijada y recupera la de ayer
// si el servidor estaba apagado. Tras un fallo reintenta cada hora.
func (a *App) ProgramarCopias(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if a.tocaCopia(time.Now()) {
				a.hacerCopia("automática")
			}
		}
	}
}

func (a *App) tocaCopia(n time.Time) (toca bool) {
	defer func() {
		if p := recover(); p != nil {
			log.Printf("ERROR al comprobar las copias: %v", p)
		}
	}()
	q := Q{a.db}
	h, err := time.ParseInLocation(fHora, n.Format(fFecha)+" "+q.Ajuste("copia_hora"), time.Local)
	if err != nil {
		return false
	}
	if n.Before(h) {
		h = h.AddDate(0, 0, -1)
	}
	if q.Int("SELECT count(*) FROM usuarios") == 0 || q.Int("SELECT count(*) FROM copias WHERE ok=1 AND fecha>=?", h.Format(fSesion)) > 0 {
		return false
	}
	return q.Int("SELECT count(*) FROM copias WHERE ok=0 AND fecha>=?", n.Add(-time.Hour).Format(fSesion)) == 0
}

func (a *App) hacerCopia(origen string) (ruta string, err error) {
	a.copiaMu.Lock()
	defer a.copiaMu.Unlock()
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("%v", p)
			log.Printf("ERROR en la copia: %v", p)
		}
	}()
	q := Q{a.db}
	destino := a.destinoCopias(q)
	if q.Ajuste("copia_destino") == "" {
		if err := os.MkdirAll(destino, 0o700); err != nil {
			log.Printf("ERROR en la copia: %v", err)
		}
	}
	ruta = filepath.Join(destino, "protectora-"+time.Now().Format("20060102-150405")+".zip")
	err = a.escribeCopia(ruta)
	var tam int64
	msg, ok := "", 1
	if err != nil {
		log.Printf("ERROR en la copia: %v", err)
		msg, ok = err.Error(), 0
	} else if i, e := os.Stat(ruta); e == nil {
		tam = i.Size()
	}
	q.Exec("INSERT INTO copias(fecha,ok,archivo,tamano,error,origen) VALUES(?,?,?,?,?,?)", time.Now().Format(fSesion), ok, ruta, tam, msg, origen)
	if err == nil {
		purgaCopias(destino, q.AjusteInt("copia_conservar"))
	}
	return
}

// escribeCopia genera el zip con nombre temporal, lo relee y verifica por
// completo, y solo entonces le da su nombre definitivo.
func (a *App) escribeCopia(ruta string) (err error) {
	trabajo, err := os.MkdirTemp("", "protectora-copia-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(trabajo)
	bd := filepath.Join(trabajo, "protectora.db")
	if _, err := a.db.Exec("VACUUM INTO ?", bd); err != nil { // instantánea coherente sin parar el servicio
		return fmt.Errorf("instantánea de la base de datos: %w", err)
	}
	parcial := ruta + ".parcial"
	f, err := os.OpenFile(parcial, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer os.Remove(parcial)
	z := zip.NewWriter(f)
	err = errors.Join(anadeZip(z, bd, "protectora.db"), func() error {
		l, err := os.ReadDir(filepath.Join(a.dir, "adjuntos"))
		if err != nil {
			return err
		}
		for _, x := range l {
			if err := anadeZip(z, filepath.Join(a.dir, "adjuntos", x.Name()), "adjuntos/"+x.Name()); err != nil {
				return err
			}
		}
		return nil
	}(), z.Close(), f.Sync(), f.Close())
	if err != nil {
		return err
	}
	prueba := filepath.Join(trabajo, "prueba")
	if err := extraeYVerifica(parcial, prueba); err != nil {
		return fmt.Errorf("la copia no ha superado la verificación: %w", err)
	}
	return os.Rename(parcial, ruta)
}

func anadeZip(z *zip.Writer, origen, nombre string) error {
	f, err := os.Open(origen)
	if err != nil {
		return err
	}
	defer f.Close()
	w, err := z.Create(nombre)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, f)
	return err
}

// extraeYVerifica descomprime en una carpeta nueva y comprueba la base de datos y los adjuntos.
func extraeYVerifica(archivo, destino string) error {
	z, err := zip.OpenReader(archivo)
	if err != nil {
		return err
	}
	defer z.Close()
	if err := os.MkdirAll(filepath.Join(destino, "adjuntos"), 0o700); err != nil {
		return err
	}
	for _, e := range z.File {
		n := e.Name
		base, enAdj := strings.CutPrefix(n, "adjuntos/")
		if n != "protectora.db" && (!enAdj || base == "" || base != filepath.Base(base) || !filepath.IsLocal(base)) {
			return fmt.Errorf("contenido inesperado en la copia: %q", n)
		}
		if err := extrae(e, filepath.Join(destino, filepath.FromSlash(n))); err != nil {
			return fmt.Errorf("%s: %w", n, err)
		}
	}
	db, err := sql.Open("sqlite", filepath.Join(destino, "protectora.db"))
	if err != nil {
		return err
	}
	defer db.Close()
	var r string
	if err := db.QueryRow("PRAGMA integrity_check").Scan(&r); err != nil {
		return err
	}
	if r != "ok" {
		return fmt.Errorf("base de datos dañada: %s", r)
	}
	rows, err := db.Query("SELECT archivo FROM adjuntos")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return err
		}
		if _, err := os.Stat(filepath.Join(destino, "adjuntos", s)); err != nil {
			return fmt.Errorf("falta el adjunto %s", s)
		}
	}
	return rows.Err()
}

func extrae(e *zip.File, destino string) error {
	r, err := e.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	w, err := os.OpenFile(destino, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, r) // al llegar al final comprueba también el CRC
	return errors.Join(err, w.Close())
}

// purgaCopias conserva las últimas n y solo toca archivos con nuestro nombre exacto.
func purgaCopias(dir string, n int) {
	l, err := os.ReadDir(dir)
	if err != nil || n < 1 {
		return
	}
	var s []string
	for _, x := range l {
		if x.Type().IsRegular() && reCopia.MatchString(x.Name()) {
			s = append(s, x.Name())
		}
	}
	sort.Strings(s)
	for len(s) > n {
		if err := os.Remove(filepath.Join(dir, s[0])); err != nil {
			log.Printf("No se pudo retirar la copia antigua %s: %v", s[0], err)
		}
		s = s[1:]
	}
}

// Restaurar sustituye la carpeta de datos por una copia verificada. El servicio
// debe estar parado. Los datos anteriores se conservan con otro nombre.
func Restaurar(archivo, dir string) (previo string, err error) {
	sello := time.Now().Format("20060102-150405")
	nuevo := dir + "-restaurando-" + sello
	if err := extraeYVerifica(archivo, nuevo); err != nil {
		os.RemoveAll(nuevo)
		return "", fmt.Errorf("la copia no es válida, no se ha cambiado nada: %w", err)
	}
	if _, err := os.Stat(dir); err == nil {
		previo = dir + "-previo-" + sello
		if err := os.Rename(dir, previo); err != nil {
			os.RemoveAll(nuevo)
			return "", fmt.Errorf("no se puede apartar la carpeta actual; ¿está la aplicación en marcha?: %w", err)
		}
	}
	if err := os.Rename(nuevo, dir); err != nil {
		if previo != "" {
			err = errors.Join(err, os.Rename(previo, dir))
		}
		return "", err
	}
	return previo, nil
}
