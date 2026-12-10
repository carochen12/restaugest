
package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Cliente de pruebas de aceptacion.
type clienteAceptacion struct {
	url     string
	cliente *http.Client
}

// nuevoClienteAceptacion inicia un servidor HTTP
// independiente para cada escenario de aceptacion.
func nuevoClienteAceptacion(t *testing.T) *clienteAceptacion {
	t.Helper()

	servidor := httptest.NewServer(NewServidor())

	t.Cleanup(servidor.Close)

	return &clienteAceptacion{
		url: servidor.URL,
		cliente: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// solicitud ejecuta una solicitud HTTP real y verifica
// el estado y formato JSON de la respuesta.
func (c *clienteAceptacion) solicitud(
	t *testing.T,
	metodo string,
	ruta string,
	datos any,
	estadoEsperado int,
	destino any,
) {
	t.Helper()

	var cuerpo bytes.Buffer

	if datos != nil {
		if err := json.NewEncoder(&cuerpo).Encode(datos); err != nil {
			t.Fatal(err)
		}
	}

	peticion, err := http.NewRequest(
		metodo,
		c.url+ruta,
		&cuerpo,
	)

	if err != nil {
		t.Fatal(err)
	}

	peticion.Header.Set(
		"Content-Type",
		"application/json",
	)

	respuesta, err := c.cliente.Do(peticion)

	if err != nil {
		t.Fatal(err)
	}

	defer respuesta.Body.Close()

	contenido, err := io.ReadAll(respuesta.Body)

	if err != nil {
		t.Fatal(err)
	}

	if respuesta.StatusCode != estadoEsperado {
		t.Fatalf(
			"%s %s: esperado HTTP %d, obtenido HTTP %d. Respuesta: %s",
			metodo,
			ruta,
			estadoEsperado,
			respuesta.StatusCode,
			contenido,
		)
	}

	if respuesta.Header.Get("Content-Type") !=
		"application/json; charset=utf-8" {
		t.Fatal("Tipo de contenido incorrecto")
	}

	if !json.Valid(contenido) {
		t.Fatalf("Respuesta JSON invalida: %s", contenido)
	}

	if destino != nil {
		if err := json.Unmarshal(contenido, destino); err != nil {
			t.Fatal(err)
		}
	}

	t.Logf(
		"%s %s -> HTTP %d",
		metodo,
		ruta,
		respuesta.StatusCode,
	)
}

// registrarCliente registra un cliente de prueba.
func (c *clienteAceptacion) registrarCliente(t *testing.T) {
	t.Helper()

	c.solicitud(
		t,
		http.MethodPost,
		"/clientes",
		SolicitudCliente{
			Nombre:   "Ana Perez",
			Telefono: "0991234567",
			Correo:   "ana@example.com",
		},
		http.StatusCreated,
		nil,
	)
}

// registrarEmpleado registra un empleado.
func (c *clienteAceptacion) registrarEmpleado(t *testing.T) {
	t.Helper()

	c.solicitud(
		t,
		http.MethodPost,
		"/empleados",
		SolicitudEmpleado{
			Nombre:  "Juan Martinez",
			Cargo:   "Chef",
			Salario: 850,
		},
		http.StatusCreated,
		nil,
	)
}

// crearCategoria registra una categoria.
func (c *clienteAceptacion) crearCategoria(
	t *testing.T,
	nombre string,
	descripcion string,
) {
	t.Helper()

	c.solicitud(
		t,
		http.MethodPost,
		"/categorias",
		SolicitudCategoria{
			Nombre:      nombre,
			Descripcion: descripcion,
		},
		http.StatusCreated,
		nil,
	)
}

// agregarProducto registra un producto.
func (c *clienteAceptacion) agregarProducto(
	t *testing.T,
	nombre string,
	precio float64,
	categoriaID int,
) {
	t.Helper()

	c.solicitud(
		t,
		http.MethodPost,
		"/productos",
		SolicitudProducto{
			Nombre:      nombre,
			Precio:      precio,
			CategoriaID: categoriaID,
		},
		http.StatusCreated,
		nil,
	)
}

// registrarInventario establece las existencias iniciales.
func (c *clienteAceptacion) registrarInventario(
	t *testing.T,
	productoID int,
	cantidad int,
) {
	t.Helper()

	c.solicitud(
		t,
		http.MethodPost,
		"/inventario",
		map[string]int{
			"producto_id": productoID,
			"cantidad":    cantidad,
		},
		http.StatusCreated,
		nil,
	)
}

// verificarStock comprueba las existencias de un producto.
func (c *clienteAceptacion) verificarStock(
	t *testing.T,
	productoID int,
	cantidad int,
) {
	t.Helper()

	var datos RespuestaInventario

	c.solicitud(
		t,
		http.MethodGet,
		fmt.Sprintf("/inventario/%d", productoID),
		nil,
		http.StatusOK,
		&datos,
	)

	if datos.ProductoID != productoID ||
		datos.Cantidad != cantidad {
		t.Fatalf(
			"Stock esperado: %d; obtenido: %d",
			cantidad,
			datos.Cantidad,
		)
	}
}

// crearPedido registra un pedido.
func (c *clienteAceptacion) crearPedido(
	t *testing.T,
	clienteID int,
	productoID int,
	cantidad int,
	estado int,
) {
	t.Helper()

	c.solicitud(
		t,
		http.MethodPost,
		"/pedidos",
		SolicitudPedido{
			ClienteID:  clienteID,
			ProductoID: productoID,
			Cantidad:   cantidad,
		},
		estado,
		nil,
	)
}

// registrarPago registra un pago.
func (c *clienteAceptacion) registrarPago(
	t *testing.T,
	pedidoID int,
	monto float64,
	metodo string,
	estado int,
) {
	t.Helper()

	c.solicitud(
		t,
		http.MethodPost,
		"/pagos",
		SolicitudPago{
			PedidoID: pedidoID,
			Monto:    monto,
			Metodo:   metodo,
		},
		estado,
		nil,
	)
}

// consultarReporte obtiene las ventas de un intervalo
// que incluye la fecha actual.
func (c *clienteAceptacion) consultarReporte(
	t *testing.T,
) RespuestaReporteVentas {
	t.Helper()

	ahora := time.Now()

	inicio := ahora.AddDate(0, 0, -1).
		Format("2006-01-02")

	fin := ahora.AddDate(0, 0, 1).
		Format("2006-01-02")

	var datos RespuestaReporteVentas

	c.solicitud(
		t,
		http.MethodGet,
		rutaReportePrueba(inicio, fin),
		nil,
		http.StatusOK,
		&datos,
	)

	return datos
}

// verificarReporte comprueba los resultados economicos.
func (c *clienteAceptacion) verificarReporte(
	t *testing.T,
	cantidad int,
	total float64,
	promedio float64,
	efectivo float64,
	tarjeta float64,
	transferencia float64,
) {
	t.Helper()

	datos := c.consultarReporte(t)

	if datos.CantidadPagos != cantidad {
		t.Fatalf(
			"Pagos esperados: %d; obtenidos: %d",
			cantidad,
			datos.CantidadPagos,
		)
	}

	verificarMonto := func(
		campo string,
		obtenido float64,
		esperado float64,
	) {
		t.Helper()

		if math.Abs(obtenido-esperado) > 0.000001 {
			t.Errorf(
				"%s esperado: %.2f; obtenido: %.2f",
				campo,
				esperado,
				obtenido,
			)
		}
	}

	verificarMonto(
		"Total",
		datos.TotalVentas,
		total,
	)

	verificarMonto(
		"Promedio",
		datos.PromedioVenta,
		promedio,
	)

	metodos := map[string]float64{
		"efectivo":      efectivo,
		"tarjeta":       tarjeta,
		"transferencia": transferencia,
	}

	if len(datos.TotalPorMetodo) != 3 {
		t.Fatal("Cantidad incorrecta de metodos de pago")
	}

	for metodo, esperado := range metodos {
		obtenido, existe := datos.TotalPorMetodo[metodo]

		if !existe {
			t.Fatalf("Metodo inexistente: %s", metodo)
		}

		verificarMonto(
			metodo,
			obtenido,
			esperado,
		)
	}

	t.Logf(
		"Reporte validado: %d pagos, total $%.2f",
		cantidad,
		total,
	)
}

// prepararAceptacion configura un restaurante basico.
func prepararAceptacion(
	t *testing.T,
	stock int,
) *clienteAceptacion {
	t.Helper()

	c := nuevoClienteAceptacion(t)

	c.registrarCliente(t)

	c.crearCategoria(
		t,
		"Platos fuertes",
		"Platos principales",
	)

	c.agregarProducto(
		t,
		"Pollo a la plancha",
		10.50,
		1,
	)

	c.registrarInventario(
		t,
		1,
		stock,
	)

	return c
}

// PA-01: Flujo completo de operaciones del restaurante.
func TestAceptacionFlujoCompleto(t *testing.T) {

	c := nuevoClienteAceptacion(t)

	// Verificar disponibilidad del servidor.
	c.solicitud(
		t,
		http.MethodGet,
		"/",
		nil,
		http.StatusOK,
		nil,
	)

	c.solicitud(
		t,
		http.MethodGet,
		"/salud",
		nil,
		http.StatusOK,
		nil,
	)

	// Modulo de clientes.
	c.registrarCliente(t)

	var cliente RespuestaCliente

	c.solicitud(
		t,
		http.MethodGet,
		"/clientes/1",
		nil,
		http.StatusOK,
		&cliente,
	)

	if cliente.ID != 1 ||
		cliente.Nombre != "Ana Perez" ||
		cliente.Telefono != "0991234567" ||
		cliente.Correo != "ana@example.com" {
		t.Fatal("Datos del cliente incorrectos")
	}

	// Modulo de empleados.
	c.registrarEmpleado(t)

	var empleado RespuestaEmpleado

	c.solicitud(
		t,
		http.MethodGet,
		"/empleados/1",
		nil,
		http.StatusOK,
		&empleado,
	)

	if empleado.ID != 1 ||
		empleado.Nombre != "Juan Martinez" ||
		empleado.Cargo != "Chef" ||
		empleado.Salario != 850 {
		t.Fatal("Datos del empleado incorrectos")
	}

	// Modulo de categorias.
	c.crearCategoria(
		t,
		"Entradas",
		"Entradas del restaurante",
	)

	c.crearCategoria(
		t,
		"Platos fuertes",
		"Platos principales",
	)

	c.crearCategoria(
		t,
		"Bebidas",
		"Bebidas del restaurante",
	)

	c.crearCategoria(
		t,
		"Postres",
		"Postres del restaurante",
	)

	var categorias RespuestaCategorias

	c.solicitud(
		t,
		http.MethodGet,
		"/categorias",
		nil,
		http.StatusOK,
		&categorias,
	)

	if categorias.Cantidad != 4 ||
		len(categorias.Categorias) != 4 {
		t.Fatal("Listado de categorias incorrecto")
	}

	// Modulo de productos.
	c.agregarProducto(t, "Ensalada Cesar", 5.50, 1)
	c.agregarProducto(t, "Pollo a la plancha", 10.50, 2)
	c.agregarProducto(t, "Jugo de naranja", 3.00, 3)
	c.agregarProducto(t, "Tiramisu", 4.50, 4)

	var productos RespuestaProductos

	c.solicitud(
		t,
		http.MethodGet,
		"/productos",
		nil,
		http.StatusOK,
		&productos,
	)

	if productos.Cantidad != 4 ||
		len(productos.Productos) != 4 {
		t.Fatal("Listado de productos incorrecto")
	}

	// Modulo de inventario.
	c.registrarInventario(t, 1, 20)
	c.registrarInventario(t, 2, 30)
	c.registrarInventario(t, 3, 50)
	c.registrarInventario(t, 4, 15)

	var inventario RespuestaInventario

	c.solicitud(
		t,
		http.MethodPut,
		"/inventario/2",
		map[string]int{
			"cantidad": 40,
		},
		http.StatusOK,
		&inventario,
	)

	if inventario.ProductoID != 2 ||
		inventario.Cantidad != 40 {
		t.Fatal("Actualizacion de inventario incorrecta")
	}

	c.verificarStock(t, 2, 40)

	// Modulo de pedidos.
	c.crearPedido(t, 1, 2, 2, http.StatusCreated)
	c.crearPedido(t, 1, 3, 3, http.StatusCreated)
	c.crearPedido(t, 1, 4, 1, http.StatusCreated)

	totales := []float64{
		21.00,
		9.00,
		4.50,
	}

	productosEsperados := []int{2, 3, 4}
	cantidadesEsperadas := []int{2, 3, 1}
	preciosEsperados := []float64{10.50, 3.00, 4.50}

	for i, total := range totales {

		var pedido RespuestaPedido

		c.solicitud(
			t,
			http.MethodGet,
			fmt.Sprintf("/pedidos/%d", i+1),
			nil,
			http.StatusOK,
			&pedido,
		)

		if pedido.ID != i+1 ||
			pedido.ClienteID != 1 ||
			pedido.ProductoID != productosEsperados[i] ||
			pedido.Cantidad != cantidadesEsperadas[i] ||
			pedido.PrecioUnitario != preciosEsperados[i] ||
			pedido.Total != total ||
			pedido.Fecha.IsZero() {
			t.Fatal("Datos del pedido incorrectos")
		}
	}

	// Comprobar descuento de inventario.
	c.verificarStock(t, 1, 20)
	c.verificarStock(t, 2, 38)
	c.verificarStock(t, 3, 47)
	c.verificarStock(t, 4, 14)

	// Modulo de pagos.
	c.registrarPago(
		t, 1, 21.00, "efectivo", http.StatusCreated,
	)

	c.registrarPago(
		t, 2, 9.00, "tarjeta", http.StatusCreated,
	)

	c.registrarPago(
		t, 3, 4.50, "transferencia", http.StatusCreated,
	)

	metodos := []string{
		"Efectivo",
		"Tarjeta",
		"Transferencia",
	}

	for i, metodo := range metodos {

		var pago RespuestaPago

		c.solicitud(
			t,
			http.MethodGet,
			fmt.Sprintf("/pagos/%d", i+1),
			nil,
			http.StatusOK,
			&pago,
		)

		if pago.ID != i+1 ||
			pago.PedidoID != i+1 ||
			pago.Monto != totales[i] ||
			pago.Metodo != metodo ||
			pago.Fecha.IsZero() {
			t.Fatal("Datos del pago incorrectos")
		}
	}

	// Modulo de reportes.
	c.verificarReporte(
		t,
		3,
		34.50,
		11.50,
		21.00,
		9.00,
		4.50,
	)

	t.Log("PA-01: Flujo completo aprobado")
}

// PA-02: Prevencion de pedidos superiores al inventario.
func TestAceptacionStockInsuficiente(t *testing.T) {

	c := prepararAceptacion(t, 5)

	c.crearPedido(
		t, 1, 1, 3, http.StatusCreated,
	)

	c.verificarStock(t, 1, 2)

	c.crearPedido(
		t, 1, 1, 3, http.StatusBadRequest,
	)

	c.verificarStock(t, 1, 2)

	c.crearPedido(
		t, 1, 1, 2, http.StatusCreated,
	)

	c.verificarStock(t, 1, 0)

	c.crearPedido(
		t, 1, 1, 1, http.StatusBadRequest,
	)

	c.verificarStock(t, 1, 0)

	c.solicitud(
		t,
		http.MethodGet,
		"/pedidos/3",
		nil,
		http.StatusNotFound,
		nil,
	)

	t.Log("PA-02: Control de inventario aprobado")
}

// PA-03: Prevencion de pagos duplicados.
func TestAceptacionPagosDuplicados(t *testing.T) {

	c := prepararAceptacion(t, 20)

	c.crearPedido(
		t, 1, 1, 2, http.StatusCreated,
	)

	c.registrarPago(
		t, 1, 21.00, "efectivo", http.StatusCreated,
	)

	c.registrarPago(
		t, 1, 21.00, "tarjeta", http.StatusBadRequest,
	)

	c.registrarPago(
		t, 1, 21.00, "transferencia", http.StatusBadRequest,
	)

	c.solicitud(
		t,
		http.MethodGet,
		"/pagos/2",
		nil,
		http.StatusNotFound,
		nil,
	)

	c.verificarReporte(
		t, 1, 21.00, 21.00, 21.00, 0, 0,
	)

	t.Log("PA-03: Prevencion de pagos duplicados aprobada")
}

// PA-04: Validacion de datos incorrectos.
func TestAceptacionDatosInvalidos(t *testing.T) {

	c := prepararAceptacion(t, 20)

	casos := []struct {
		nombre string
		metodo string
		ruta   string
		datos  any
		estado int
	}{
		{
			"Cliente invalido",
			http.MethodPost,
			"/clientes",
			SolicitudCliente{
				Nombre:   "12345",
				Telefono: "123",
				Correo:   "correo-invalido",
			},
			http.StatusBadRequest,
		},
		{
			"Empleado con salario negativo",
			http.MethodPost,
			"/empleados",
			SolicitudEmpleado{
				Nombre:  "Juan Martinez",
				Cargo:   "Chef",
				Salario: -850,
			},
			http.StatusBadRequest,
		},
		{
			"Categoria vacia",
			http.MethodPost,
			"/categorias",
			SolicitudCategoria{
				Nombre:      "",
				Descripcion: "Descripcion",
			},
			http.StatusBadRequest,
		},
		{
			"Producto con precio negativo",
			http.MethodPost,
			"/productos",
			SolicitudProducto{
				Nombre:      "Producto invalido",
				Precio:      -10,
				CategoriaID: 1,
			},
			http.StatusBadRequest,
		},
		{
			"Stock negativo",
			http.MethodPut,
			"/inventario/1",
			map[string]int{
				"cantidad": -5,
			},
			http.StatusBadRequest,
		},
		{
			"Pedido con cliente inexistente",
			http.MethodPost,
			"/pedidos",
			SolicitudPedido{
				ClienteID:  99,
				ProductoID: 1,
				Cantidad:   1,
			},
			http.StatusBadRequest,
		},
		{
			"Pago de pedido inexistente",
			http.MethodPost,
			"/pagos",
			SolicitudPago{
				PedidoID: 99,
				Monto:    10.50,
				Metodo:   "efectivo",
			},
			http.StatusBadRequest,
		},
		{
			"Reporte con fechas invertidas",
			http.MethodGet,
			rutaReportePrueba(
				"2026-12-31",
				"2026-01-01",
			),
			nil,
			http.StatusBadRequest,
		},
		{
			"Cliente inexistente",
			http.MethodGet,
			"/clientes/99",
			nil,
			http.StatusNotFound,
		},
		{
			"Identificador incorrecto",
			http.MethodGet,
			"/clientes/abc",
			nil,
			http.StatusBadRequest,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {

			var respuesta RespuestaError

			c.solicitud(
				t,
				caso.metodo,
				caso.ruta,
				caso.datos,
				caso.estado,
				&respuesta,
			)

			if respuesta.Error == "" {
				t.Fatal("Mensaje de error vacio")
			}
		})
	}

	c.verificarStock(t, 1, 20)

	c.verificarReporte(
		t, 0, 0, 0, 0, 0, 0,
	)

	t.Log("PA-04: Validacion de datos aprobada")
}

// PA-05: Generacion de reportes de ventas.
func TestAceptacionReportesVentas(t *testing.T) {

	c := prepararAceptacion(t, 30)

	for i := 0; i < 3; i++ {
		c.crearPedido(
			t, 1, 1, i+1, http.StatusCreated,
		)
	}

	c.registrarPago(
		t, 1, 10.50, "efectivo", http.StatusCreated,
	)

	c.registrarPago(
		t, 2, 21.00, "tarjeta", http.StatusCreated,
	)

	c.registrarPago(
		t, 3, 31.50, "transferencia", http.StatusCreated,
	)

	c.verificarReporte(
		t,
		3,
		63.00,
		21.00,
		10.50,
		21.00,
		31.50,
	)

	// Consultar un periodo anterior sin ventas.
	ahora := time.Now()

	inicio := ahora.AddDate(0, -2, 0).
		Format("2006-01-02")

	fin := ahora.AddDate(0, 0, -1).
		Format("2006-01-02")

	var reporte RespuestaReporteVentas

	c.solicitud(
		t,
		http.MethodGet,
		rutaReportePrueba(inicio, fin),
		nil,
		http.StatusOK,
		&reporte,
	)

	if reporte.CantidadPagos != 0 ||
		reporte.TotalVentas != 0 ||
		reporte.PromedioVenta != 0 {
		t.Fatal("El periodo anterior debe estar vacio")
	}

	c.verificarStock(t, 1, 24)

	t.Log("PA-05: Reportes de ventas aprobados")
}

// PA-06: Actualizacion y reposicion de inventario.
func TestAceptacionReposicionInventario(t *testing.T) {

	c := prepararAceptacion(t, 10)

	c.crearPedido(
		t, 1, 1, 4, http.StatusCreated,
	)

	c.verificarStock(t, 1, 6)

	c.solicitud(
		t,
		http.MethodPut,
		"/inventario/1",
		map[string]int{
			"cantidad": 25,
		},
		http.StatusOK,
		nil,
	)

	c.verificarStock(t, 1, 25)

	c.crearPedido(
		t, 1, 1, 5, http.StatusCreated,
	)

	c.verificarStock(t, 1, 20)

	c.solicitud(
		t,
		http.MethodPut,
		"/inventario/1",
		map[string]int{
			"cantidad": -10,
		},
		http.StatusBadRequest,
		nil,
	)

	c.verificarStock(t, 1, 20)

	t.Log("PA-06: Reposicion de inventario aprobada")
}

// PA-07: Exclusion de pedidos pendientes de pago.
func TestAceptacionPedidosPendientes(t *testing.T) {

	c := prepararAceptacion(t, 20)

	c.crearPedido(
		t, 1, 1, 1, http.StatusCreated,
	)

	c.crearPedido(
		t, 1, 1, 2, http.StatusCreated,
	)

	c.crearPedido(
		t, 1, 1, 3, http.StatusCreated,
	)

	// Ningun pedido ha sido pagado.
	c.verificarReporte(
		t, 0, 0, 0, 0, 0, 0,
	)

	// Pagar solamente el primer pedido.
	c.registrarPago(
		t, 1, 10.50, "efectivo", http.StatusCreated,
	)

	c.verificarReporte(
		t, 1, 10.50, 10.50, 10.50, 0, 0,
	)

	// Pagar el segundo pedido.
	c.registrarPago(
		t, 2, 21.00, "tarjeta", http.StatusCreated,
	)

	c.verificarReporte(
		t, 2, 31.50, 15.75, 10.50, 21.00, 0,
	)

	// El tercer pedido continua pendiente.
	c.verificarStock(t, 1, 14)

	t.Log("PA-07: Pedidos pendientes excluidos correctamente")
}

// PA-08: Integridad despues de operaciones rechazadas.
func TestAceptacionIntegridadDatos(t *testing.T) {

	c := prepararAceptacion(t, 20)

	c.registrarEmpleado(t)

	c.crearPedido(
		t, 1, 1, 2, http.StatusCreated,
	)

	c.registrarPago(
		t, 1, 21.00, "efectivo", http.StatusCreated,
	)

	c.verificarStock(t, 1, 18)

	// Intentar operaciones incorrectas.
	c.crearPedido(
		t, 99, 1, 1, http.StatusBadRequest,
	)

	c.crearPedido(
		t, 1, 99, 1, http.StatusBadRequest,
	)

	c.crearPedido(
		t, 1, 1, 100, http.StatusBadRequest,
	)

	c.registrarPago(
		t, 1, 21.00, "tarjeta", http.StatusBadRequest,
	)

	c.registrarPago(
		t, 99, 10.50, "efectivo", http.StatusBadRequest,
	)

	c.solicitud(
		t,
		http.MethodPut,
		"/inventario/1",
		map[string]int{
			"cantidad": -20,
		},
		http.StatusBadRequest,
		nil,
	)

	// Verificar que los datos originales se conserven.
	c.verificarStock(t, 1, 18)

	c.verificarReporte(
		t, 1, 21.00, 21.00, 21.00, 0, 0,
	)

	var cliente RespuestaCliente

	c.solicitud(
		t,
		http.MethodGet,
		"/clientes/1",
		nil,
		http.StatusOK,
		&cliente,
	)

	if cliente.Nombre != "Ana Perez" {
		t.Fatal("Cliente original modificado")
	}

	var empleado RespuestaEmpleado

	c.solicitud(
		t,
		http.MethodGet,
		"/empleados/1",
		nil,
		http.StatusOK,
		&empleado,
	)

	if empleado.Nombre != "Juan Martinez" {
		t.Fatal("Empleado original modificado")
	}

	var pedido RespuestaPedido

	c.solicitud(
		t,
		http.MethodGet,
		"/pedidos/1",
		nil,
		http.StatusOK,
		&pedido,
	)

	if pedido.Total != 21.00 ||
		pedido.Cantidad != 2 {
		t.Fatal("Pedido original modificado")
	}

	var pago RespuestaPago

	c.solicitud(
		t,
		http.MethodGet,
		"/pagos/1",
		nil,
		http.StatusOK,
		&pago,
	)

	if pago.Monto != 21.00 ||
		pago.Metodo != "Efectivo" {
		t.Fatal("Pago original modificado")
	}

	c.solicitud(
		t,
		http.MethodGet,
		"/pedidos/2",
		nil,
		http.StatusNotFound,
		nil,
	)

	c.solicitud(
		t,
		http.MethodGet,
		"/pagos/2",
		nil,
		http.StatusNotFound,
		nil,
	)

	t.Log("PA-08: Integridad de datos aprobada")
}
