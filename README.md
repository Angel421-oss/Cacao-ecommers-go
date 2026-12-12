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

  ## Servicios web (API REST)
  Además de la aplicación de consola, el sistema expone sus módulos como **servicios web REST**, que
cualquier cliente (navegador, aplicación móvil u otro sistema) puede consumir por HTTP.
### ¿Qué es un servicio web y cómo se genera en GO?
Un servicio web es una funcionalidad de la aplicación expuesta por red. El cliente envía una
petición HTTP y recibe una respuesta en un formato estándar, en este caso **JSON**.

| Estilo | Formato | Uso habitual |
|---|---|---|
| **REST** | JSON sobre HTTP | El más común en web y móvil (el que usa este proyecto) |
| **SOAP** | XML | Entornos empresariales antiguos, con contratos WSDL |
| **gRPC** | Protocol Buffers sobre HTTP/2 | Comunicación interna entre microservicios |

Conceptos de REST aplicados:

- **Recursos y URL:** cada elemento tiene una dirección, por ejemplo `/api/productos/CAC-001`.
- **Verbos HTTP:** `GET` consulta y `POST` crea o ejecuta una acción.
- **Códigos de estado:** indican el resultado (`200`, `201`, `400`, `402`, `404`, `409`, `500`).
- **Sin estado:** cada petición lleva toda la información necesaria.

**Implementación:** se usa únicamente la librería estándar de Go, sin frameworks ni paquetes de terceros:

- `net/http`: servidor y enrutador (`ServeMux`). Desde Go 1.22 permite patrones con método HTTP
  y comodines, como `GET /api/productos/{id}`, y el valor se lee con `r.PathValue("id")`.
- `encoding/json`: convierte structs a JSON y JSON a structs.
- `sync`: un `Mutex` protege los datos en memoria, porque cada petición se atiende en su propia goroutine.

Los errores de dominio (`ErrStockInsuficiente`, `ErrProductoNoEncontrado`, etc.) se traducen a
códigos HTTP con `errors.Is`, que atraviesa los errores envueltos con `%w`.
### los 4 servicios implementados

| Servicio | Método y ruta | Descripción |
|---|---|---|
| **1. Catálogo** | `GET /api/productos` | Lista los productos con su stock |
| | `GET /api/productos/{id}` | Consulta un producto |
| | `POST /api/productos` | Crea un producto |
| **2. Inventario** | `GET /api/inventario/{id}` | Consulta el stock en quintales |
| | `POST /api/inventario/{id}/reabastecer` | Ingresa quintales al inventario |
| **3. Logística** | `GET /api/envios/cotizacion?zona=&quintales=` | Calcula el costo de envío |
| | `GET /api/envios` | Lista los envíos y su estado |
| | `POST /api/envios/{id}/avanzar` | Avanza el estado del envío |
| **4. Pedidos** | `POST /api/pedidos` | Ejecuta el checkout completo |

#### 1. Catálogo

`GET /api/productos` devuelve:

```json
[
  {"id":"CAC-001","nombre":"Cacao Fino de Aroma","tipo":"Fino de aroma","precio_quintal":185,"stock_qq":40},
  {"id":"CAC-002","nombre":"Cacao CCN51","tipo":"CCN51","precio_quintal":140,"stock_qq":100}
]
```

`POST /api/productos` recibe y responde con código `201`:

```json
{"id":"CAC-003","nombre":"Cacao Organico","tipo":"Fino de aroma","precio_quintal":210}
```

#### 2. Inventario

`GET /api/inventario/CAC-001`:

```json
{"id":"CAC-001","disponible_qq":40}
```

`POST /api/inventario/CAC-003/reabastecer` con el cuerpo `{"quintales":25}`:

```json
{"id":"CAC-003","disponible_qq":25}
```

#### 3. Logística

`GET /api/envios/cotizacion?zona=costa&quintales=10`:

```json
{"costo_usd":150,"quintales":10,"zona":"costa"}
```

`GET /api/envios`:

```json
[{"id":"ENV-001","estado":"Preparando"}]
```

`POST /api/envios/ENV-001/avanzar`:

```json
{"id":"ENV-001","estado":"En tránsito"}
```

Tarifas por quintal: `quito` y `sierra` $8, `costa` $15, `puerto` y `exportacion` $25.

#### 4. Pedidos (checkout)

`POST /api/pedidos`:

```json
{
  "cliente": "Exportadora Andes",
  "zona": "puerto",
  "descuento_pct": 5,
  "items": [
    {"producto_id": "CAC-001", "quintales": 10},
    {"producto_id": "CAC-002", "quintales": 20}
  ]
}
```

Respuesta con código `201`:

```json
{"envio_id":"ENV-001","estado_envio":"Preparando","referencia":"TRF-0001","total_usd":5167.5}
```

El servicio reserva el stock, cobra mediante la pasarela y crea el envío. Si el pago falla, devuelve
el stock al inventario (rollback).

### Códigos de error

Todos los errores se devuelven como `{"error":"mensaje"}`.

| Código | Cuándo ocurre |
|---|---|
| `400` | Datos inválidos, zona desconocida o carrito vacío |
| `402` | Pago rechazado |
| `404` | Producto o envío inexistente |
| `405` | Método no permitido para esa ruta (lo responde el enrutador) |
| `409` | Stock insuficiente, producto repetido o envío ya entregado |

### Cómo ejecutar y probar

Terminal 1 (el servidor queda corriendo):

```bash
go run ./cmd/api
```

Terminal 2 (PowerShell):

```powershell
Invoke-RestMethod http://localhost:8080/api/productos
Invoke-RestMethod "http://localhost:8080/api/envios/cotizacion?zona=costa&quintales=10"
Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/pedidos -ContentType "application/json" -Body '{"cliente":"Exportadora Andes","zona":"puerto","descuento_pct":5,"items":[{"producto_id":"CAC-001","quintales":10},{"producto_id":"CAC-002","quintales":20}]}'
```

El servidor escucha en `http://localhost:8080` y registra cada petición en consola mediante un middleware.

### Limitaciones y mejoras futuras

- Los datos están en memoria y se pierden al detener el servidor. Se puede migrar a SQL Server
  implementando la interface `catalogo.Repositorio`.
- No hay autenticación. Se podría añadir con un middleware de tokens.
- No hay pruebas automáticas de los endpoints; se pueden escribir con `net/http/httptest`.

### Referencias

- The Go Team (Amsterdam, J.). (2024, 13 de febrero). *Routing Enhancements for Go 1.22*. The Go Blog. https://go.dev/blog/routing-enhancements
- Documentación del paquete `net/http`: https://pkg.go.dev/net/http
- Fielding, R. T. (2000). *Architectural Styles and the Design of Network-based Software Architectures* (tesis doctoral). Universidad de California, Irvine.