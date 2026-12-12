package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"cacao-shop/internal/admin"
	"cacao-shop/internal/carrito"
	"cacao-shop/internal/catalogo"
	"cacao-shop/internal/funcional"
	"cacao-shop/internal/inventario"
	"cacao-shop/internal/logistica"
	"cacao-shop/internal/pagos"
	"cacao-shop/internal/pedidos"
)

var errEnvioNoEncontrado = errors.New("envío no encontrado")

// Servidor agrupa las dependencias de los servicios web.
// net/http atiende cada petición en una goroutine distinta, y los map en memoria
// no son seguros para uso concurrente, así que mu serializa el acceso a los datos.
type Servidor struct {
	mu    sync.Mutex
	cat   *catalogo.Catalogo
	inv   *inventario.Inventario
	panel *admin.Panel
	svc   *pedidos.Servicio
}

func NuevoServidor(cat *catalogo.Catalogo, inv *inventario.Inventario,
	panel *admin.Panel, svc *pedidos.Servicio) *Servidor {
	return &Servidor{cat: cat, inv: inv, panel: panel, svc: svc}
}

// Rutas registra los endpoints. Desde Go 1.22 el patrón incluye el método HTTP,
// y {id} es un comodín que se lee con r.PathValue("id").
func (s *Servidor) Rutas() http.Handler {
	mux := http.NewServeMux()

	// Servicio 1: catálogo
	mux.HandleFunc("GET /api/productos", s.listarProductos)
	mux.HandleFunc("GET /api/productos/{id}", s.obtenerProducto)
	mux.HandleFunc("POST /api/productos", s.crearProducto)

	// Servicio 2: inventario
	mux.HandleFunc("GET /api/inventario/{id}", s.consultarStock)
	mux.HandleFunc("POST /api/inventario/{id}/reabastecer", s.reabastecer)

	// Servicio 3: logística
	mux.HandleFunc("GET /api/envios/cotizacion", s.cotizarEnvio)
	mux.HandleFunc("GET /api/envios", s.listarEnvios)
	mux.HandleFunc("POST /api/envios/{id}/avanzar", s.avanzarEnvio)

	// Servicio 4: pedidos (checkout)
	mux.HandleFunc("POST /api/pedidos", s.crearPedido)

	return conRegistro(mux)
}

// conRegistro es un middleware: una función que envuelve a un manejador
// para añadir comportamiento común (aquí, registrar cada petición).
func conRegistro(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		siguiente.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(inicio))
	})
}

// ---------- Utilidades comunes ----------

func escribirJSON(w http.ResponseWriter, estado int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("error al escribir la respuesta: %v", err)
	}
}

func escribirError(w http.ResponseWriter, estado int, err error) {
	escribirJSON(w, estado, map[string]string{"error": err.Error()})
}

// leerJSON decodifica el cuerpo de la petición. Limita su tamaño a 1 MB y
// rechaza campos desconocidos para detectar errores de escritura del cliente.
func leerJSON(w http.ResponseWriter, r *http.Request, destino any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return fmt.Errorf("JSON inválido: %w", err)
	}
	return nil
}

// estadoHTTP traduce errores de dominio a códigos de estado HTTP.
// errors.Is atraviesa los errores envueltos con %w.
func estadoHTTP(err error) int {
	switch {
	case errors.Is(err, catalogo.ErrProductoNoEncontrado):
		return http.StatusNotFound // 404
	case errors.Is(err, catalogo.ErrDatosInvalidos),
		errors.Is(err, inventario.ErrCantidadInvalida),
		errors.Is(err, logistica.ErrZonaDesconocida),
		errors.Is(err, carrito.ErrCarritoVacio),
		errors.Is(err, pagos.ErrMontoInvalido):
		return http.StatusBadRequest // 400
	case errors.Is(err, inventario.ErrStockInsuficiente),
		errors.Is(err, logistica.ErrEstadoFinal):
		return http.StatusConflict // 409
	case errors.Is(err, pagos.ErrPagoRechazado):
		return http.StatusPaymentRequired // 402
	default:
		return http.StatusInternalServerError // 500
	}
}

// ---------- Servicio 1: catálogo ----------

type productoDTO struct {
	ID            string  `json:"id"`
	Nombre        string  `json:"nombre"`
	Tipo          string  `json:"tipo"`
	PrecioQuintal float64 `json:"precio_quintal"`
	StockQQ       int     `json:"stock_qq"`
}

// aDTO convierte la entidad (con campos privados) en una estructura serializable.
// Debe llamarse con s.mu tomado, porque lee el inventario.
func (s *Servidor) aDTO(p *catalogo.Producto) productoDTO {
	return productoDTO{
		ID:            p.ID(),
		Nombre:        p.Nombre(),
		Tipo:          string(p.Tipo()),
		PrecioQuintal: p.PrecioQuintal(),
		StockQQ:       s.inv.Disponible(p.ID()),
	}
}

func (s *Servidor) listarProductos(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	escribirJSON(w, http.StatusOK, funcional.Mapear(s.cat.Listar(), s.aDTO))
}

func (s *Servidor) obtenerProducto(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.cat.Obtener(id)
	if err != nil {
		escribirError(w, estadoHTTP(err), err)
		return
	}
	escribirJSON(w, http.StatusOK, s.aDTO(p))
}

type crearProductoReq struct {
	ID            string  `json:"id"`
	Nombre        string  `json:"nombre"`
	Tipo          string  `json:"tipo"`
	PrecioQuintal float64 `json:"precio_quintal"`
}

func (s *Servidor) crearProducto(w http.ResponseWriter, r *http.Request) {
	var req crearProductoReq
	if err := leerJSON(w, r, &req); err != nil {
		escribirError(w, http.StatusBadRequest, err)
		return
	}
	// El constructor valida los datos (encapsulación).
	p, err := catalogo.NuevoProducto(req.ID, req.Nombre, catalogo.TipoCacao(req.Tipo), req.PrecioQuintal)
	if err != nil {
		escribirError(w, estadoHTTP(err), err)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.cat.Obtener(p.ID()); err == nil {
		escribirError(w, http.StatusConflict, fmt.Errorf("el producto %q ya existe", p.ID()))
		return
	}
	if err := s.cat.Agregar(p); err != nil {
		escribirError(w, estadoHTTP(err), err)
		return
	}
	w.Header().Set("Location", "/api/productos/"+p.ID())
	escribirJSON(w, http.StatusCreated, s.aDTO(p))
}

// ---------- Servicio 2: inventario ----------

type stockResp struct {
	ID           string `json:"id"`
	DisponibleQQ int    `json:"disponible_qq"`
}

func (s *Servidor) consultarStock(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.cat.Obtener(id); err != nil {
		escribirError(w, estadoHTTP(err), err)
		return
	}
	escribirJSON(w, http.StatusOK, stockResp{ID: id, DisponibleQQ: s.inv.Disponible(id)})
}

type reabastecerReq struct {
	Quintales int `json:"quintales"`
}

func (s *Servidor) reabastecer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req reabastecerReq
	if err := leerJSON(w, r, &req); err != nil {
		escribirError(w, http.StatusBadRequest, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.panel.Reabastecer(id, req.Quintales); err != nil {
		escribirError(w, estadoHTTP(err), err)
		return
	}
	escribirJSON(w, http.StatusOK, stockResp{ID: id, DisponibleQQ: s.inv.Disponible(id)})
}

// ---------- Servicio 3: logística ----------

type envioDTO struct {
	ID     string `json:"id"`
	Estado string `json:"estado"`
}

// cotizarEnvio no toca datos compartidos, así que no necesita el mutex.
func (s *Servidor) cotizarEnvio(w http.ResponseWriter, r *http.Request) {
	zona := r.URL.Query().Get("zona")
	qq, err := strconv.Atoi(r.URL.Query().Get("quintales"))
	if err != nil || qq <= 0 {
		escribirError(w, http.StatusBadRequest,
			errors.New("el parámetro 'quintales' debe ser un entero mayor que cero"))
		return
	}
	costo, err := logistica.CostoEnvio(zona, qq)
	if err != nil {
		escribirError(w, estadoHTTP(err), err)
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{
		"zona": zona, "quintales": qq, "costo_usd": costo,
	})
}

func (s *Servidor) listarEnvios(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lista := funcional.Mapear(s.svc.Envios(), func(e *logistica.Envio) envioDTO {
		return envioDTO{ID: e.ID(), Estado: e.Estado().String()}
	})
	escribirJSON(w, http.StatusOK, lista)
}

func (s *Servidor) avanzarEnvio(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range s.svc.Envios() {
		if e.ID() != id {
			continue
		}
		if err := e.Avanzar(); err != nil {
			escribirError(w, estadoHTTP(err), err)
			return
		}
		escribirJSON(w, http.StatusOK, envioDTO{ID: e.ID(), Estado: e.Estado().String()})
		return
	}
	escribirError(w, http.StatusNotFound, fmt.Errorf("envío %q: %w", id, errEnvioNoEncontrado))
}

// ---------- Servicio 4: pedidos ----------

type itemReq struct {
	ProductoID string `json:"producto_id"`
	Quintales  int    `json:"quintales"`
}

type pedidoReq struct {
	Cliente      string    `json:"cliente"`
	Zona         string    `json:"zona"`
	DescuentoPct float64   `json:"descuento_pct"`
	Items        []itemReq `json:"items"`
}

func (s *Servidor) crearPedido(w http.ResponseWriter, r *http.Request) {
	var req pedidoReq
	if err := leerJSON(w, r, &req); err != nil {
		escribirError(w, http.StatusBadRequest, err)
		return
	}
	if strings.TrimSpace(req.Cliente) == "" {
		escribirError(w, http.StatusBadRequest, errors.New("el campo 'cliente' es obligatorio"))
		return
	}
	if req.DescuentoPct < 0 || req.DescuentoPct > 100 {
		escribirError(w, http.StatusBadRequest, errors.New("'descuento_pct' debe estar entre 0 y 100"))
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Se arma el carrito con los ítems recibidos; Agregar valida el stock.
	c := carrito.Nuevo(req.Cliente)
	for _, it := range req.Items {
		p, err := s.cat.Obtener(it.ProductoID)
		if err != nil {
			escribirError(w, estadoHTTP(err), err)
			return
		}
		if err := c.Agregar(p, it.Quintales, s.inv); err != nil {
			escribirError(w, estadoHTTP(err), err)
			return
		}
	}

	// El descuento es un closure; si no hay descuento se pasa nil.
	var descuento func(float64) float64
	if req.DescuentoPct > 0 {
		descuento = carrito.DescuentoPorcentaje(req.DescuentoPct)
	}

	// Checkout reserva el stock, cobra y, si algo falla, hace rollback.
	recibo, err := s.svc.Checkout(c, req.Zona, descuento)
	if err != nil {
		escribirError(w, estadoHTTP(err), err)
		return
	}
	escribirJSON(w, http.StatusCreated, map[string]any{
		"referencia":   recibo.Referencia,
		"total_usd":    recibo.Total,
		"envio_id":     recibo.Envio.ID(),
		"estado_envio": recibo.Envio.Estado().String(),
	})
}