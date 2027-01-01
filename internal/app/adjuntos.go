package app

import (
	"crypto/rand"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const maxAdjunto = 25 << 20

var tiposAdjunto = map[string]string{"application/pdf": ".pdf", "image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp", "image/gif": ".gif"}

// guardaAdjuntos escribe los archivos con un nombre interno aleatorio y comprueba
// su tipo por el contenido, no por la extensión.
func (c *Ctx) guardaAdjuntos(campo string, v M) (ids []int64) {
	if c.r.MultipartForm == nil {
		return
	}
	for _, h := range c.r.MultipartForm.File[campo] {
		if h.Size == 0 {
			continue
		}
		c.exige(h.Size <= maxAdjunto, "«%s» supera los 25 MB.", h.Filename)
		f, err := h.Open()
		if err != nil {
			panic(err)
		}
		datos, err := io.ReadAll(f)
		f.Close()
		if err != nil {
			panic(err)
		}
		tipo := http.DetectContentType(datos)
		ext, ok := tiposAdjunto[tipo]
		c.exige(ok, "«%s» no es un PDF ni una imagen JPG, PNG, WebP o GIF.", h.Filename)
		nombre := strings.ToLower(rand.Text()) + ext
		ruta := filepath.Join(c.a.dir, "adjuntos", nombre)
		c.archivos = append(c.archivos, ruta)
		if err := os.WriteFile(ruta, datos, 0o600); err != nil {
			panic(err)
		}
		fila := M{"archivo": nombre, "nombre": filepath.Base(h.Filename), "mime": tipo, "tamano": h.Size, "fecha": ahora(), "usuario_id": c.u.ID}
		for k, x := range v {
			fila[k] = x
		}
		ids = append(ids, c.inserta("adjuntos", fila))
	}
	return
}

func servirAdjunto(c *Ctx) {
	x := c.hay(c.Fila("SELECT * FROM adjuntos WHERE id=?", c.id()), "ese archivo")
	if x["apunte_id"] != "" { // facturas y justificantes: solo administración
		c.soloAdmin()
	}
	f, err := os.Open(filepath.Join(c.a.dir, "adjuntos", x["archivo"].(string)))
	if err != nil {
		panic(errorUsuario{http.StatusNotFound, "El archivo no está en el servidor. Puede recuperarse de una copia de seguridad."})
	}
	defer f.Close()
	c.w.Header().Set("Content-Type", x["mime"].(string))
	c.w.Header().Set("Cache-Control", "private, max-age=3600")
	c.w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": x["nombre"].(string)}))
	info, _ := f.Stat()
	http.ServeContent(c.w, c.r, "", info.ModTime(), f)
}
