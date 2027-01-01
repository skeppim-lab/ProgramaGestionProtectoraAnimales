package app

import (
	"fmt"
	"html"
	"html/template"
	"strings"
)

// Ayudas de formulario. Un "*" al final del tipo (o de la etiqueta, en las áreas
// de texto) marca el campo como obligatorio.
func init() {
	obliga := func(s string) (string, string, string) {
		if t, ok := strings.CutSuffix(s, "*"); ok {
			return t, " required", ` <span class="obl">(obligatorio)</span>`
		}
		return s, "", ""
	}
	e := html.EscapeString
	funciones["campo"] = func(n, et, tipo string, v any) template.HTML {
		t, req, marca := obliga(tipo)
		extra := ""
		switch t {
		case "numero", "importe":
			t, extra = "text", ` inputmode="decimal"`
		case "password":
			extra = ` autocomplete="new-password"`
		case "date":
			extra = ` max="2199-12-31"`
		}
		return template.HTML(fmt.Sprintf(`<label class="campo"><span>%s%s</span><input name="%s" type="%s" value="%s"%s%s></label>`, e(et), marca, e(n), e(t), e(texto(v)), extra, req))
	}
	funciones["sel"] = func(n, et, lista string, v any) template.HTML {
		return template.HTML(fmt.Sprintf(`<label class="campo"><span>%s</span><select name="%s">%s</select></label>`, e(et), e(n), opciones(lista, v)))
	}
	funciones["area"] = func(n, et string, v any) template.HTML {
		et, req, marca := obliga(et)
		return template.HTML(fmt.Sprintf(`<label class="campo ancho"><span>%s%s</span><textarea name="%s" rows="3"%s>%s</textarea></label>`, e(et), marca, e(n), req, "\n"+e(texto(v))))
	}
	funciones["casilla"] = func(n, et string, v any) template.HTML {
		m := ""
		if s := texto(v); s != "" && s != "0" && s != "false" {
			m = " checked"
		}
		return template.HTML(fmt.Sprintf(`<label class="casilla"><input type="checkbox" name="%s" value="1"%s> <span>%s</span></label>`, e(n), m, e(et)))
	}
	funciones["opciones"] = opciones
	funciones["tam"] = func(v any) string {
		return strings.Replace(fmt.Sprintf("%.1f MB", float64(entero(v))/(1<<20)), ".", ",", 1)
	}
}

// opciones genera los <option> de una lista; sel es el valor elegido.
func opciones(lista string, sel any) template.HTML {
	var b strings.Builder
	for _, x := range listas[lista] {
		s := ""
		if x[0] == texto(sel) {
			s = " selected"
		}
		fmt.Fprintf(&b, `<option value="%s"%s>%s</option>`, html.EscapeString(x[0]), s, html.EscapeString(x[1]))
	}
	return template.HTML(b.String())
}
