package catalogo

import (
	"errors"
	"fmt"
	"strings"
)

type TipoCacao string

const (
	FinoDeAroma TipoCacao = "Fino de aroma"
	CCN51       TipoCacao = "CCN51"
)

//Errores centinela: los llamadores los compran con errors.Is.
var (
	ErrDatosInvalidos       = errors.New("datos de producto inválidos")
	ErrProductoNoEncontrado = errors.New("Producto no encontrado")
)
// producto es la entidad del catálogo (equivale a una "clase")
// sus campos son privados: solo se modifican mediante métodos que validan
type Producto struct {
	id             string
	nombre         string
	tipo           TipoCacao
	precioQuintal  float64  //Dolares por quintal
}

// NuevoProducto es el constructor; valida antes de crear la entidad.
func NuevoProducto(id, nombre string, tipo TipoCacao, precioQuintal float64) (*Producto, error){
	if strings.TrimSpace(id) == "" || strings.TrimSpace(nombre) == "" {
		return  nil, fmt.Errorf("%w: id y nombre son obligatorios", ErrDatosInvalidos)
	}
	if precioQuintal <= 0 {
		return nil, fmt.Errorf("%w: el precio debe ser mayor que cero", ErrDatosInvalidos)
	}
	return &Producto{id: id, nombre: nombre, tipo: tipo, precioQuintal: precioQuintal}, nil

}
// Getters (exportados) para leer los campos privados.
func (p *Producto) ID() string                  { return p.id}
func (p *Producto) Nombre()string               {return p.nombre}
func (p *Producto) Tipo() TipoCacao             {return p.tipo}
func (p *Producto) PrecioQuintal() float64      {return p.precioQuintal}

// establecer precio es un setter con validación
func (p *Producto) EstablecerPrecio(nuevo float64) error {
	if nuevo <= 0 {
		return fmt.Errorf("%w: el precio debe ser mayor que cero", ErrDatosInvalidos)

	}
	p.precioQuintal = nuevo
	return nil
}

func (p *Producto) String() string {
	return fmt.Sprintf("[%s] %s (%s) - $%.2f/qq", p.id, p.nombre, p.tipo, p.precioQuintal)
}