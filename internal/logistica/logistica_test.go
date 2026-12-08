package logistica

import (
	"errors"
	"testing"
)

//prueba orienteda a tablas, el estilo idiomático de Go
func TestCostoEnvio(t *testing.T) {
	casos := []struct {
		nombre string
		zona  string
		qq int
		esperado float64
		err error
	}{
		{"quito", "quito", 10, 80, nil},
		{"puerto", "puerto", 2, 50, nil},
		{"zona invalida", "marte", 1, 0, ErrZonaDesconocida},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := CostoEnvio(c.zona, c.qq)
			if !errors.Is(err, c.err) {
				t.Fatalf("error esperado %v, obtenido %v", c.err, err)

			}
			if got != c.esperado {
				t.Errorf("esperado %.2f, obtenido %.2f", c.esperado, got)
			}
		})
	}
}