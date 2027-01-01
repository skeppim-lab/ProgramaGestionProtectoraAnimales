package app

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/xuri/excelize/v2"
)

func (a *App) rutasEconomia() {
	a.ruta("GET /economia", admin, func(c *Ctx) {
		d, h := c.periodo()
		inf := informeEconomico(c.Q, d, h)
		inf["Animales"] = c.Filas("SELECT id,nombre FROM animales ORDER BY salida IS NOT NULL,nombre")
		c.pinta("economia", "Economía", inf)
	})
	a.ruta("POST /economia", admin, func(c *Ctx) {
		imp := c.centimos("importe", "importe")
		c.exige(imp > 0, "El importe debe ser mayor que cero.")
		tipo := c.op("tipo", "apunte")
		id := c.inserta("apuntes", M{"tipo": tipo, "fecha": c.fechaPasada("fecha", "fecha"), "importe_cent": imp, "categoria": c.op("categoria", "cateco"), "concepto": c.req("concepto", "concepto"),
			"medio": c.op("medio", "medio"), "justificante": c.f("justificante"), "animal_id": nulo(c.num("animal")), "creado": ahora(), "usuario_id": c.u.ID})
		c.guardaAdjuntos("archivos", M{"clase": "otro", "apunte_id": id})
		c.audita("crear", "apuntes", id, "%s de %s", tipo, euros(imp))
		c.ir("/economia", etiqueta("apunte", tipo)+" registrado")
	})
	a.ruta("POST /apuntes/{id}/anular", admin, func(c *Ctx) {
		x := c.hay(c.Fila("SELECT * FROM apuntes WHERE id=? AND anulado IS NULL", c.id()), "ese apunte")
		c.Exec("UPDATE apuntes SET anulado=?,anulado_motivo=? WHERE id=?", ahora(), c.req("motivo", "motivo"), c.id())
		c.audita("anular", "apuntes", c.id(), "%s. %s", euros(x["importe_cent"]), c.f("motivo"))
		c.ir("/economia", "Apunte anulado. Se conserva en el registro.")
	})
	a.ruta("GET /economia/informe.xlsx", admin, func(c *Ctx) {
		d, h := c.periodo()
		b, err := excelEconomico(c.Ajuste("nombre"), informeEconomico(c.Q, d, h))
		c.descarga(b, err, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", fmt.Sprintf("economia_%s_%s.xlsx", d, h))
	})
	a.ruta("GET /economia/informe.pdf", admin, func(c *Ctx) {
		d, h := c.periodo()
		b, err := pdfEconomico(c.Ajuste("nombre"), informeEconomico(c.Q, d, h))
		c.descarga(b, err, "application/pdf", fmt.Sprintf("economia_%s_%s.pdf", d, h))
	})
	a.ruta("GET /informes", admin, informes)
}

func (c *Ctx) descarga(b []byte, err error, tipo, nombre string) {
	if err != nil {
		panic(err)
	}
	c.w.Header().Set("Content-Type", tipo)
	c.w.Header().Set("Content-Disposition", `attachment; filename="`+nombre+`"`)
	c.w.Write(b)
}

// periodo lee ?desde=&hasta=; por defecto, el mes en curso.
func (c *Ctx) periodo() (string, string) {
	n := time.Now()
	leer := func(k, def string) string {
		v := c.r.URL.Query().Get(k)
		if v == "" {
			return def
		}
		_, err := time.Parse(fFecha, v)
		c.exige(err == nil, "La fecha del periodo no es válida.")
		return v
	}
	d := leer("desde", time.Date(n.Year(), n.Month(), 1, 0, 0, 0, 0, time.Local).Format(fFecha))
	h := leer("hasta", time.Date(n.Year(), n.Month()+1, 0, 0, 0, 0, 0, time.Local).Format(fFecha))
	c.exige(d <= h, "El periodo empieza después de terminar.")
	return d, h
}

func periodosRapidos() []M {
	n := time.Now()
	dia := func(a int, m time.Month, d int) string {
		return time.Date(a, m, d, 0, 0, 0, 0, time.Local).Format(fFecha)
	}
	t := (int(n.Month()) - 1) / 3 * 3
	return []M{
		{"n": "Este mes", "d": dia(n.Year(), n.Month(), 1), "h": dia(n.Year(), n.Month()+1, 0)},
		{"n": "Mes anterior", "d": dia(n.Year(), n.Month()-1, 1), "h": dia(n.Year(), n.Month(), 0)},
		{"n": "Este trimestre", "d": dia(n.Year(), time.Month(t+1), 1), "h": dia(n.Year(), time.Month(t+4), 0)},
		{"n": "Trimestre anterior", "d": dia(n.Year(), time.Month(t-2), 1), "h": dia(n.Year(), time.Month(t+1), 0)},
		{"n": "Este año", "d": dia(n.Year(), 1, 1), "h": dia(n.Year(), 12, 31)},
		{"n": "Año anterior", "d": dia(n.Year()-1, 1, 1), "h": dia(n.Year()-1, 12, 31)},
	}
}

func informeEconomico(q Q, d, h string) M {
	f := q.Filas(`SELECT p.*,coalesce(a.nombre,'') animal,coalesce((SELECT min(id) FROM adjuntos j WHERE j.apunte_id=p.id),'') adjunto FROM apuntes p LEFT JOIN animales a ON a.id=p.animal_id
		WHERE fecha BETWEEN ? AND ? ORDER BY fecha,p.id`, d, h)
	var ing, gas int64
	for _, x := range f {
		if x["anulado"] != "" {
			continue
		}
		if x["tipo"] == "ingreso" {
			ing += x["importe_cent"].(int64)
		} else {
			gas += x["importe_cent"].(int64)
		}
	}
	return M{"Desde": d, "Hasta": h, "Filas": f, "Ingresos": ing, "Gastos": gas, "Balance": ing - gas, "Periodos": periodosRapidos(),
		"Categorias": q.Filas("SELECT tipo,categoria,sum(importe_cent) total,count(*) n FROM apuntes WHERE anulado IS NULL AND fecha BETWEEN ? AND ? GROUP BY tipo,categoria ORDER BY tipo DESC,total DESC", d, h),
		"Especie":    q.Filas("SELECT l.*,p.nombre,p.unidad,p.categoria FROM lotes l JOIN productos p ON p.id=l.producto_id WHERE l.origen='donacion' AND l.fecha BETWEEN ? AND ? ORDER BY l.fecha,l.id", d, h)}
}

const avisoContable = "Registro interno de movimientos. No sustituye la contabilidad oficial ni su revisión profesional."

func excelEconomico(entidad string, inf M) ([]byte, error) {
	x := excelize.NewFile()
	defer x.Close()
	var fallo error
	ok := func(err error) {
		if err != nil && fallo == nil {
			fallo = err
		}
	}
	estilo := func(s *excelize.Style) int { n, err := x.NewStyle(s); ok(err); return n }
	fmtEur, fmtFecha := `#,##0.00 "€"`, "dd/mm/yyyy"
	cab := estilo(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "FFFFFF"}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"0B4F58"}}})
	eur, fec := estilo(&excelize.Style{CustomNumFmt: &fmtEur}), estilo(&excelize.Style{CustomNumFmt: &fmtFecha})
	celda := func(h string, col, fila int, v any, st int) {
		n, err := excelize.CoordinatesToCellName(col, fila)
		ok(err)
		ok(x.SetCellValue(h, n, v))
		if st != 0 {
			ok(x.SetCellStyle(h, n, n, st))
		}
	}
	dia := func(v any) any {
		t, err := time.Parse(fFecha, texto(v))
		if err != nil {
			return ""
		}
		return t
	}
	imp := func(v any) float64 { return float64(entero(v)) / 100 }
	hoja := func(n string, anchos []float64, titulos ...string) {
		for i, t := range titulos {
			celda(n, i+1, 1, t, cab)
			c, _ := excelize.ColumnNumberToName(i + 1)
			ok(x.SetColWidth(n, c, c, anchos[i]))
		}
		ok(x.SetPanes(n, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}))
	}
	ok(x.SetSheetName("Sheet1", "Resumen"))
	ok(x.SetColWidth("Resumen", "A", "B", 28))
	ok(x.SetColWidth("Resumen", "C", "C", 16))
	celda("Resumen", 1, 1, entidad, 0)
	celda("Resumen", 1, 2, "Periodo: "+fechaES(inf["Desde"])+" a "+fechaES(inf["Hasta"]), 0)
	for i, k := range []string{"Ingresos", "Gastos", "Balance"} {
		celda("Resumen", 1, 4+i, k, 0)
		celda("Resumen", 3, 4+i, imp(inf[k]), eur)
	}
	for i, t := range []string{"Tipo", "Categoría", "Total"} {
		celda("Resumen", i+1, 8, t, cab)
	}
	f := 9
	for _, r := range inf["Categorias"].([]M) {
		celda("Resumen", 1, f, etiqueta("apunte", r["tipo"]), 0)
		celda("Resumen", 2, f, etiqueta("cateco", r["categoria"]), 0)
		celda("Resumen", 3, f, imp(r["total"]), eur)
		f++
	}
	celda("Resumen", 1, f+1, avisoContable, 0)

	for _, n := range []string{"Movimientos", "Donaciones en especie"} {
		_, err := x.NewSheet(n)
		ok(err)
	}
	h := "Movimientos"
	hoja(h, []float64{8, 12, 10, 22, 48, 16, 20, 18, 14, 30}, "Nº", "Fecha", "Tipo", "Categoría", "Concepto", "Medio", "Justificante", "Animal", "Importe", "Anulado")
	f = 2
	for _, r := range inf["Filas"].([]M) {
		n := imp(r["importe_cent"])
		if r["tipo"] == "gasto" {
			n = -n
		}
		nota := ""
		if r["anulado"] != "" {
			nota = fmt.Sprintf("Anulado (%s €): %v", strings.Replace(fmt.Sprintf("%.2f", n), ".", ",", 1), r["anulado_motivo"])
			n = 0 // no altera las sumas de quien trabaje con la hoja
		}
		for i, v := range []any{r["id"], dia(r["fecha"]), etiqueta("apunte", r["tipo"]), etiqueta("cateco", r["categoria"]), r["concepto"], etiqueta("medio", r["medio"]), r["justificante"], r["animal"], n, nota} {
			celda(h, i+1, f, v, map[int]int{1: fec, 8: eur}[i])
		}
		f++
	}
	ok(x.AutoFilter(h, fmt.Sprintf("A1:J%d", max(f-1, 1)), nil))
	h = "Donaciones en especie"
	hoja(h, []float64{12, 34, 20, 12, 12, 18, 40}, "Fecha", "Producto", "Categoría", "Cantidad", "Unidad", "Valor estimado", "Observaciones")
	f = 2
	for _, r := range inf["Especie"].([]M) {
		for i, v := range []any{dia(r["fecha"]), r["nombre"], etiqueta("categoria", r["categoria"]), r["cantidad"], r["unidad"], imp(r["coste_cent"]), r["notas"]} {
			celda(h, i+1, f, v, map[int]int{0: fec, 5: eur}[i])
		}
		f++
	}
	if fallo != nil {
		return nil, fallo
	}
	b, err := x.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func pdfEconomico(entidad string, inf M) ([]byte, error) {
	p := fpdf.New("P", "mm", "A4", "")
	tr := p.UnicodeTranslatorFromDescriptor("") // cp1252: castellano, catalán y €
	p.SetMargins(15, 15, 15)
	p.SetAutoPageBreak(true, 18)
	p.AliasNbPages("")
	p.SetFooterFunc(func() {
		p.SetY(-12)
		p.SetFont("Helvetica", "", 8)
		p.CellFormat(140, 5, tr(avisoContable), "", 0, "L", false, 0, "")
		p.CellFormat(40, 5, tr(fmt.Sprintf("Página %d de {nb}", p.PageNo())), "", 0, "R", false, 0, "")
	})
	p.AddPage()
	p.SetFont("Helvetica", "B", 17)
	p.CellFormat(0, 9, tr(entidad), "", 1, "L", false, 0, "")
	p.SetFont("Helvetica", "", 11)
	p.CellFormat(0, 6, tr("Informe económico del "+fechaES(inf["Desde"])+" al "+fechaES(inf["Hasta"])), "", 1, "L", false, 0, "")
	p.Ln(5)
	titulo := func(s string) {
		p.Ln(4)
		p.SetFont("Helvetica", "B", 12)
		p.CellFormat(0, 8, tr(s), "", 1, "L", false, 0, "")
	}
	corta := func(s string, ancho float64) string {
		s = tr(strings.Join(strings.Fields(s), " "))
		if p.GetStringWidth(s) <= ancho-2 {
			return s
		}
		for len(s) > 0 && p.GetStringWidth(s+"...") > ancho-2 { // s ya es cp1252: un byte por carácter
			s = s[:len(s)-1]
		}
		return s + "..."
	}
	fila := func(an []float64, al string, negrita bool, v ...string) {
		st := ""
		if negrita {
			st = "B"
		}
		p.SetFont("Helvetica", st, 9)
		for i, s := range v {
			p.CellFormat(an[i], 6, corta(s, an[i]), "B", 0, al[i:i+1], false, 0, "")
		}
		p.Ln(6)
	}
	an := []float64{130, 50}
	fila(an, "LR", false, "Ingresos", euros(inf["Ingresos"]))
	fila(an, "LR", false, "Gastos", euros(inf["Gastos"]))
	fila(an, "LR", true, "Balance de movimientos", euros(inf["Balance"]))
	titulo("Totales por categoría")
	an = []float64{40, 90, 50}
	fila(an, "LLR", true, "Tipo", "Categoría", "Total")
	for _, r := range inf["Categorias"].([]M) {
		fila(an, "LLR", false, etiqueta("apunte", r["tipo"]), etiqueta("cateco", r["categoria"]), euros(r["total"]))
	}
	for _, t := range [][2]string{{"ingreso", "Relación de ingresos"}, {"gasto", "Relación de gastos"}} {
		titulo(t[1])
		an = []float64{20, 78, 32, 26, 24}
		fila(an, "LLLLR", true, "Fecha", "Concepto", "Categoría", "Justificante", "Importe")
		for _, r := range inf["Filas"].([]M) {
			if r["tipo"] == t[0] && r["anulado"] == "" {
				fila(an, "LLLLR", false, fechaES(r["fecha"]), texto(r["concepto"]), etiqueta("cateco", r["categoria"]), texto(r["justificante"]), euros(r["importe_cent"]))
			}
		}
	}
	titulo("Donaciones en especie")
	an = []float64{20, 95, 35, 30}
	fila(an, "LLRR", true, "Fecha", "Producto", "Cantidad", "Valor estimado")
	for _, r := range inf["Especie"].([]M) {
		fila(an, "LLRR", false, fechaES(r["fecha"]), texto(r["nombre"]), cantidadES(r["cantidad"])+" "+texto(r["unidad"]), euros(r["coste_cent"]))
	}
	var b bytes.Buffer
	err := p.Output(&b)
	return b.Bytes(), err
}

func informes(c *Ctx) {
	d, h := c.periodo()
	hh := h + " 99"
	c.pinta("informes", "Informes", M{"Desde": d, "Hasta": h, "Periodos": periodosRapidos(), "Ocupacion": ocupacion(c.Q),
		"Movimiento": c.Filas(`SELECT especie,(SELECT count(*) FROM animales b WHERE b.especie=x.especie AND b.ingreso BETWEEN ? AND ?) entradas,
			(SELECT count(*) FROM animales b WHERE b.especie=x.especie AND b.salida BETWEEN ? AND ?) salidas,
			(SELECT count(*) FROM animales b WHERE b.especie=x.especie AND b.salida BETWEEN ? AND ? AND b.estado='adoptado') adoptados,
			(SELECT round(avg(julianday(b.salida)-julianday(b.ingreso)),0) FROM animales b WHERE b.especie=x.especie AND b.salida BETWEEN ? AND ?) estancia
			FROM (SELECT 'gato' especie UNION SELECT 'perro') x`, d, h, d, h, d, h, d, h),
		"Estados":    c.Filas("SELECT especie,estado,count(*) n FROM animales WHERE salida IS NULL GROUP BY especie,estado ORDER BY especie,n DESC"),
		"Adopciones": c.Filas("SELECT estado,count(*) n FROM adopciones WHERE creada BETWEEN ? AND ? GROUP BY estado ORDER BY n DESC", d, h),
		"Origenes":   c.Filas("SELECT CASE procedencia WHEN '' THEN 'Sin indicar' ELSE procedencia END origen,count(*) n FROM animales WHERE ingreso BETWEEN ? AND ? GROUP BY 1 ORDER BY n DESC LIMIT 15", d, h),
		// Gasto directo del animal más el valor de lo consumido del inventario a su nombre.
		"PorAnimal": c.Filas(`SELECT a.id,a.nombre,a.especie,CAST(round(sum(x.n)) AS INTEGER) total FROM (SELECT animal_id,importe_cent n FROM apuntes WHERE tipo='gasto' AND anulado IS NULL AND animal_id IS NOT NULL AND fecha BETWEEN ? AND ?
			UNION ALL SELECT s.animal_id,l.coste_cent*s.cantidad/l.cantidad FROM salidas s JOIN lotes l ON l.id=s.lote_id WHERE s.animal_id IS NOT NULL AND s.fecha BETWEEN ? AND ?) x JOIN animales a ON a.id=x.animal_id GROUP BY a.id ORDER BY total DESC LIMIT 50`, d, h, d, hh),
		"Consumo": c.Filas(`SELECT p.nombre,p.unidad,round(sum(CASE s.tipo WHEN 'consumo' THEN s.cantidad ELSE 0 END),3) consumo,round(sum(CASE s.tipo WHEN 'consumo' THEN 0 ELSE s.cantidad END),3) mermas FROM salidas s JOIN lotes l ON l.id=s.lote_id JOIN productos p ON p.id=l.producto_id
			WHERE s.fecha BETWEEN ? AND ? GROUP BY p.id ORDER BY p.nombre`, d, hh)})
}
