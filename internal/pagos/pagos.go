// Pakage pagos define la pasarela de cobro y una implementacion simulada.
package pagos

import (
	"errors"
	"fmt"
)

var(
	ErrMontoInvalido = errors.New("monto invalido")
	ErrPagoRechazado = errors.New("pago rechazado")
)

//Pasarela abstrae el medio de cobro (transferencia, tarjeta, etc)
type Pasarela interface {
	Cobrar(cliente string, monto float64) (referencia string, err error)
}

//tranferencia simula una transferencia bacaria con un limite por operacion
type Transferencia struct{
	limite float64
	secuencia int64
}

func NuevaTransferencia (limite float64) *Transferencia {
	return &Transferencia{limite: limite}
}

func (t *Transferencia) Cobrar(cliente string, monto float64) (string, error) {
	if monto <= 0 {
		return "", fmt.Errorf("cobro a %s: %w", cliente, ErrMontoInvalido)
	}
	if monto > t.limite {
		return "", fmt.Errorf("cobro a %s por $%.2f supera el limite de $%.2f: %w", cliente, monto, t.limite, ErrPagoRechazado)
	}
	t.secuencia++
	return fmt.Sprintf("TFR-%04d", t.secuencia), nil
}

