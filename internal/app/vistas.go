package app

import (
	"fmt"
	"html/template"
	"sort"
	"strconv"
	"strings"
	"time"
)

// listas define los valores admitidos en cada desplegable: {valor, etiqueta}.
var listas = map[string][][2]string{
	"especie":     {{"gato", "Gato"}, {"perro", "Perro"}},
	"especieesp":  {{"gato", "Gatos"}, {"perro", "Perros"}, {"ambas", "Ambas"}},
	"sexo":        {{"desconocido", "Desconocido"}, {"hembra", "Hembra"}, {"macho", "Macho"}},
	"tamano":      {{"desconocido", "Sin indicar"}, {"pequeno", "Pequeño"}, {"mediano", "Mediano"}, {"grande", "Grande"}},
	"edad":        {{"cachorro", "Menos de 1 año"}, {"joven", "De 1 a 3 años"}, {"adulto", "De 3 a 8 años"}, {"mayor", "Más de 8 años"}, {"desconocida", "Desconocida"}},
	"sino":        {{"desconocido", "Desconocido"}, {"si", "Sí"}, {"no", "No"}, {"pendiente", "Pendiente de comprobar"}},
	"vacunacion":  {{"desconocida", "Desconocida"}, {"pendiente", "Pendiente"}, {"incompleta", "Incompleta"}, {"completa", "Completa"}, {"no_aplica", "No aplicable"}},
	"test":        {{"desconocido", "Sin test"}, {"pendiente", "Pendiente de resultado"}, {"negativo", "Negativo"}, {"positivo", "Positivo"}},
	"estado":      {{"cuarentena", "En cuarentena"}, {"aislamiento", "En aislamiento"}, {"evaluacion", "En evaluación"}, {"disponible", "Disponible"}, {"reservado", "Reservado"}, {"adoptado", "Adoptado"}, {"perdido", "Perdido"}, {"trasladado", "Trasladado"}, {"fallecido", "Fallecido"}, {"baja", "Baja"}},
	"salida":      {{"trasladado", "Trasladado a otra entidad"}, {"perdido", "Perdido o escapado"}, {"fallecido", "Fallecido"}, {"baja", "Otra baja"}},
	"tipoesp":     {{"ingreso", "Recepción / ingreso"}, {"cuarentena", "Cuarentena"}, {"aislamiento", "Aislamiento veterinario"}, {"habitacion", "Habitación"}, {"convivencia", "Habitación compartida"}, {"patio", "Patio"}, {"especiales", "Cuidados especiales"}, {"acogida", "Casa de acogida"}},
	"estadoesp":   {{"disponible", "Disponible"}, {"limpieza", "En limpieza"}, {"mantenimiento", "En mantenimiento"}, {"reservado", "Reserva clínica"}, {"cerrado", "Cerrado"}},
	"evento":      {{"visita", "Visita veterinaria"}, {"revision", "Revisión"}, {"sintoma", "Síntoma"}, {"diagnostico", "Diagnóstico"}, {"prueba", "Prueba o test"}, {"tratamiento", "Tratamiento o medicación"}, {"administracion", "Medicación administrada"}, {"vacuna", "Vacuna"}, {"desparasitacion", "Desparasitación"}, {"cirugia", "Cirugía"}, {"esterilizacion", "Esterilización"}, {"alergia", "Alergia"}, {"peso", "Control de peso"}},
	"origen":      {{"cuidador", "Observado por el cuidador"}, {"veterinario", "Comunicado por el veterinario"}},
	"resultado":   {{"", "No procede"}, {"pendiente", "Pendiente"}, {"negativo", "Negativo"}, {"positivo", "Positivo"}, {"otro", "Otro (ver descripción)"}},
	"certeza":     {{"sospecha", "Sospecha"}, {"expuesto", "Expuesto"}, {"confirmado", "Confirmado"}},
	"observacion": {{"comportamiento", "Comportamiento"}, {"alimentacion", "Alimentación"}, {"salud", "Síntomas o salud"}, {"convivencia", "Convivencia"}, {"incidencia", "Incidencia"}, {"otro", "Otro"}},
	"ambito":      {{"gatos", "Gatos"}, {"perros", "Perros"}, {"adultos", "Personas adultas"}, {"menores", "Menores"}, {"pequenos", "Animales pequeños"}, {"grupos", "Grupos"}},
	"compat":      {{"desconocida", "No evaluada"}, {"compatible", "Compatible"}, {"condiciones", "Compatible con condiciones"}, {"gradual", "Presentación gradual"}, {"incompatible", "Incompatible"}},
	"confianza":   {{"baja", "Baja: relato sin verificar"}, {"media", "Media: observación limitada"}, {"alta", "Alta: evaluación repetida"}},
	"relacion":    {{"incompatible", "No pueden convivir"}, {"compatible", "Pueden convivir"}},
	"fase":        {{"1", "Contacto visual"}, {"2", "Presentación controlada"}, {"3", "Convivencia"}},
	"intro":       {{"en_curso", "En curso"}, {"integrado", "Integrado"}, {"retirado", "Retirado"}},
	"adopcion":    {{"abierta", "En trámite"}, {"formalizada", "Formalizada"}, {"completada", "Seguimiento completado"}, {"denegada", "Denegada"}, {"cancelada", "Cancelada"}, {"devuelta", "Devuelta"}},
	"valoracion":  {{"pendiente", "Pendiente"}, {"falta_info", "Falta información"}, {"aprobada", "Aprobada"}, {"denegada", "Denegada"}},
	"visita":      {{"favorable", "Favorable"}, {"dudas", "Con dudas"}, {"desfavorable", "Desfavorable"}, {"no_presentado", "No se presentó"}},
	"categoria":   {{"alimentacion", "Alimentación"}, {"higiene", "Arena e higiene"}, {"limpieza", "Limpieza"}, {"veterinaria", "Veterinaria"}, {"accesorios", "Accesorios"}, {"equipamiento", "Equipamiento"}, {"otros", "Otros"}},
	"salidastock": {{"consumo", "Consumo"}, {"perdida", "Pérdida o caducado"}, {"ajuste", "Ajuste de recuento"}},
	"entrada":     {{"donacion", "Donación"}, {"compra", "Compra"}, {"ajuste", "Ajuste de recuento"}},
	"prioridad":   {{"urgente", "Urgente"}, {"alta", "Alta"}, {"normal", "Normal"}, {"baja", "Baja"}},
	"pedido":      {{"pendiente", "Pendiente"}, {"solicitado", "Solicitado"}, {"recibido", "Recibido"}, {"cancelado", "Cancelado"}},
	"apunte":      {{"ingreso", "Ingreso"}, {"gasto", "Gasto"}},
	"cateco":      {{"donacion", "Donaciones"}, {"donacion_adopcion", "Donación por adopción"}, {"alimentacion", "Alimentación"}, {"higiene", "Arena e higiene"}, {"limpieza", "Limpieza"}, {"veterinaria", "Veterinaria"}, {"accesorios", "Accesorios"}, {"equipamiento", "Equipamiento"}, {"mantenimiento", "Mantenimiento"}, {"suministros", "Suministros"}, {"otros", "Otros"}},
	"medio":       {{"efectivo", "Efectivo"}, {"transferencia", "Transferencia"}, {"tarjeta", "Tarjeta"}, {"bizum", "Bizum"}, {"domiciliacion", "Domiciliación"}, {"otro", "Otro"}},
	"clase":       {{"foto", "Fotografía"}, {"informe", "Informe veterinario"}, {"analisis", "Análisis o test"}, {"imagen", "Radiografía o ecografía"}, {"receta", "Receta o pauta"}, {"rescate", "Documento del rescate"}, {"otro", "Otro"}},
	"alcance":     {{"misma_especie", "Misma especie"}, {"interespecie", "Entre especies"}, {"zoonotico", "También a personas"}},
	"rol":         {{"cuidador", "Cuidador"}, {"admin", "Administrador"}},
}

func etiqueta(lista string, v any) string {
	s := texto(v)
	for _, x := range listas[lista] {
		if x[0] == s {
			return x[1]
		}
	}
	return s
}

func claves(m M) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func fechaES(v any) string {
	s := texto(v)
	if len(s) < 10 {
		return s
	}
	t, err := time.Parse(fFecha, s[:10])
	if err != nil {
		return s
	}
	r := t.Format("02/01/2006")
	if len(s) >= 16 {
		r += " " + s[11:16]
	}
	return r
}

func miles(n int64) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return s
}
func euros(v any) string {
	n, signo := entero(v), ""
	if n < 0 {
		n, signo = -n, "-"
	}
	return fmt.Sprintf("%s%s,%02d €", signo, miles(n/100), n%100)
}
func cantidadES(v any) string {
	return strings.Replace(strconv.FormatFloat(redondea(decimal(v)), 'f', -1, 64), ".", ",", 1)
}

func edadMeses(nac string) int {
	t, err := time.Parse(fFecha, nac)
	if err != nil {
		return -1
	}
	n := time.Now()
	m := (n.Year()-t.Year())*12 + int(n.Month()) - int(t.Month())
	if n.Day() < t.Day() {
		m--
	}
	return max(m, 0)
}
func edad(v any) string {
	m := edadMeses(texto(v))
	switch {
	case m < 0:
		return "Edad desconocida"
	case m == 1:
		return "1 mes"
	case m < 24:
		return fmt.Sprintf("%d meses", m)
	}
	return fmt.Sprintf("%d años", m/12)
}

var funciones = template.FuncMap{
	"et": etiqueta, "fecha": fechaES, "eur": euros, "cant": cantidadES, "edad": edad,
	"hoy": hoy, "igual": func(a, b any) bool { return texto(a) == texto(b) },
	"vencida": func(v any) bool { s := texto(v); return s != "" && s[:min(10, len(s))] < hoy() },
	"empieza": func(s, p string) bool { return strings.HasPrefix(s, p) },
	"mapa": func(kv ...any) M {
		m := M{}
		for i := 0; i+1 < len(kv); i += 2 {
			m[kv[i].(string)] = kv[i+1]
		}
		return m
	},
	"lista": func(l string) [][2]string { return listas[l] },
}
