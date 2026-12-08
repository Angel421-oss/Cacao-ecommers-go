package main

import (
	"errors"
	"fmt"
	"log"

	"cacao-shop/internal/admin"
	"cacao-shop/internal/carrito"
	"cacao-shop/internal/catalogo"
	"cacao-shop/internal/inventario"
	"cacao-shop/internal/logistica"
	"cacao-shop/internal/pagos"
	"cacao-shop/internal/pedidos"
)

func main() {
	// Composición: aquí se eligen las implementaciones concretas de cada interface.
	cat := catalogo.NuevoCatalogo(catalogo.NuevoRepoMemoria())
	inv := inventario.Nuevo()
	panel := admin.NuevoPanel(cat, inv)
	svc := pedidos.NuevoServicio(inv, pagos.NuevaTransferencia(10000), pedidos.NotificadorConsola{})

	semilla := []struct {
		id, nombre string
		tipo       catalogo.TipoCacao
		precio     float64
		stock      int
	}{
		{"CAC-001", "Cacao Fino de Aroma", catalogo.FinoDeAroma, 185, 40},
		{"CAC-002", "Cacao CCN51", catalogo.CCN51, 140, 100},
	}
	for _, s := range semilla {
		p, err := catalogo.NuevoProducto(s.id, s.nombre, s.tipo, s.precio)
		if err != nil {
			log.Fatal(err)
		}
		if err := cat.Agregar(p); err != nil {
			log.Fatal(err)
		}
		if err := panel.Reabastecer(s.id, s.stock); err != nil {
			log.Fatal(err)
		}
	}

	fmt.Println("=== Reporte inicial ===")
	fmt.Println(panel.Reporte())

	p1, _ := cat.Obtener("CAC-001")
	p2, _ := cat.Obtener("CAC-002")

	// Compra exitosa
	fmt.Println("\n=== Compra 1 (exitosa) ===")
	c1 := carrito.Nuevo("Exportadora Andes")
	if err := c1.Agregar(p1, 10, inv); err != nil {
		log.Fatal(err)
	}
	if err := c1.Agregar(p2, 20, inv); err != nil {
		log.Fatal(err)
	}
	recibo, err := svc.Checkout(c1, "puerto", carrito.DescuentoPorcentaje(5))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Recibo %s, total $%.2f\n", recibo.Referencia, recibo.Total)

	// Error: stock insuficiente
	fmt.Println("\n=== Error: stock insuficiente ===")
	c2 := carrito.Nuevo("Cliente Mayorista")
	if err := c2.Agregar(p2, 500, inv); err != nil {
		fmt.Println("Error:", err)
		fmt.Println("¿Es stock insuficiente?", errors.Is(err, inventario.ErrStockInsuficiente))
	}

	// Error: zona desconocida
	fmt.Println("\n=== Error: zona desconocida ===")
	_ = c2.Agregar(p2, 5, inv)
	if _, err := svc.Checkout(c2, "marte", nil); err != nil {
		fmt.Println("Error:", err)
		fmt.Println("¿Es zona desconocida?", errors.Is(err, logistica.ErrZonaDesconocida))
	}

	// Error: pago rechazado con rollback de stock
	fmt.Println("\n=== Error: pago rechazado (rollback) ===")
	c3 := carrito.Nuevo("Comprador Grande")
	if err := c3.Agregar(p2, 70, inv); err != nil {
		log.Fatal(err)
	}
	before := inv.Disponible("CAC-002")
	if _, err := svc.Checkout(c3, "puerto", nil); err != nil {
		fmt.Println("Error:", err)
		fmt.Println("¿Pago rechazado?", errors.Is(err, pagos.ErrPagoRechazado))
	}
	fmt.Printf("Stock CAC-002 antes: %d qq, después: %d qq (sin cambios)\n", before, inv.Disponible("CAC-002"))

	// Logística: avanzar el envío hasta el final
	fmt.Println("\n=== Seguimiento del envío ===")
	envio := svc.Envios()[0]
	for i := 0; i < 3; i++ {
		if err := envio.Avanzar(); err != nil {
			fmt.Println("Error:", err)
			break
		}
		fmt.Println(envio)
	}

	fmt.Println("\n=== Reporte final ===")
	fmt.Println(panel.Reporte())
}