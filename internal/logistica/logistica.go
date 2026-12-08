// Package logistica calcula costos de envío y sigue el estado de cada envío
package logistica

import(
	"errors"
	"fmt"
	"strings"
	"time"
)

var(
	ErrZonaDesconocida  = errors.New("zona de envío desconocida")
	ErrEstadoFinal      = errors.New("el envíoya fue entregado")
)
//estado es un enumerado idiomático en Go: tipo propio + iota.
type Estado int

const (
	Preparando Estado = iota
	EnTransito
	Entregado
)

func (e Estado) String() string {
	switch e {
	case Preparando:
		return "Preparando"
	case EnTransito:
		return "En tránsito"
	case Entregado:
		return "Entregado"
	default:
		return "Desconocido"
	}
}

// costoEnvio calcula tarifa por quintal segun la zona
func CostoEnvio(zona string, qq int) (float64, error) {
	var tarifa float64
	switch strings. ToLower(strings.TrimSpace(zona)) {
	case "quito", "sierra":
		tarifa = 8
	case "costa":
		tarifa = 15
	case "puerto", "exportacion":
		tarifa = 25
	default:
		return 0, fmt.Errorf("zona %q: %w", zona, ErrZonaDesconocida)

	}
	return tarifa * float64(qq), nil 
}

//envio es la entidad de seguimiento logistica
type Envio struct {
	id         string
	cliente    string
	zona       string 
	quintales  int
	estado     Estado
	creado     time.Time
}

func NuevoEnvio(id, cliente, zona string, qq int) *Envio {
	return &Envio{id: id, cliente: cliente, zona: zona, quintales: qq, estado: Preparando, creado: time.Now()}

}
func (e *Envio) ID() string   { return e.id }
func (e *Envio) Estado() Estado { return e.estado }

//avanzar pasa al siguiente estado; falla si ya está entregado-
func (e *Envio) Avanzar() error {
	if e.estado == Entregado {
		return fmt.Errorf("Envio %s: %w", e.id, ErrEstadoFinal)
	}
	e.estado++
	return nil
}
func (e *Envio) String() string {
	return fmt.Sprintf("%s | %s | %d qq a %s | %s", e.id, e.cliente, e.quintales, e.zona, e.estado)
}
