
package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// ResultadoSolicitud almacena el resultado de una
// solicitud HTTP ejecutada concurrentemente.
type ResultadoSolicitud struct {
	Estado int
	Cuerpo []byte
	Error  error
}

// ejecutarSolicitudesConcurrentes inicia varias
// solicitudes HTTP utilizando goroutines.
func ejecutarSolicitudesConcurrentes(
	servidor http.Handler,
	cantidad int,
	metodo string,
	ruta func(int) string,
	datos func(int) any,
) []ResultadoSolicitud {

	resultados := make([]ResultadoSolicitud, cantidad)

	var grupo sync.WaitGroup

	inicio := make(chan struct{})

	for i := 0; i < cantidad; i++ {
		grupo.Add(1)

		go func(indice int) {
			defer grupo.Done()

			<-inicio

			var cuerpo bytes.Buffer

			if datos != nil {
				err := json.NewEncoder(&cuerpo).Encode(
					datos(indice),
				)

				if err != nil {
					resultados[indice].Error = err
					return
				}
			}

			solicitud := httptest.NewRequest(
				metodo,
				ruta(indice),
				&cuerpo,
			)

			solicitud.Header.Set(
				"Content-Type",
				"application/json",
			)

			respuesta := httptest.NewRecorder()

			servidor.ServeHTTP(respuesta, solicitud)

			resultados[indice] = ResultadoSolicitud{
				Estado: respuesta.Code,
				Cuerpo: append(
					[]byte(nil),
					respuesta.Body.Bytes()...,
				),
			}

		}(i)
	}

	close(inicio)

	grupo.Wait()

	return resultados
}

// contarEstadosConcurrentes contabiliza los codigos
// HTTP obtenidos durante una prueba.
func contarEstadosConcurrentes(
	t *testing.T,
	resultados []ResultadoSolicitud,
) map[int]int {

	t.Helper()

	estados := make(map[int]int)

	for i, resultado := range resultados {

		if resultado.Error != nil {
			t.Fatalf(
				"Solicitud %d: %v",
				i,
				resultado.Error,
			)
		}

		if !json.Valid(resultado.Cuerpo) {
			t.Fatalf(
				"Solicitud %d: respuesta JSON invalida: %s",
				i,
				resultado.Cuerpo,
			)
		}

		estados[resultado.Estado]++
	}

	return estados
}

// verificarEstadosConcurrentes compara las cantidades
// esperadas de respuestas exitosas y rechazadas.
func verificarEstadosConcurrentes(
	t *testing.T,
	resultados []ResultadoSolicitud,
	esperados map[int]int,
) {

	t.Helper()

	obtenidos := contarEstadosConcurrentes(
		t,
		resultados,
	)

	if len(obtenidos) != len(esperados) {
		t.Fatalf(
			"Estados esperados: %v; obtenidos: %v",
			esperados,
			obtenidos,
		)
	}

	for estado, cantidad := range esperados {
		if obtenidos[estado] != cantidad {
			t.Fatalf(
				"Estado %d: esperado %d; obtenido %d",
				estado,
				cantidad,
				obtenidos[estado],
			)
		}
	}

	t.Logf(
		"Resultados concurrentes: %v",
		obtenidos,
	)
}

// prepararEscenarioConcurrente registra los datos
// necesarios para probar pedidos y pagos.
func prepararEscenarioConcurrente(
	t *testing.T,
	servidor *Servidor,
	stock int,
) {

	t.Helper()

	registrarClientePrueba(
		t,
		servidor,
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	crearCategoriaPrueba(
		t,
		servidor,
		"Platos fuertes",
		"Platos principales",
	)

	agregarProductoPrueba(
		t,
		servidor,
		"Pollo a la plancha",
		10.50,
		1,
	)

	registrarStockPrueba(
		t,
		servidor,
		1,
		stock,
	)
}

// TestConcurrenciaClientes verifica el registro
// simultaneo de clientes.
func TestConcurrenciaClientes(t *testing.T) {

	servidor := NewServidor()

	const cantidad = 50

	resultados := ejecutarSolicitudesConcurrentes(
		servidor,
		cantidad,
		http.MethodPost,
		func(i int) string {
			return "/clientes"
		},
		func(i int) any {
			return SolicitudCliente{
				Nombre:   "Cliente de prueba",
				Telefono: fmt.Sprintf("099%07d", i),
				Correo: fmt.Sprintf(
					"cliente%d@example.com",
					i,
				),
			}
		},
	)

	verificarEstadosConcurrentes(
		t,
		resultados,
		map[int]int{
			http.StatusCreated: cantidad,
		},
	)

	correos := make(map[string]bool)

	for id := 1; id <= cantidad; id++ {

		cliente := consultarClientePrueba(
			t,
			servidor,
			id,
		)

		if cliente.ID != id {
			t.Fatalf(
				"Identificador incorrecto: %d",
				cliente.ID,
			)
		}

		if correos[cliente.Correo] {
			t.Fatalf(
				"Correo duplicado: %s",
				cliente.Correo,
			)
		}

		correos[cliente.Correo] = true
	}

	for i := 0; i < cantidad; i++ {
		correo := fmt.Sprintf(
			"cliente%d@example.com",
			i,
		)

		if !correos[correo] {
			t.Fatalf(
				"Cliente no registrado: %s",
				correo,
			)
		}
	}

	t.Logf(
		"%d clientes registrados con identificadores unicos",
		cantidad,
	)
}

// TestConcurrenciaEmpleados verifica que no se
// pierdan registros de empleados.
func TestConcurrenciaEmpleados(t *testing.T) {

	servidor := NewServidor()

	const cantidad = 40

	resultados := ejecutarSolicitudesConcurrentes(
		servidor,
		cantidad,
		http.MethodPost,
		func(i int) string {
			return "/empleados"
		},
		func(i int) any {
			return SolicitudEmpleado{
				Nombre:  "Empleado de prueba",
				Cargo:   "Cocinero",
				Salario: float64(500 + i),
			}
		},
	)

	verificarEstadosConcurrentes(
		t,
		resultados,
		map[int]int{
			http.StatusCreated: cantidad,
		},
	)

	salarios := make(map[float64]bool)

	for id := 1; id <= cantidad; id++ {

		empleado := consultarEmpleadoPrueba(
			t,
			servidor,
			id,
		)

		if empleado.ID != id {
			t.Fatalf(
				"Identificador incorrecto: %d",
				empleado.ID,
			)
		}

		if salarios[empleado.Salario] {
			t.Fatalf(
				"Registro duplicado: %.2f",
				empleado.Salario,
			)
		}

		salarios[empleado.Salario] = true
	}

	for i := 0; i < cantidad; i++ {
		if !salarios[float64(500+i)] {
			t.Fatal("Se perdio un registro de empleado")
		}
	}

	t.Logf(
		"%d empleados registrados correctamente",
		cantidad,
	)
}

// TestConcurrenciaCategorias verifica la creacion
// simultanea de categorias diferentes.
func TestConcurrenciaCategorias(t *testing.T) {

	servidor := NewServidor()

	const cantidad = 30

	resultados := ejecutarSolicitudesConcurrentes(
		servidor,
		cantidad,
		http.MethodPost,
		func(i int) string {
			return "/categorias"
		},
		func(i int) any {
			return SolicitudCategoria{
				Nombre: fmt.Sprintf(
					"Categoria %d",
					i,
				),
				Descripcion: "Categoria de prueba",
			}
		},
	)

	verificarEstadosConcurrentes(
		t,
		resultados,
		map[int]int{
			http.StatusCreated: cantidad,
		},
	)

	listado := listarCategoriasPrueba(
		t,
		servidor,
	)

	if listado.Cantidad != cantidad ||
		len(listado.Categorias) != cantidad {
		t.Fatal("Cantidad incorrecta de categorias")
	}
}

// TestConcurrenciaCategoriasDuplicadas verifica
// que solamente se registre una categoria identica.
func TestConcurrenciaCategoriasDuplicadas(t *testing.T) {

	servidor := NewServidor()

	const cantidad = 30

	resultados := ejecutarSolicitudesConcurrentes(
		servidor,
		cantidad,
		http.MethodPost,
		func(i int) string {
			return "/categorias"
		},
		func(i int) any {
			return SolicitudCategoria{
				Nombre:      "Bebidas",
				Descripcion: "Bebidas del restaurante",
			}
		},
	)

	verificarEstadosConcurrentes(
		t,
		resultados,
		map[int]int{
			http.StatusCreated:    1,
			http.StatusBadRequest: cantidad - 1,
		},
	)

	listado := listarCategoriasPrueba(
		t,
		servidor,
	)

	if listado.Cantidad != 1 {
		t.Fatal("Se registraron categorias duplicadas")
	}
}

// TestConcurrenciaProductos verifica el registro
// simultaneo de productos diferentes.
func TestConcurrenciaProductos(t *testing.T) {

	servidor := NewServidor()

	crearCategoriaPrueba(
		t,
		servidor,
		"Entradas",
		"Entradas del restaurante",
	)

	const cantidad = 40

	resultados := ejecutarSolicitudesConcurrentes(
		servidor,
		cantidad,
		http.MethodPost,
		func(i int) string {
			return "/productos"
		},
		func(i int) any {
			return SolicitudProducto{
				Nombre: fmt.Sprintf(
					"Producto %d",
					i,
				),
				Precio:      5.50,
				CategoriaID: 1,
			}
		},
	)

	verificarEstadosConcurrentes(
		t,
		resultados,
		map[int]int{
			http.StatusCreated: cantidad,
		},
	)

	listado := listarProductosPrueba(
		t,
		servidor,
	)

	if listado.Cantidad != cantidad ||
		len(listado.Productos) != cantidad {
		t.Fatal("Cantidad incorrecta de productos")
	}
}

// TestConcurrenciaProductosDuplicados verifica
// el rechazo de productos repetidos.
func TestConcurrenciaProductosDuplicados(t *testing.T) {

	servidor := NewServidor()

	crearCategoriaPrueba(
		t,
		servidor,
		"Entradas",
		"Entradas del restaurante",
	)

	const cantidad = 30

	resultados := ejecutarSolicitudesConcurrentes(
		servidor,
		cantidad,
		http.MethodPost,
		func(i int) string {
			return "/productos"
		},
		func(i int) any {
			return SolicitudProducto{
				Nombre:      "Ensalada Cesar",
				Precio:      5.50,
				CategoriaID: 1,
			}
		},
	)

	verificarEstadosConcurrentes(
		t,
		resultados,
		map[int]int{
			http.StatusCreated:    1,
			http.StatusBadRequest: cantidad - 1,
		},
	)

	listado := listarProductosPrueba(
		t,
		servidor,
	)

	if listado.Cantidad != 1 {
		t.Fatal("Se registraron productos duplicados")
	}
}

// TestConcurrenciaRegistroInventario verifica
// que no se duplique el stock de un producto.
func TestConcurrenciaRegistroInventario(t *testing.T) {

	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	const cantidad = 30

	resultados := ejecutarSolicitudesConcurrentes(
		servidor,
		cantidad,
		http.MethodPost,
		func(i int) string {
			return "/inventario"
		},
		func(i int) any {
			return map[string]int{
				"producto_id": 1,
				"cantidad":    100,
			}
		},
	)

	verificarEstadosConcurrentes(
		t,
		resultados,
		map[int]int{
			http.StatusCreated:    1,
			http.StatusBadRequest: cantidad - 1,
		},
	)

	stock := consultarStockPrueba(
		t,
		servidor,
		1,
	)

	if stock.Cantidad != 100 {
		t.Fatal("El inventario fue alterado incorrectamente")
	}
}

// TestConcurrenciaActualizarInventario verifica
// las actualizaciones simultaneas de existencias.
func TestConcurrenciaActualizarInventario(t *testing.T) {

	servidor := NewServidor()

	prepararEscenarioConcurrente(
		t,
		servidor,
		100,
	)

	const cantidad = 50

	resultados := ejecutarSolicitudesConcurrentes(
		servidor,
		cantidad,
		http.MethodPut,
		func(i int) string {
			return "/inventario/1"
		},
		func(i int) any {
			return map[string]int{
				"cantidad": i + 1,
			}
		},
	)

	verificarEstadosConcurrentes(
		t,
		resultados,
		map[int]int{
			http.StatusOK: cantidad,
		},
	)

	for i, resultado := range resultados {

		var datos RespuestaInventario

		verificarExito(
			t,
			json.Unmarshal(
				resultado.Cuerpo,
				&datos,
			),
		)

		if datos.ProductoID != 1 ||
			datos.Cantidad != i+1 {
			t.Fatal("Respuesta de inventario inconsistente")
		}
	}

	stock := consultarStockPrueba(
		t,
		servidor,
		1,
	)

	if stock.Cantidad < 1 ||
		stock.Cantidad > cantidad {
		t.Fatal("Cantidad final fuera del rango esperado")
	}

	t.Logf(
		"Stock final segun orden de ejecucion: %d",
		stock.Cantidad,
	)
}

// TestConcurrenciaPedidos verifica el descuento
// correcto de existencias.
func TestConcurrenciaPedidos(t *testing.T) {

	servidor := NewServidor()

	prepararEscenarioConcurrente(
		t,
		servidor,
		100,
	)

	const cantidad = 40

	resultados := ejecutarSolicitudesConcurrentes(
		servidor,
		cantidad,
		http.MethodPost,
		func(i int) string {
			return "/pedidos"
		},
		func(i int) any {
			return SolicitudPedido{
				ClienteID:  1,
				ProductoID: 1,
				Cantidad:   2,
			}
		},
	)

	verificarEstadosConcurrentes(
		t,
		resultados,
		map[int]int{
			http.StatusCreated: cantidad,
		},
	)

	stock := consultarStockPrueba(
		t,
		servidor,
		1,
	)

	if stock.Cantidad != 20 {
		t.Fatalf(
			"Stock esperado: 20; obtenido: %d",
			stock.Cantidad,
		)
	}

	for id := 1; id <= cantidad; id++ {

		respuesta := ejecutarSolicitud(
			t,
			servidor,
			http.MethodGet,
			fmt.Sprintf("/pedidos/%d", id),
			nil,
		)

		verificarEstado(
			t,
			respuesta,
			http.StatusOK,
		)

		var pedido RespuestaPedido

		decodificarRespuesta(
			t,
			respuesta,
			&pedido,
		)

		if pedido.ID != id ||
			pedido.ClienteID != 1 ||
			pedido.ProductoID != 1 ||
			pedido.Cantidad != 2 ||
			pedido.Total != 21.00 {
			t.Fatal("Pedido concurrente inconsistente")
		}
	}

	t.Log("40 pedidos creados; stock final: 20")
}

// TestConcurrenciaPedidosStockInsuficiente verifica
// que las ventas no superen el stock disponible.
func TestConcurrenciaPedidosStockInsuficiente(t *testing.T) {

	servidor := NewServidor()

	prepararEscenarioConcurrente(
		t,
		servidor,
		20,
	)

	const cantidad = 50

	resultados := ejecutarSolicitudesConcurrentes(
		servidor,
		cantidad,
		http.MethodPost,
		func(i int) string {
			return "/pedidos"
		},
		func(i int) any {
			return SolicitudPedido{
				ClienteID:  1,
				ProductoID: 1,
				Cantidad:   1,
			}
		},
	)

	verificarEstadosConcurrentes(
		t,
		resultados,
		map[int]int{
			http.StatusCreated:    20,
			http.StatusBadRequest: 30,
		},
	)

	stock := consultarStockPrueba(
		t,
		servidor,
		1,
	)

	if stock.Cantidad != 0 {
		t.Fatal("El stock final debe ser cero")
	}

	for id := 1; id <= 20; id++ {

		respuesta := ejecutarSolicitud(
			t,
			servidor,
			http.MethodGet,
			fmt.Sprintf("/pedidos/%d", id),
			nil,
		)

		verificarEstado(
			t,
			respuesta,
			http.StatusOK,
		)
	}

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/pedidos/21",
		nil,
	)

	verificarEstado(
		t,
		respuesta,
		http.StatusNotFound,
	)

	t.Log("20 pedidos aceptados; 30 rechazados; stock: 0")
}

// TestConcurrenciaPagosDuplicados comprueba que
// un pedido no pueda pagarse varias veces.
func TestConcurrenciaPagosDuplicados(t *testing.T) {

	servidor := NewServidor()

	prepararEscenarioConcurrente(
		t,
		servidor,
		100,
	)

	pedido := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/pedidos",
		SolicitudPedido{
			ClienteID:  1,
			ProductoID: 1,
			Cantidad:   2,
		},
	)

	verificarEstado(
		t,
		pedido,
		http.StatusCreated,
	)

	const cantidad = 50

	resultados := ejecutarSolicitudesConcurrentes(
		servidor,
		cantidad,
		http.MethodPost,
		func(i int) string {
			return "/pagos"
		},
		func(i int) any {
			return SolicitudPago{
				PedidoID: 1,
				Monto:    21.00,
				Metodo:   "efectivo",
			}
		},
	)

	verificarEstadosConcurrentes(
		t,
		resultados,
		map[int]int{
			http.StatusCreated:    1,
			http.StatusBadRequest: cantidad - 1,
		},
	)

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/pagos/1",
		nil,
	)

	verificarEstado(
		t,
		respuesta,
		http.StatusOK,
	)

	var pago RespuestaPago

	decodificarRespuesta(
		t,
		respuesta,
		&pago,
	)

	if pago.ID != 1 ||
		pago.PedidoID != 1 ||
		pago.Monto != 21.00 {
		t.Fatal("Pago registrado incorrectamente")
	}

	respuesta = ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/pagos/2",
		nil,
	)

	verificarEstado(
		t,
		respuesta,
		http.StatusNotFound,
	)

	t.Log("Un pago aceptado; 49 pagos duplicados rechazados")
}

// TestConcurrenciaPagosIndependientes verifica
// pagos simultaneos de pedidos diferentes.
func TestConcurrenciaPagosIndependientes(t *testing.T) {

	servidor := NewServidor()

	prepararEscenarioConcurrente(
		t,
		servidor,
		100,
	)

	const cantidad = 30

	for i := 0; i < cantidad; i++ {

		respuesta := ejecutarSolicitud(
			t,
			servidor,
			http.MethodPost,
			"/pedidos",
			SolicitudPedido{
				ClienteID:  1,
				ProductoID: 1,
				Cantidad:   1,
			},
		)

		verificarEstado(
			t,
			respuesta,
			http.StatusCreated,
		)
	}

	resultados := ejecutarSolicitudesConcurrentes(
		servidor,
		cantidad,
		http.MethodPost,
		func(i int) string {
			return "/pagos"
		},
		func(i int) any {
			return SolicitudPago{
				PedidoID: i + 1,
				Monto:    10.50,
				Metodo:   "tarjeta",
			}
		},
	)

	verificarEstadosConcurrentes(
		t,
		resultados,
		map[int]int{
			http.StatusCreated: cantidad,
		},
	)

	pedidosPagados := make(map[int]bool)

	for id := 1; id <= cantidad; id++ {

		respuesta := ejecutarSolicitud(
			t,
			servidor,
			http.MethodGet,
			fmt.Sprintf("/pagos/%d", id),
			nil,
		)

		verificarEstado(
			t,
			respuesta,
			http.StatusOK,
		)

		var pago RespuestaPago

		decodificarRespuesta(
			t,
			respuesta,
			&pago,
		)

		if pago.ID != id ||
			pago.Monto != 10.50 ||
			pago.PedidoID < 1 ||
			pago.PedidoID > cantidad {
			t.Fatal("Pago inconsistente")
		}

		if pedidosPagados[pago.PedidoID] {
			t.Fatal("Se detecto un pago duplicado")
		}

		pedidosPagados[pago.PedidoID] = true
	}

	if len(pedidosPagados) != cantidad {
		t.Fatal("No se registraron todos los pagos")
	}
}

// TestConcurrenciaLecturasEscrituras ejecuta
// consultas y actualizaciones simultaneas.
func TestConcurrenciaLecturasEscrituras(t *testing.T) {

	servidor := NewServidor()

	prepararEscenarioConcurrente(
		t,
		servidor,
		100,
	)

	const cantidad = 50

	var grupo sync.WaitGroup

	var lecturas []ResultadoSolicitud
	var escrituras []ResultadoSolicitud

	inicio := make(chan struct{})

	grupo.Add(2)

	go func() {
		defer grupo.Done()

		<-inicio

		lecturas = ejecutarSolicitudesConcurrentes(
			servidor,
			cantidad,
			http.MethodGet,
			func(i int) string {
				return "/inventario/1"
			},
			nil,
		)
	}()

	go func() {
		defer grupo.Done()

		<-inicio

		escrituras = ejecutarSolicitudesConcurrentes(
			servidor,
			cantidad,
			http.MethodPut,
			func(i int) string {
				return "/inventario/1"
			},
			func(i int) any {
				return map[string]int{
					"cantidad": i + 1,
				}
			},
		)
	}()

	close(inicio)

	grupo.Wait()

	verificarEstadosConcurrentes(
		t,
		lecturas,
		map[int]int{
			http.StatusOK: cantidad,
		},
	)

	verificarEstadosConcurrentes(
		t,
		escrituras,
		map[int]int{
			http.StatusOK: cantidad,
		},
	)

	for _, resultado := range lecturas {

		var stock RespuestaInventario

		verificarExito(
			t,
			json.Unmarshal(
				resultado.Cuerpo,
				&stock,
			),
		)

		if stock.ProductoID != 1 ||
			(stock.Cantidad != 100 &&
				(stock.Cantidad < 1 ||
					stock.Cantidad > cantidad)) {
			t.Fatal("Lectura inconsistente del inventario")
		}
	}

	t.Log("50 lecturas y 50 escrituras completadas")
}

// TestConcurrenciaReportesPagos verifica que los
// reportes sean consistentes durante nuevos pagos.
func TestConcurrenciaReportesPagos(t *testing.T) {

	servidor := NewServidor()

	prepararEscenarioConcurrente(
		t,
		servidor,
		100,
	)

	const cantidad = 30

	for i := 0; i < cantidad; i++ {

		respuesta := ejecutarSolicitud(
			t,
			servidor,
			http.MethodPost,
			"/pedidos",
			SolicitudPedido{
				ClienteID:  1,
				ProductoID: 1,
				Cantidad:   1,
			},
		)

		verificarEstado(
			t,
			respuesta,
			http.StatusCreated,
		)
	}

	ahora := time.Now()

	fechaInicio := ahora.AddDate(
		0, 0, -1,
	).Format("2006-01-02")

	fechaFin := ahora.AddDate(
		0, 0, 1,
	).Format("2006-01-02")

	ruta := fmt.Sprintf(
		"/reportes/ventas?fecha_inicio=%s&fecha_fin=%s",
		fechaInicio,
		fechaFin,
	)

	var grupo sync.WaitGroup

	var pagosConcurrentes []ResultadoSolicitud
	var reportesConcurrentes []ResultadoSolicitud

	inicio := make(chan struct{})

	grupo.Add(2)

	go func() {
		defer grupo.Done()

		<-inicio

		pagosConcurrentes = ejecutarSolicitudesConcurrentes(
			servidor,
			cantidad,
			http.MethodPost,
			func(i int) string {
				return "/pagos"
			},
			func(i int) any {
				return SolicitudPago{
					PedidoID: i + 1,
					Monto:    10.50,
					Metodo:   "efectivo",
				}
			},
		)
	}()

	go func() {
		defer grupo.Done()

		<-inicio

		reportesConcurrentes = ejecutarSolicitudesConcurrentes(
			servidor,
			cantidad,
			http.MethodGet,
			func(i int) string {
				return ruta
			},
			nil,
		)
	}()

	close(inicio)

	grupo.Wait()

	verificarEstadosConcurrentes(
		t,
		pagosConcurrentes,
		map[int]int{
			http.StatusCreated: cantidad,
		},
	)

	verificarEstadosConcurrentes(
		t,
		reportesConcurrentes,
		map[int]int{
			http.StatusOK: cantidad,
		},
	)

	for _, resultado := range reportesConcurrentes {

		var reporte RespuestaReporteVentas

		verificarExito(
			t,
			json.Unmarshal(
				resultado.Cuerpo,
				&reporte,
			),
		)

		if reporte.CantidadPagos < 0 ||
			reporte.CantidadPagos > cantidad {
			t.Fatal("Cantidad de pagos inconsistente")
		}

		totalEsperado := float64(
			reporte.CantidadPagos,
		) * 10.50

		if reporte.TotalVentas != totalEsperado {
			t.Fatal("Total de ventas inconsistente")
		}

		if reporte.TotalPorMetodo["efectivo"] != totalEsperado ||
			reporte.TotalPorMetodo["tarjeta"] != 0 ||
			reporte.TotalPorMetodo["transferencia"] != 0 {
			t.Fatal("Totales por metodo inconsistentes")
		}

		if reporte.CantidadPagos == 0 {
			if reporte.PromedioVenta != 0 {
				t.Fatal("Promedio incorrecto sin pagos")
			}
		} else if reporte.PromedioVenta != 10.50 {
			t.Fatal("Promedio de ventas inconsistente")
		}
	}

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		ruta,
		nil,
	)

	verificarEstado(
		t,
		respuesta,
		http.StatusOK,
	)

	var reporte RespuestaReporteVentas

	decodificarRespuesta(
		t,
		respuesta,
		&reporte,
	)

	if reporte.CantidadPagos != cantidad ||
		reporte.TotalVentas != 315.00 ||
		reporte.PromedioVenta != 10.50 ||
		reporte.TotalPorMetodo["efectivo"] != 315.00 {
		t.Fatal("Reporte final incorrecto")
	}

	t.Log("30 pagos registrados; total final: $315.00")
}

// TestConcurrenciaSalud verifica que el servidor
// responda a multiples consultas simultaneas.
func TestConcurrenciaSalud(t *testing.T) {

	servidor := NewServidor()

	const cantidad = 100

	resultados := ejecutarSolicitudesConcurrentes(
		servidor,
		cantidad,
		http.MethodGet,
		func(i int) string {
			return "/salud"
		},
		nil,
	)

	verificarEstadosConcurrentes(
		t,
		resultados,
		map[int]int{
			http.StatusOK: cantidad,
		},
	)

	for _, resultado := range resultados {

		var datos map[string]string

		verificarExito(
			t,
			json.Unmarshal(
				resultado.Cuerpo,
				&datos,
			),
		)

		if datos["estado"] != "ok" {
			t.Fatal("Respuesta de salud incorrecta")
		}
	}

	t.Log("100 solicitudes de salud atendidas")
}
