# Cacao-ecommers-go
Sistema de gestión para la venta de cacao por quintales desarrollado en Go
## ¿Como funciona?

 Es una aplicacion de consola que simula una tienda de cacao que vende por quintales (qq)
 todo se guarda en memoria, y el programa recorre un flujo de compra completo:

1. **Catálogo e inventario:** se cargan dos productos (fino de aroma y CCN51) con su precio por quintal y su stock inicial.
2. **Carrito:** el cliente agrega quintales. El sistema valida que haya stocksificiente.
3. **Pago:** calcula el total (subtotal, descuento y envío por zona), reserva el stock de todas las lineas y cobra mediante la pasarela de pagos.
4. **Rollback:** si falla el pago o la reserva, el stock vuelve a quedar disponible. la compra es todo o nada"
5. **Envío:** se crea un envío qiue avanza por los estados preparando, en tránsito y entregado.
6. **Notificación y reporte:** se avisa al cliente y el panel de admionistración muestra el stock y el valor del inventario.

## Ejecución

    go run ./cmd/fundamentos
    go run ./cmd/tienda
    go run ./...
