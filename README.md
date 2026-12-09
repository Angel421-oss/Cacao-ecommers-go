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



## Arquitectura

El proyecto sigue una arquitectura por capas dentro de un único módulo de Go (`cacao-shop`).
Cada módulo del negocio es un paquete propio dentro de `internal/`, y los programas ejecutables
viven en `cmd/`.

### Estructura de carpetas

```
cacao-shop/
├── go.mod
├── README.md
├── LICENCIA
├── .gitignore
├── cmd/
│   ├── fundamentos/main.go   # Fase 1: sintaxis, control, funciones y closures
│   └── tienda/main.go        # Fase 2: sistema completo (punto de composición)
└── internal/
    ├── funcional/            # Filtrar, Mapear, Reducir (genéricas)
    ├── catalogo/             # Producto, Repositorio (interface), Catalogo
    ├── inventario/           # Stock: ingresar, reservar, liberar
    ├── carrito/              # Líneas, subtotal, descuentos (closures)
    ├── pagos/                # Pasarela (interface) y Transferencia
    ├── logistica/            # Costo de envío por zona y estados del envío
    ├── admin/                # Panel: reabastecer, cambiar precio, reporte
    └── pedidos/              # Checkout, Notificador (interface), rollback
```

### Paquetes y responsabilidades

| Paquete | Responsabilidad | Depende de |
|---|---|---|
| `funcional` | Funciones de orden superior genéricas | (ninguno) |
| `catalogo` | Productos y su almacenamiento | `funcional` |
| `inventario` | Control de stock en quintales | (ninguno) |
| `carrito` | Líneas de compra y totales | `catalogo`, `inventario`, `funcional` |
| `pagos` | Cobro mediante una pasarela | (ninguno) |
| `logistica` | Tarifas y seguimiento de envíos | (ninguno) |
| `admin` | Operaciones del administrador | `catalogo`, `inventario`, `funcional` |
| `pedidos` | Orquesta el flujo de compra | `carrito`, `inventario`, `logistica`, `pagos` |

### Diagrama de dependencias

```mermaid
graph TD
    tienda["cmd/tienda"] --> pedidos
    tienda --> admin
    tienda --> carrito
    tienda --> catalogo
    pedidos --> carrito
    pedidos --> inventario
    pedidos --> logistica
    pedidos --> pagos
    carrito --> catalogo
    carrito --> inventario
    carrito --> funcional
    admin --> catalogo
    admin --> inventario
    admin --> funcional
    catalogo --> funcional
```

Las dependencias van en una sola dirección y no hay ciclos. `funcional` es la base y `cmd/tienda`
es la capa superior que conecta todo.

### Decisiones de diseño

- **Interfaces para desacoplar:** `catalogo.Repositorio` (almacenamiento), `pagos.Pasarela` (cobro)
  y `pedidos.Notificador` (avisos). Hoy usan implementaciones en memoria o de consola, y se pueden
  sustituir (por ejemplo, por SQL Server) sin modificar el resto del código.
- **Encapsulación:** los campos son privados, se crean con constructores `Nuevo...` que validan y se
  modifican mediante métodos.
- **Errores:** errores centinela con `errors.New`, envueltos con `fmt.Errorf("...%w")` y comprobados
  con `errors.Is`.
- **Checkout "todo o nada":** el servicio `pedidos` reserva el stock, cobra y, si algo falla,
  revierte las reservas (rollback).
- **`internal/`:** impide que otros proyectos importen estos paquetes, y deja claro que son
  detalles internos de la aplicación.