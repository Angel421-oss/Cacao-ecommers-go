// Package carrito gestiona las líneas de compra de un cliente.
package carrito

import (
	"errors"
	"fmt"

	"cacao-shop/internal/catalogo"
	"cacao-shop/internal/funcional"
	"cacao-shop/internal/inventario"
)

var ErrCarritoVacio = errors.New("el carrito está vacío")

// Linea representa un producto y su cantidad en quintales.
type Linea struct {
	producto *catalogo.Producto
	cantidad int
}

func (l Linea) Producto() *catalogo.Producto { return l.producto }
func (l Linea) Cantidad() int                { return l.cantidad }
func (l Linea) Subtotal() float64            { return float64(l.cantidad) * l.producto.PrecioQuintal() }

// Carrito pertenece a un cliente y acumula líneas.
type Carrito struct {
	cliente string
	lineas  []Linea
}

func Nuevo(cliente string) *Carrito { return &Carrito{cliente: cliente} }

func (c *Carrito) Cliente() string { return c.cliente }

// Lineas devuelve una copia para que nadie modifique el estado interno.
func (c *Carrito) Lineas() []Linea {
	copia := make([]Linea, len(c.lineas))
	copy(copia, c.lineas)
	return copia
}

// Agregar suma quintales al carrito, validando contra el stock.
// Si el producto ya está en el carrito, la comprobación considera lo ya agregado.
func (c *Carrito) Agregar(p *catalogo.Producto, qq int, inv *inventario.Inventario) error {
	if qq <= 0 {
		return fmt.Errorf("agregar %q: %w", p.ID(), inventario.ErrCantidadInvalida)
	}
	idx, yaEnCarrito := -1, 0
	for i, l := range c.lineas {
		if l.producto.ID() == p.ID() {
			idx, yaEnCarrito = i, l.cantidad
			break
		}
	}
	if inv.Disponible(p.ID()) < yaEnCarrito+qq {
		return fmt.Errorf("agregar %q (%d qq): %w", p.ID(), qq, inventario.ErrStockInsuficiente)
	}
	if idx >= 0 {
		c.lineas[idx].cantidad += qq
		return nil
	}
	c.lineas = append(c.lineas, Linea{producto: p, cantidad: qq})
	return nil
}

// Subtotal suma los subtotales de cada línea con Reducir.
func (c *Carrito) Subtotal() float64 {
	return funcional.Reducir(c.lineas, 0.0, func(acc float64, l Linea) float64 {
		return acc + l.Subtotal()
	})
}

// Quintales devuelve el total de quintales del carrito.
func (c *Carrito) Quintales() int {
	return funcional.Reducir(c.lineas, 0, func(acc int, l Linea) int {
		return acc + l.cantidad
	})
}

// Total aplica una función de descuento (puede ser nil).
func (c *Carrito) Total(descuento func(float64) float64) float64 {
	s := c.Subtotal()
	if descuento == nil {
		return s
	}
	return descuento(s)
}

// DescuentoPorcentaje es una fábrica de closures: captura pct y devuelve la función.
func DescuentoPorcentaje(pct float64) func(float64) float64 {
	return func(subtotal float64) float64 { return subtotal * (1 - pct/100) }
}