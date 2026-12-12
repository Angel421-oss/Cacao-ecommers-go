package main

import (
	"errors"
	"log"
	"net/http"
	"time"

	"cacao-shop/internal/admin"
	"cacao-shop/internal/api"
	"cacao-shop/internal/catalogo"
	"cacao-shop/internal/inventario"
	"cacao-shop/internal/pagos"
	"cacao-shop/internal/pedidos"
)

func main() {
	cat := catalogo.NuevoCatalogo(catalogo.NuevoRepoMemoria())
	inv := inventario.Nuevo()
	panel := admin.NuevoPanel(cat, inv)
	svc := pedidos.NuevoServicio(inv, pagos.NuevaTransferencia(10000), pedidos.NotificadorConsola{})

	sembrar(cat, panel)

	srv := api.NuevoServidor(cat, inv, panel, svc)
	servidor := &http.Server{
		Addr:              ":8080",
		Handler:           srv.Rutas(),
		ReadHeaderTimeout: 5 * time.Second, // evita conexiones que nunca terminan de enviar cabeceras
	}

	log.Println("API escuchando en http://localhost:8080")
	if err := servidor.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

// sembrar carga datos iniciales para poder probar los servicios.
func sembrar(cat *catalogo.Catalogo, panel *admin.Panel) {
	datos := []struct {
		id, nombre string
		tipo       catalogo.TipoCacao
		precio     float64
		stock      int
	}{
		{"CAC-001", "Cacao Fino de Aroma", catalogo.FinoDeAroma, 185, 40},
		{"CAC-002", "Cacao CCN51", catalogo.CCN51, 140, 100},
	}
	for _, d := range datos {
		p, err := catalogo.NuevoProducto(d.id, d.nombre, d.tipo, d.precio)
		if err != nil {
			log.Fatal(err)
		}
		if err := cat.Agregar(p); err != nil {
			log.Fatal(err)
		}
		if err := panel.Reabastecer(d.id, d.stock); err != nil {
			log.Fatal(err)
		}
	}
}