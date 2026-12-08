// Package pedidos orquesta el flujo de compra: reserva, cobro, envío y aviso.
package pedidos

import (
	"fmt"

	"cacao-shop/internal/carrito"
	"cacao-shop/internal/inventario"
	"cacao-shop/internal/logistica"
	"cacao-shop/internal/pagos"
)

// Notificador desacopla el canal de aviso (consola, email, WhatsApp...).
type Notificador interface {
	Notificar(destinatario, mensaje string)
}

// NotificadorConsola imprime los avisos en pantalla.
type NotificadorConsola struct{}

func (NotificadorConsola) Notificar(destinatario, mensaje string) {
	fmt.Printf("  [notificación → %s] %s\n", destinatario, mensaje)
}

// Recibo resume una compra exitosa.
type Recibo struct {
	Referencia string
	Total      float64
	Envio      *logistica.Envio
}

// Servicio depende solo de interfaces y del inventario.
type Servicio struct {
	inv      *inventario.Inventario
	pasarela pagos.Pasarela
	notif    Notificador
	envios   []*logistica.Envio
}

func NuevoServicio(inv *inventario.Inventario, p pagos.Pasarela, n Notificador) *Servicio {
	return &Servicio{inv: inv, pasarela: p, notif: n}
}

func (s *Servicio) Envios() []*logistica.Envio { return s.envios }

// Checkout ejecuta la compra de forma "todo o nada":
//  1. valida carrito y calcula el total (con envío y descuento);
//  2. reserva el stock de todas las líneas;
//  3. cobra; si algo falla, revierte las reservas con rollback;
//  4. crea el envío y notifica.
func (s *Servicio) Checkout(c *carrito.Carrito, zona string, descuento func(float64) float64) (*Recibo, error) {
	if len(c.Lineas()) == 0 {
		return nil, carrito.ErrCarritoVacio
	}
	costoEnvio, err := logistica.CostoEnvio(zona, c.Quintales())
	if err != nil {
		return nil, fmt.Errorf("checkout: %w", err)
	}
	total := c.Total(descuento) + costoEnvio

	// reservadas guarda lo ya descontado; el closure rollback lo lee al ejecutarse,
	// por eso ve la lista completa hasta el momento del fallo.
	var reservadas []carrito.Linea
	rollback := func() {
		for _, l := range reservadas {
			s.inv.Liberar(l.Producto().ID(), l.Cantidad())
		}
	}

	for _, l := range c.Lineas() {
		if err := s.inv.Reservar(l.Producto().ID(), l.Cantidad()); err != nil {
			rollback()
			return nil, fmt.Errorf("checkout: reserva: %w", err)
		}
		reservadas = append(reservadas, l)
	}

	ref, err := s.pasarela.Cobrar(c.Cliente(), total)
	if err != nil {
		rollback() // el pago falló: el stock vuelve a estar disponible
		return nil, fmt.Errorf("checkout: pago: %w", err)
	}

	envio := logistica.NuevoEnvio(fmt.Sprintf("ENV-%03d", len(s.envios)+1), c.Cliente(), zona, c.Quintales())
	s.envios = append(s.envios, envio)
	s.notif.Notificar(c.Cliente(), fmt.Sprintf("Pago %s por $%.2f confirmado. Envío %s creado.", ref, total, envio.ID()))
	return &Recibo{Referencia: ref, Total: total, Envio: envio}, nil
}