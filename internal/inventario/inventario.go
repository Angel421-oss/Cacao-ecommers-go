// Package inventario controla el stock disponible, medido en quintales enteros.
package inventario

import (
	"errors"
	"fmt"
)

var (
	ErrStockInsuficiente = errors.New("stock insuficiente")
	ErrCantidadInvalida  = errors.New("cantidad inválida")
)

// Inventario guarda el stock por ID de producto (campo privado).
type Inventario struct {
	stock map[string]int
}

func Nuevo() *Inventario { return &Inventario{stock: make(map[string]int)} }

// Ingresar suma quintales al stock.
func (i *Inventario) Ingresar(id string, qq int) error {
	if qq <= 0 {
		return fmt.Errorf("ingresar %q (%d qq): %w", id, qq, ErrCantidadInvalida)
	}
	i.stock[id] += qq
	return nil
}

func (i *Inventario) Disponible(id string) int { return i.stock[id] }

// Reservar descuenta stock si alcanza; si no, devuelve ErrStockInsuficiente envuelto.
func (i *Inventario) Reservar(id string, qq int) error {
	if qq <= 0 {
		return fmt.Errorf("reservar %q (%d qq): %w", id, qq, ErrCantidadInvalida)
	}
	if disp := i.stock[id]; disp < qq {
		return fmt.Errorf("producto %q: pedido %d qq, disponible %d qq: %w", id, qq, disp, ErrStockInsuficiente)
	}
	i.stock[id] -= qq
	return nil
}

// Liberar devuelve stock reservado (se usa en el rollback del checkout).
func (i *Inventario) Liberar(id string, qq int) { i.stock[id] += qq }