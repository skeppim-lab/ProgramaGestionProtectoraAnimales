package app

import (
	"fmt"
	"math"
)

func (a *App) rutasInventario() {
	a.ruta("GET /inventario", todos, func(c *Ctx) {
		p := existencias(c.Q)
		var total int64
		for _, x := range p {
			total += entero(x["valor"])
		}
		c.pinta("inventario", "Inventario", M{"Filas": p, "Valor": total, "Espacios": c.Filas("SELECT id,codigo,nombre FROM espacios WHERE activo=1 ORDER BY codigo"),
			"Animales": c.Filas("SELECT id,nombre FROM animales WHERE salida IS NULL ORDER BY nombre")})
	})
	a.ruta("POST /productos", admin, func(c *Ctx) {
		id := c.inserta("productos", c.leeProducto())
		c.audita("crear", "productos", id, "%s", c.f("nombre"))
		c.ir(fmt.Sprintf("/productos/%d", id), "Producto creado. Registra ahora su primera entrada.")
	})
	a.ruta("GET /productos/{id}", todos, func(c *Ctx) {
		p := c.producto()
		c.pinta("producto", p["nombre"].(string), M{"P": p, "Lotes": c.Filas("SELECT l.*,coalesce(u.nombre,'') autor FROM lotes l LEFT JOIN usuarios u ON u.id=l.usuario_id WHERE producto_id=? ORDER BY l.fecha DESC,l.id DESC LIMIT 200", c.id()),
			"Salidas": c.Filas(`SELECT s.*,l.origen,l.lote,l.fecha entrada,coalesce(e.codigo,'') espacio,coalesce(a.nombre,'') animal,coalesce(u.nombre,'') autor FROM salidas s JOIN lotes l ON l.id=s.lote_id
				LEFT JOIN espacios e ON e.id=s.espacio_id LEFT JOIN animales a ON a.id=s.animal_id LEFT JOIN usuarios u ON u.id=s.usuario_id WHERE l.producto_id=? ORDER BY s.fecha DESC,s.id DESC LIMIT 200`, c.id())})
	})
	a.ruta("POST /productos/{id}", admin, func(c *Ctx) {
		c.actualiza("productos", c.id(), c.producto(), c.leeProducto())
		c.ir(fmt.Sprintf("/productos/%d", c.id()), "Producto guardado")
	})
	a.ruta("POST /productos/{id}/entrada", admin, func(c *Ctx) {
		p, origen := c.producto(), c.op("origen", "entrada")
		c.entradaStock(p, origen, c.cantidad("cantidad", "cantidad", true))
		c.ir(fmt.Sprintf("/productos/%d", c.id()), "Entrada registrada")
	})
	a.ruta("POST /consumos", todos, func(c *Ctx) {
		p := c.hay(c.Fila("SELECT * FROM productos WHERE id=? AND activo=1", c.num("producto")), "ese producto")
		tipo := c.op("tipo", "salidastock")
		if tipo != "consumo" {
			c.soloAdmin()
			c.req("notas", "motivo")
		}
		animal, espacio := c.num("animal"), c.num("espacio")
		if tipo == "consumo" && p["categoria"] == "veterinaria" {
			c.exige(animal != 0, "El material veterinario se registra por animal: elige a quién se destina.")
		}
		c.exige(tipo != "consumo" || animal != 0 || espacio != 0, "Indica la zona o el animal al que se destina.")
		n := c.cantidad("cantidad", "cantidad", true)
		c.saleStock(p, n, M{"tipo": tipo, "fecha": ahora(), "espacio_id": nulo(espacio), "animal_id": nulo(animal), "notas": c.f("notas"), "usuario_id": c.u.ID})
		c.audita("salida de inventario", "productos", entero(p["id"]), "%s: %s %s", etiqueta("salidastock", tipo), cantidadES(n), p["unidad"])
		c.ir("/inventario", fmt.Sprintf("Salida registrada: %s %s de %s", cantidadES(n), p["unidad"], p["nombre"]))
	})
	a.ruta("GET /pedidos", todos, func(c *Ctx) {
		c.pinta("pedidos", "Lista de pedidos", M{"Filas": c.Filas(`SELECT o.*,p.nombre,p.unidad,p.categoria,p.especie,p.minimo,coalesce((SELECT sum(restante) FROM lotes l WHERE l.producto_id=p.id),0) stock FROM pedidos o JOIN productos p ON p.id=o.producto_id
			WHERE o.estado IN('pendiente','solicitado') ORDER BY CASE prioridad WHEN 'urgente' THEN 0 WHEN 'alta' THEN 1 WHEN 'normal' THEN 2 ELSE 3 END,p.nombre`),
			"Cerrados":  c.Filas("SELECT o.*,p.nombre,p.unidad FROM pedidos o JOIN productos p ON p.id=o.producto_id WHERE o.estado IN('recibido','cancelado') ORDER BY o.id DESC LIMIT 50"),
			"Productos": existencias(c.Q)})
	})
	a.ruta("POST /pedidos", admin, func(c *Ctx) {
		p := c.hay(c.Fila("SELECT * FROM productos WHERE id=? AND activo=1", c.num("producto")), "ese producto")
		id := c.inserta("pedidos", M{"producto_id": p["id"], "cantidad": c.cantidad("cantidad", "cantidad", true), "prioridad": c.op("prioridad", "prioridad"), "notas": c.f("notas"), "creado": hoy(), "usuario_id": c.u.ID})
		c.audita("crear", "pedidos", id, "%s", p["nombre"])
		c.ir("/pedidos", "Añadido a la lista")
	})
	a.ruta("POST /pedidos/reponer", admin, func(c *Ctx) {
		n := 0
		for _, p := range existencias(c.Q) {
			if decimal(p["recomendada"]) <= 0 || c.Int("SELECT count(*) FROM pedidos WHERE producto_id=? AND estado IN('pendiente','solicitado')", p["id"]) > 0 {
				continue
			}
			pr := "alta"
			if decimal(p["stock"]) <= 0 {
				pr = "urgente"
			}
			c.inserta("pedidos", M{"producto_id": p["id"], "cantidad": p["recomendada"], "prioridad": pr, "creado": hoy(), "usuario_id": c.u.ID})
			n++
		}
		c.exige(n > 0, "No falta nada por añadir: todo está sobre el mínimo o ya en la lista.")
		c.audita("generar lista", "pedidos", 0, "%d productos", n)
		c.ir("/pedidos", fmt.Sprintf("Productos añadidos: %d", n))
	})
	a.ruta("POST /pedidos/{id}", admin, func(c *Ctx) {
		o := c.hay(c.Fila("SELECT * FROM pedidos WHERE id=? AND estado IN('pendiente','solicitado')", c.id()), "ese pedido abierto")
		switch c.f("accion") {
		case "solicitar":
			c.exige(o["estado"] == "pendiente", "El pedido ya estaba solicitado.")
			c.Exec("UPDATE pedidos SET estado='solicitado' WHERE id=?", c.id())
			c.ir("/pedidos", "Marcado como solicitado")
		case "cancelar":
			c.Exec("UPDATE pedidos SET estado='cancelado' WHERE id=?", c.id())
			c.ir("/pedidos", "Pedido cancelado")
		case "recibir": // admite recepción parcial
			p := c.Fila("SELECT * FROM productos WHERE id=?", o["producto_id"])
			n := c.cantidad("cantidad", "cantidad recibida", true)
			c.entradaStock(p, "compra", n)
			total := redondea(decimal(o["recibido"]) + n)
			estado := "solicitado"
			if total >= decimal(o["cantidad"]) {
				estado = "recibido"
			}
			c.Exec("UPDATE pedidos SET recibido=?,estado=? WHERE id=?", total, estado, c.id())
			c.ir("/pedidos", "Recepción registrada en el inventario")
		default:
			c.falla("Elige una acción.")
		}
		c.audita(c.f("accion"), "pedidos", c.id(), "")
	})
}

func redondea(n float64) float64 { return math.Round(n*1000) / 1000 }

func (c *Ctx) producto() M {
	return c.hay(c.Fila(`SELECT p.*,coalesce((SELECT sum(restante) FROM lotes l WHERE l.producto_id=p.id),0) stock FROM productos p WHERE id=?`, c.id()), "ese producto")
}
func (c *Ctx) leeProducto() M {
	return M{"nombre": c.req("nombre", "nombre"), "categoria": c.op("categoria", "categoria"), "especie": c.op("especie", "especieesp"), "unidad": c.req("unidad", "unidad"),
		"minimo": c.cantidad("minimo", "stock mínimo", false), "ubicacion": c.f("ubicacion")}
}

// existencias calcula stock, valor y cantidad recomendada (hasta el doble del mínimo).
func existencias(q Q) []M {
	r := q.Filas(`SELECT p.*,round(coalesce(sum(l.restante),0),3) stock,round(coalesce(sum(CASE WHEN l.origen='donacion' THEN l.restante END),0),3) donado,
		CAST(round(coalesce(sum(l.coste_cent*l.restante/l.cantidad),0)) AS INTEGER) valor,min(CASE WHEN l.restante>0 THEN l.caducidad END) caducidad
		FROM productos p LEFT JOIN lotes l ON l.producto_id=p.id WHERE p.activo=1 GROUP BY p.id ORDER BY p.categoria,p.nombre`)
	for _, p := range r {
		s, m := decimal(p["stock"]), decimal(p["minimo"])
		p["bajo"] = s < m || (m > 0 && s <= 0)
		p["recomendada"] = 0.0
		if p["bajo"].(bool) {
			p["recomendada"] = redondea(2*m - s)
		}
	}
	return r
}

// entradaStock crea un lote. Una compra con importe genera además su gasto.
func (c *Ctx) entradaStock(p M, origen string, n float64) {
	f, coste := c.fechaPasada("fecha", "fecha"), c.centimos("importe", "importe total")
	lote := c.inserta("lotes", M{"producto_id": p["id"], "origen": origen, "fecha": f, "cantidad": n, "restante": n, "coste_cent": coste, "lote": c.f("lote"),
		"caducidad": nulo(c.fecha("caducidad", "caducidad")), "condicion": c.f("condicion"), "notas": c.f("notas"), "usuario_id": c.u.ID})
	if origen == "compra" && coste > 0 {
		cat := texto(p["categoria"])
		c.inserta("apuntes", M{"tipo": "gasto", "fecha": f, "importe_cent": coste, "categoria": cat, "concepto": fmt.Sprintf("Compra: %s %s de %s", cantidadES(n), p["unidad"], p["nombre"]),
			"medio": c.op("medio", "medio"), "justificante": c.f("justificante"), "lote_id": lote, "creado": ahora(), "usuario_id": c.u.ID})
	}
	c.audita("entrada de inventario", "productos", entero(p["id"]), "%s: %s %s", etiqueta("entrada", origen), cantidadES(n), p["unidad"])
}

// saleStock descuenta primero lo que antes caduca y guarda de qué lote sale cada
// cantidad, para poder seguir el recorrido de cada producto.
func (c *Ctx) saleStock(p M, n float64, v M) {
	resta := n
	for _, l := range c.Filas("SELECT id,restante FROM lotes WHERE producto_id=? AND restante>0 ORDER BY caducidad IS NULL,caducidad,fecha,id", p["id"]) {
		if resta <= 0 {
			break
		}
		usa := math.Min(resta, decimal(l["restante"]))
		c.Exec("UPDATE lotes SET restante=? WHERE id=?", redondea(decimal(l["restante"])-usa), l["id"])
		fila := M{"lote_id": l["id"], "cantidad": redondea(usa)}
		for k, x := range v {
			fila[k] = x
		}
		c.inserta("salidas", fila)
		resta = redondea(resta - usa)
	}
	c.exige(resta <= 0, "No hay suficiente: quedan %s %s de %s.", cantidadES(n-resta), p["unidad"], p["nombre"])
}
