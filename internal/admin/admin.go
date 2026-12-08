//package admin agrupa las operaciones del administrador.
package admin

import(
	"fmt"
	"strings"

	"cacao-shop/internal/catalogo"
	"cacao-shop/internal/funcional"
	"cacao-shop/internal/inventario"
)

//panel coordina catalogo e inventario para tareas administrativas.
type Panel struct {
	cat *catalogo.Catalogo
	inv *inventario.Inventario
}

func NuevoPanel(cat *catalogo.Catalogo, inv *inventario.Inventario) *Panel {
	return &Panel{cat: cat, inv: inv}
}

//reabastecer varifica que el producto exista antes de ingresar stock.
func (p *Panel) Reabastecer(id string, qq int) error{
	if _, err := p.cat.Obtener(id); err != nil {
		return fmt.Errorf("reabastecer: %w", err)
	}
	return p.inv.Ingresar(id, qq)
}
func (p *Panel) CambiaPrecio(id string, precio float64) error {
	prod, err := p.cat.Obtener(id)
	if err != nil {
		return fmt.Errorf("cambiar precio: %w", err)
	}
	return prod.EstablecerPrecio(precio)
}
//reporte arma un texto con el stock u el valor total del inventario
func (p *Panel) Reporte() string {
	productos := p.cat.Listar()
	lineas := funcional.Mapear(productos, func(pr *catalogo.Producto) string {
		return fmt.Sprintf("%-8s %-22s  stock: %3d qq", pr.ID(), pr.Nombre(), p.inv.Disponible(pr.ID()))

	})
	valor := funcional.Reducir(productos, 0.0, func(acc float64, pr *catalogo.Producto) float64 {
		return acc + float64(p.inv.Disponible(pr.ID())) *pr.PrecioQuintal()
	})
	return strings.Join(lineas, "\n") + fmt.Sprintf("\nValor total del inventario: $%.2f", valor)
}