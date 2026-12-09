
package api

import (
	"net/http"
	"sync"

	"restaugest/categorias"
	"restaugest/clientes"
	"restaugest/empleados"
	"restaugest/inventario"
	"restaugest/pagos"
	"restaugest/pedidos"
	"restaugest/productos"
	"restaugest/reportes"
)

// Servidor administra los servicios web y los gestores
// correspondientes a los ocho modulos de RestauGest.
type Servidor struct {
	mux   *http.ServeMux
	mutex sync.Mutex

	clientes   *clientes.GestorClientes
	empleados  *empleados.GestorEmpleados
	categorias *categorias.GestorCategorias
	productos  *productos.GestorProductos
	inventario *inventario.GestorInventario
	pedidos    *pedidos.GestorPedidos
	pagos      *pagos.GestorPagos
	reportes   *reportes.GestorReportes
}

// NewServidor inicializa los gestores respetando sus dependencias
// y configura las rutas HTTP del sistema.
func NewServidor() *Servidor {
	gestorClientes := clientes.NewGestorClientes()
	gestorEmpleados := empleados.NewGestorEmpleados()
	gestorCategorias := categorias.NewGestorCategorias()

	gestorProductos := productos.NewGestorProductos(
		gestorCategorias,
	)

	gestorInventario := inventario.NewGestorInventario(
		gestorProductos,
	)

	gestorPedidos := pedidos.NewGestorPedidos(
		gestorClientes,
		gestorProductos,
		gestorInventario,
	)

	gestorPagos := pagos.NewGestorPagos(
		gestorPedidos,
	)

	gestorReportes := reportes.NewGestorReportes(
		gestorPagos,
	)

	s := &Servidor{
		mux:        http.NewServeMux(),
		clientes:   gestorClientes,
		empleados:  gestorEmpleados,
		categorias: gestorCategorias,
		productos:  gestorProductos,
		inventario: gestorInventario,
		pedidos:    gestorPedidos,
		pagos:      gestorPagos,
		reportes:   gestorReportes,
	}

	s.registrarRutas()

	return s
}

// ServeHTTP permite que Servidor implemente la interfaz http.Handler.
func (s *Servidor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

// registrarRutas configura los servicios disponibles en la API.
func (s *Servidor) registrarRutas() {
	// Servicios generales.
	s.mux.HandleFunc("GET /{$}", s.inicio)
	s.mux.HandleFunc("GET /salud", s.salud)

	// Servicios del modulo de clientes.
	s.mux.HandleFunc("POST /clientes", s.registrarCliente)
	s.mux.HandleFunc("GET /clientes/{id}", s.consultarCliente)

	// Servicios del modulo de empleados.
	s.mux.HandleFunc("POST /empleados", s.registrarEmpleado)
	s.mux.HandleFunc("GET /empleados/{id}", s.consultarEmpleado)

	// Servicios del modulo de categorias.
	s.mux.HandleFunc("POST /categorias", s.crearCategoria)
	s.mux.HandleFunc("GET /categorias", s.listarCategorias)

	// Servicios del modulo de productos.
	s.mux.HandleFunc("POST /productos", s.agregarProducto)
	s.mux.HandleFunc("GET /productos", s.listarProductos)

	// Servicios del modulo de inventario.
	s.mux.HandleFunc("POST /inventario", s.registrarStock)
	s.mux.HandleFunc("GET /inventario/{id}", s.consultarStock)
	s.mux.HandleFunc("PUT /inventario/{id}", s.actualizarStock)

	// Servicios del modulo de pedidos.
	s.mux.HandleFunc("POST /pedidos", s.crearPedido)
	s.mux.HandleFunc("GET /pedidos/{id}", s.consultarPedido)

	// Servicios del modulo de pagos.
	s.mux.HandleFunc("POST /pagos", s.registrarPago)
	s.mux.HandleFunc("GET /pagos/{id}", s.consultarPago)

	// Servicio del modulo de reportes.
	s.mux.HandleFunc("GET /reportes/ventas", s.generarReporteVentas)
}

// inicio proporciona informacion general sobre la API.
func (s *Servidor) inicio(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, map[string]string{
		"sistema": "RestauGest",
		"tipo":    "API REST",
		"version": "1.0",
		"estado":  "activo",
	})
}

// salud permite verificar la disponibilidad del servidor.
func (s *Servidor) salud(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, map[string]string{
		"estado":  "ok",
		"mensaje": "Servidor RestauGest funcionando correctamente",
	})
}
