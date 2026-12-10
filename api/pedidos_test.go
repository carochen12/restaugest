
package api

import (
	"fmt"
	"math"
	"net/http"
	"testing"
	"time"
)

// prepararDatosPedidos registra los clientes, productos
// y existencias necesarios para las pruebas HTTP.
func prepararDatosPedidos(
	t *testing.T,
	servidor *Servidor,
) {
	t.Helper()

	registrarClientePrueba(
		t,
		servidor,
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	registrarClientePrueba(
		t,
		servidor,
		"Carlos Lopez",
		"0987654321",
		"carlos@example.com",
	)

	prepararProductosInventario(t, servidor)

	registrarStockPrueba(t, servidor, 1, 20)
	registrarStockPrueba(t, servidor, 2, 30)
	registrarStockPrueba(t, servidor, 3, 50)
	registrarStockPrueba(t, servidor, 4, 15)
}

// crearPedidoPrueba crea un pedido mediante HTTP.
func crearPedidoPrueba(
	t *testing.T,
	servidor *Servidor,
	clienteID int,
	productoID int,
	cantidad int,
) {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/pedidos",
		SolicitudPedido{
			ClienteID:  clienteID,
			ProductoID: productoID,
			Cantidad:   cantidad,
		},
	)

	verificarEstado(t, respuesta, http.StatusCreated)

	var datos map[string]string

	decodificarRespuesta(t, respuesta, &datos)

	if datos["mensaje"] != "Pedido creado correctamente" {
		t.Errorf("Mensaje incorrecto: %s", datos["mensaje"])
	}
}

// consultarPedidoPrueba consulta un pedido mediante HTTP.
func consultarPedidoPrueba(
	t *testing.T,
	servidor *Servidor,
	id int,
) RespuestaPedido {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		fmt.Sprintf("/pedidos/%d", id),
		nil,
	)

	verificarEstado(t, respuesta, http.StatusOK)

	var datos RespuestaPedido

	decodificarRespuesta(t, respuesta, &datos)

	return datos
}

// verificarDatosPedido comprueba los datos de un pedido.
func verificarDatosPedido(
	t *testing.T,
	datos RespuestaPedido,
	id int,
	clienteID int,
	productoID int,
	cantidad int,
	precioUnitario float64,
	total float64,
) {
	t.Helper()

	if datos.ID != id {
		t.Errorf("ID esperado: %d. Obtenido: %d", id, datos.ID)
	}

	if datos.ClienteID != clienteID {
		t.Errorf(
			"Cliente esperado: %d. Obtenido: %d",
			clienteID,
			datos.ClienteID,
		)
	}

	if datos.ProductoID != productoID {
		t.Errorf(
			"Producto esperado: %d. Obtenido: %d",
			productoID,
			datos.ProductoID,
		)
	}

	if datos.Cantidad != cantidad {
		t.Errorf(
			"Cantidad esperada: %d. Obtenida: %d",
			cantidad,
			datos.Cantidad,
		)
	}

	if math.Abs(datos.PrecioUnitario-precioUnitario) > 0.000001 {
		t.Errorf(
			"Precio esperado: %.2f. Obtenido: %.2f",
			precioUnitario,
			datos.PrecioUnitario,
		)
	}

	if math.Abs(datos.Total-total) > 0.000001 {
		t.Errorf(
			"Total esperado: %.2f. Obtenido: %.2f",
			total,
			datos.Total,
		)
	}

	if datos.Fecha.IsZero() {
		t.Error("La fecha del pedido no puede estar vacia")
	}
}

// verificarErrorPedido comprueba respuestas de error.
func verificarErrorPedido(
	t *testing.T,
	servidor *Servidor,
	metodo string,
	ruta string,
	solicitud any,
	estado int,
) {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		metodo,
		ruta,
		solicitud,
	)

	verificarEstado(t, respuesta, estado)

	var datos RespuestaError

	decodificarRespuesta(t, respuesta, &datos)

	if datos.Error == "" {
		t.Error("Debe devolverse un mensaje de error")
	}
}

// TestHTTPCrearPedido verifica la creacion exitosa.
func TestHTTPCrearPedido(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	crearPedidoPrueba(t, servidor, 1, 2, 2)

	datos := consultarPedidoPrueba(t, servidor, 1)

	verificarDatosPedido(
		t, datos, 1, 1, 2, 2, 10.50, 21.00,
	)
}

// TestHTTPConsultarPedido verifica la consulta exitosa.
func TestHTTPConsultarPedido(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	crearPedidoPrueba(t, servidor, 2, 3, 3)

	datos := consultarPedidoPrueba(t, servidor, 1)

	verificarDatosPedido(
		t, datos, 1, 2, 3, 3, 3.00, 9.00,
	)
}

// TestHTTPCrearPedidosConsecutivos verifica varios pedidos.
func TestHTTPCrearPedidosConsecutivos(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	crearPedidoPrueba(t, servidor, 1, 2, 2)
	crearPedidoPrueba(t, servidor, 2, 3, 3)
	crearPedidoPrueba(t, servidor, 1, 4, 1)

	pedido1 := consultarPedidoPrueba(t, servidor, 1)
	pedido2 := consultarPedidoPrueba(t, servidor, 2)
	pedido3 := consultarPedidoPrueba(t, servidor, 3)

	verificarDatosPedido(
		t, pedido1, 1, 1, 2, 2, 10.50, 21.00,
	)

	verificarDatosPedido(
		t, pedido2, 2, 2, 3, 3, 3.00, 9.00,
	)

	verificarDatosPedido(
		t, pedido3, 3, 1, 4, 1, 4.50, 4.50,
	)

	total := pedido1.Total + pedido2.Total + pedido3.Total

	if math.Abs(total-34.50) > 0.000001 {
		t.Errorf("Total esperado: 34.50. Obtenido: %.2f", total)
	}
}

// TestHTTPCrearPedidoClienteInexistente verifica
// el rechazo de clientes no registrados.
func TestHTTPCrearPedidoClienteInexistente(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	verificarErrorPedido(
		t,
		servidor,
		http.MethodPost,
		"/pedidos",
		SolicitudPedido{
			ClienteID:  99,
			ProductoID: 2,
			Cantidad:   1,
		},
		http.StatusBadRequest,
	)

	stock := consultarStockPrueba(t, servidor, 2)

	verificarDatosInventario(t, stock, 2, 30)
}

// TestHTTPCrearPedidoProductoInexistente verifica
// el rechazo de productos no registrados.
func TestHTTPCrearPedidoProductoInexistente(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	verificarErrorPedido(
		t,
		servidor,
		http.MethodPost,
		"/pedidos",
		SolicitudPedido{
			ClienteID:  1,
			ProductoID: 99,
			Cantidad:   1,
		},
		http.StatusBadRequest,
	)
}

// TestHTTPCrearPedidoSinStockRegistrado verifica
// un producto existente sin inventario.
func TestHTTPCrearPedidoSinStockRegistrado(t *testing.T) {
	servidor := NewServidor()

	registrarClientePrueba(
		t,
		servidor,
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	prepararProductosInventario(t, servidor)

	verificarErrorPedido(
		t,
		servidor,
		http.MethodPost,
		"/pedidos",
		SolicitudPedido{
			ClienteID:  1,
			ProductoID: 2,
			Cantidad:   1,
		},
		http.StatusBadRequest,
	)

	registrarStockPrueba(t, servidor, 2, 30)

	crearPedidoPrueba(t, servidor, 1, 2, 1)

	datos := consultarPedidoPrueba(t, servidor, 1)

	verificarDatosPedido(
		t, datos, 1, 1, 2, 1, 10.50, 10.50,
	)
}

// TestHTTPCrearPedidoStockInsuficiente verifica
// que no se puedan vender mas unidades de las disponibles.
func TestHTTPCrearPedidoStockInsuficiente(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	for _, cantidad := range []int{31, 100, 1000} {
		t.Run(fmt.Sprintf("Cantidad_%d", cantidad), func(t *testing.T) {
			verificarErrorPedido(
				t,
				servidor,
				http.MethodPost,
				"/pedidos",
				SolicitudPedido{
					ClienteID:  1,
					ProductoID: 2,
					Cantidad:   cantidad,
				},
				http.StatusBadRequest,
			)

			stock := consultarStockPrueba(t, servidor, 2)

			verificarDatosInventario(t, stock, 2, 30)
		})
	}
}

// TestHTTPCrearPedidoStockCero verifica productos agotados.
func TestHTTPCrearPedidoStockCero(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	actualizarStockPrueba(t, servidor, 2, 0)

	verificarErrorPedido(
		t,
		servidor,
		http.MethodPost,
		"/pedidos",
		SolicitudPedido{
			ClienteID:  1,
			ProductoID: 2,
			Cantidad:   1,
		},
		http.StatusBadRequest,
	)

	stock := consultarStockPrueba(t, servidor, 2)

	verificarDatosInventario(t, stock, 2, 0)
}

// TestHTTPCrearPedidoDatosInvalidos verifica
// identificadores y cantidades incorrectas.
func TestHTTPCrearPedidoDatosInvalidos(t *testing.T) {
	casos := []struct {
		nombre    string
		solicitud SolicitudPedido
	}{
		{"Cliente cero", SolicitudPedido{0, 2, 1}},
		{"Cliente negativo", SolicitudPedido{-1, 2, 1}},
		{"Producto cero", SolicitudPedido{1, 0, 1}},
		{"Producto negativo", SolicitudPedido{1, -2, 1}},
		{"Cantidad cero", SolicitudPedido{1, 2, 0}},
		{"Cantidad negativa", SolicitudPedido{1, 2, -5}},
		{"Todos cero", SolicitudPedido{0, 0, 0}},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitud(
				t,
				servidor,
				http.MethodPost,
				"/pedidos",
				caso.solicitud,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"El cliente, producto y cantidad deben ser validos",
			)
		})
	}
}

// TestHTTPCrearPedidoCamposFaltantes verifica
// la ausencia de datos obligatorios.
func TestHTTPCrearPedidoCamposFaltantes(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{"Cliente faltante", `{"producto_id":2,"cantidad":1}`},
		{"Producto faltante", `{"cliente_id":1,"cantidad":1}`},
		{"Cantidad faltante", `{"cliente_id":1,"producto_id":2}`},
		{"Objeto vacio", `{}`},
		{"JSON nulo", `null`},
		{"Cliente nulo", `{"cliente_id":null,"producto_id":2,"cantidad":1}`},
		{"Producto nulo", `{"cliente_id":1,"producto_id":null,"cantidad":1}`},
		{"Cantidad nula", `{"cliente_id":1,"producto_id":2,"cantidad":null}`},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/pedidos",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"El cliente, producto y cantidad deben ser validos",
			)
		})
	}
}

// TestHTTPCrearPedidoJSONMalformado verifica
// solicitudes JSON incorrectas.
func TestHTTPCrearPedidoJSONMalformado(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{"Objeto incompleto", `{"cliente_id":1`},
		{"Texto incorrecto", `datos incorrectos`},
		{"Coma incorrecta", `{"cliente_id":1,}`},
		{"Valor incompleto", `{"cantidad":}`},
		{"Cuerpo vacio", ""},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/pedidos",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Los datos JSON del pedido no son validos",
			)
		})
	}
}

// TestHTTPCrearPedidoCamposDesconocidos verifica
// el rechazo de campos adicionales.
func TestHTTPCrearPedidoCamposDesconocidos(t *testing.T) {
	casos := []string{
		`{"cliente_id":1,"producto_id":2,"cantidad":1,"estado":"activo"}`,
		`{"cliente_id":1,"producto_id":2,"cantidad":1,"total":1}`,
		`{"cliente_id":1,"producto_id":2,"cantidad":1,"precio_unitario":1}`,
		`{"cliente_id":1,"producto_id":2,"cantidad":1,"id":99}`,
	}

	for i, cuerpo := range casos {
		t.Run(fmt.Sprintf("Caso_%d", i+1), func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/pedidos",
				cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Los datos JSON del pedido no son validos",
			)
		})
	}
}

// TestHTTPCrearPedidoTiposIncorrectos verifica
// tipos incompatibles y valores fuera de rango.
func TestHTTPCrearPedidoTiposIncorrectos(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{"Cliente cadena", `{"cliente_id":"1","producto_id":2,"cantidad":1}`},
		{"Cliente decimal", `{"cliente_id":1.5,"producto_id":2,"cantidad":1}`},
		{"Cliente booleano", `{"cliente_id":true,"producto_id":2,"cantidad":1}`},
		{"Producto cadena", `{"cliente_id":1,"producto_id":"2","cantidad":1}`},
		{"Producto decimal", `{"cliente_id":1,"producto_id":2.5,"cantidad":1}`},
		{"Producto booleano", `{"cliente_id":1,"producto_id":true,"cantidad":1}`},
		{"Cantidad cadena", `{"cliente_id":1,"producto_id":2,"cantidad":"1"}`},
		{"Cantidad decimal", `{"cliente_id":1,"producto_id":2,"cantidad":1.5}`},
		{"Cantidad booleana", `{"cliente_id":1,"producto_id":2,"cantidad":true}`},
		{"Cantidad arreglo", `{"cliente_id":1,"producto_id":2,"cantidad":[1]}`},
		{"Cantidad objeto", `{"cliente_id":1,"producto_id":2,"cantidad":{}}`},
		{"Cliente fuera de rango", `{"cliente_id":999999999999999999999999,"producto_id":2,"cantidad":1}`},
		{"Producto fuera de rango", `{"cliente_id":1,"producto_id":999999999999999999999999,"cantidad":1}`},
		{"Cantidad fuera de rango", `{"cliente_id":1,"producto_id":2,"cantidad":999999999999999999999999}`},
		{"Arreglo JSON", `[]`},
		{"Cadena JSON", `"pedido"`},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/pedidos",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Los datos JSON del pedido no son validos",
			)
		})
	}
}

// TestHTTPConsultarPedidoInexistente verifica HTTP 404.
func TestHTTPConsultarPedidoInexistente(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	crearPedidoPrueba(t, servidor, 1, 2, 2)

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/pedidos/99",
		nil,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusNotFound,
		"pedido con ID 99 no encontrado",
	)
}

// TestHTTPConsultarPedidoSinRegistros verifica
// la consulta cuando no existen pedidos.
func TestHTTPConsultarPedidoSinRegistros(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/pedidos/1",
		nil,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusNotFound,
		"pedido con ID 1 no encontrado",
	)
}

// TestHTTPConsultarPedidoIDInvalido verifica
// identificadores incorrectos en la URL.
func TestHTTPConsultarPedidoIDInvalido(t *testing.T) {
	identificadores := []string{
		"abc",
		"0",
		"-1",
		"1.5",
		"1abc",
		"999999999999999999999999",
	}

	for _, id := range identificadores {
		t.Run(id, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitud(
				t,
				servidor,
				http.MethodGet,
				"/pedidos/"+id,
				nil,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"El identificador del pedido no es valido",
			)
		})
	}
}

// TestHTTPPedidoCalculoTotal verifica el calculo
// del precio total de diferentes productos.
func TestHTTPPedidoCalculoTotal(t *testing.T) {
	casos := []struct {
		nombre     string
		productoID int
		cantidad   int
		precio     float64
		total      float64
	}{
		{"Ensalada", 1, 3, 5.50, 16.50},
		{"Pollo", 2, 2, 10.50, 21.00},
		{"Jugo", 3, 5, 3.00, 15.00},
		{"Tiramisu", 4, 3, 4.50, 13.50},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			prepararDatosPedidos(t, servidor)

			crearPedidoPrueba(
				t,
				servidor,
				1,
				caso.productoID,
				caso.cantidad,
			)

			datos := consultarPedidoPrueba(t, servidor, 1)

			verificarDatosPedido(
				t,
				datos,
				1,
				1,
				caso.productoID,
				caso.cantidad,
				caso.precio,
				caso.total,
			)
		})
	}
}

// TestHTTPPedidoPrecioDecimal verifica importes decimales.
func TestHTTPPedidoPrecioDecimal(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	agregarProductoPrueba(
		t, servidor, "Cafe especial", 2.35, 3,
	)

	registrarStockPrueba(t, servidor, 5, 20)

	crearPedidoPrueba(t, servidor, 1, 5, 3)

	datos := consultarPedidoPrueba(t, servidor, 1)

	verificarDatosPedido(
		t, datos, 1, 1, 5, 3, 2.35, 7.05,
	)
}

// TestHTTPPedidoDescuentoStock verifica
// la disminucion automatica de existencias.
func TestHTTPPedidoDescuentoStock(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	antes := consultarStockPrueba(t, servidor, 2)

	verificarDatosInventario(t, antes, 2, 30)

	crearPedidoPrueba(t, servidor, 1, 2, 2)

	despues := consultarStockPrueba(t, servidor, 2)

	verificarDatosInventario(t, despues, 2, 28)
}

// TestHTTPPedidoDescuentoAcumulado verifica
// varios pedidos sobre el mismo producto.
func TestHTTPPedidoDescuentoAcumulado(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	crearPedidoPrueba(t, servidor, 1, 2, 2)
	crearPedidoPrueba(t, servidor, 2, 2, 3)
	crearPedidoPrueba(t, servidor, 1, 2, 5)

	stock := consultarStockPrueba(t, servidor, 2)

	verificarDatosInventario(t, stock, 2, 20)

	for id := 1; id <= 3; id++ {
		datos := consultarPedidoPrueba(t, servidor, id)

		if datos.ID != id {
			t.Errorf("Identificador incorrecto: %d", datos.ID)
		}
	}
}

// TestHTTPPedidoAgotamientoExacto verifica
// que sea posible vender todas las existencias.
func TestHTTPPedidoAgotamientoExacto(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	crearPedidoPrueba(t, servidor, 1, 4, 15)

	datos := consultarPedidoPrueba(t, servidor, 1)

	verificarDatosPedido(
		t, datos, 1, 1, 4, 15, 4.50, 67.50,
	)

	stock := consultarStockPrueba(t, servidor, 4)

	verificarDatosInventario(t, stock, 4, 0)

	verificarErrorPedido(
		t,
		servidor,
		http.MethodPost,
		"/pedidos",
		SolicitudPedido{
			ClienteID:  2,
			ProductoID: 4,
			Cantidad:   1,
		},
		http.StatusBadRequest,
	)

	stock = consultarStockPrueba(t, servidor, 4)

	verificarDatosInventario(t, stock, 4, 0)
}

// TestHTTPPedidoStockIndependiente verifica
// que otros productos conserven sus existencias.
func TestHTTPPedidoStockIndependiente(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	crearPedidoPrueba(t, servidor, 1, 2, 2)
	crearPedidoPrueba(t, servidor, 2, 3, 3)
	crearPedidoPrueba(t, servidor, 1, 4, 1)

	esperados := []int{20, 28, 47, 14}

	total := 0

	for i, cantidad := range esperados {
		stock := consultarStockPrueba(t, servidor, i+1)

		verificarDatosInventario(t, stock, i+1, cantidad)

		total += stock.Cantidad
	}

	if total != 109 {
		t.Errorf("Stock total esperado: 109. Obtenido: %d", total)
	}
}

// TestHTTPPedidoReposicionStock verifica
// la creacion de pedidos despues de reponer existencias.
func TestHTTPPedidoReposicionStock(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	actualizarStockPrueba(t, servidor, 4, 0)

	verificarErrorPedido(
		t,
		servidor,
		http.MethodPost,
		"/pedidos",
		SolicitudPedido{
			ClienteID:  1,
			ProductoID: 4,
			Cantidad:   1,
		},
		http.StatusBadRequest,
	)

	actualizarStockPrueba(t, servidor, 4, 10)

	crearPedidoPrueba(t, servidor, 1, 4, 3)

	datos := consultarPedidoPrueba(t, servidor, 1)

	verificarDatosPedido(
		t, datos, 1, 1, 4, 3, 4.50, 13.50,
	)

	stock := consultarStockPrueba(t, servidor, 4)

	verificarDatosInventario(t, stock, 4, 7)
}

// TestHTTPPedidoFecha verifica la fecha de creacion.
func TestHTTPPedidoFecha(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	antes := time.Now()

	crearPedidoPrueba(t, servidor, 1, 2, 2)

	despues := time.Now()

	datos := consultarPedidoPrueba(t, servidor, 1)

	if datos.Fecha.Before(antes) {
		t.Error("La fecha del pedido es anterior a su creacion")
	}

	if datos.Fecha.After(despues) {
		t.Error("La fecha del pedido es posterior a su creacion")
	}
}

// TestHTTPPedidoMensajeRegistro verifica
// la estructura de la respuesta POST.
func TestHTTPPedidoMensajeRegistro(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/pedidos",
		SolicitudPedido{
			ClienteID:  1,
			ProductoID: 2,
			Cantidad:   2,
		},
	)

	verificarEstado(t, respuesta, http.StatusCreated)

	var datos map[string]string

	decodificarRespuesta(t, respuesta, &datos)

	if len(datos) != 1 {
		t.Error("La respuesta debe contener un solo campo")
	}

	if datos["mensaje"] != "Pedido creado correctamente" {
		t.Error("Mensaje de creacion incorrecto")
	}
}

// TestHTTPPedidoRespuestaJSON verifica
// los siete campos de la respuesta GET.
func TestHTTPPedidoRespuestaJSON(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	crearPedidoPrueba(t, servidor, 1, 2, 2)

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/pedidos/1",
		nil,
	)

	verificarEstado(t, respuesta, http.StatusOK)

	var datos map[string]any

	decodificarRespuesta(t, respuesta, &datos)

	if len(datos) != 7 {
		t.Errorf(
			"Se esperaban 7 campos. Obtenidos: %d",
			len(datos),
		)
	}

	esperados := map[string]float64{
		"id":              1,
		"cliente_id":      1,
		"producto_id":     2,
		"cantidad":        2,
		"precio_unitario": 10.50,
		"total":           21.00,
	}

	for campo, esperado := range esperados {
		valor, correcto := datos[campo].(float64)

		if !correcto || math.Abs(valor-esperado) > 0.000001 {
			t.Errorf("Campo JSON incorrecto: %s", campo)
		}
	}

	fecha, correcto := datos["fecha"].(string)

	if !correcto {
		t.Fatal("La fecha debe ser una cadena JSON")
	}

	_, err := time.Parse(time.RFC3339Nano, fecha)

	verificarExito(t, err)
}

// TestHTTPPedidoIntegridad verifica que las solicitudes
// invalidas no alteren pedidos ni existencias.
func TestHTTPPedidoIntegridad(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	crearPedidoPrueba(t, servidor, 1, 2, 2)

	casos := []SolicitudPedido{
		{ClienteID: 99, ProductoID: 2, Cantidad: 1},
		{ClienteID: 1, ProductoID: 99, Cantidad: 1},
		{ClienteID: 1, ProductoID: 2, Cantidad: 100},
		{ClienteID: 1, ProductoID: 2, Cantidad: -5},
		{ClienteID: 1, ProductoID: 2, Cantidad: 0},
	}

	for _, solicitud := range casos {
		verificarErrorPedido(
			t,
			servidor,
			http.MethodPost,
			"/pedidos",
			solicitud,
			http.StatusBadRequest,
		)
	}

	respuesta := ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPost,
		"/pedidos",
		`{"cantidad":`,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"Los datos JSON del pedido no son validos",
	)

	pedido := consultarPedidoPrueba(t, servidor, 1)

	verificarDatosPedido(
		t, pedido, 1, 1, 2, 2, 10.50, 21.00,
	)

	stock := consultarStockPrueba(t, servidor, 2)

	verificarDatosInventario(t, stock, 2, 28)

	verificarErrorPedido(
		t,
		servidor,
		http.MethodGet,
		"/pedidos/2",
		nil,
		http.StatusNotFound,
	)

	crearPedidoPrueba(t, servidor, 2, 3, 3)

	pedido2 := consultarPedidoPrueba(t, servidor, 2)

	verificarDatosPedido(
		t, pedido2, 2, 2, 3, 3, 3.00, 9.00,
	)
}

// TestHTTPPedidoIdentificadoresConsecutivos verifica
// que los pedidos fallidos no consuman identificadores.
func TestHTTPPedidoIdentificadoresConsecutivos(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	verificarErrorPedido(
		t,
		servidor,
		http.MethodPost,
		"/pedidos",
		SolicitudPedido{
			ClienteID:  99,
			ProductoID: 2,
			Cantidad:   1,
		},
		http.StatusBadRequest,
	)

	crearPedidoPrueba(t, servidor, 1, 2, 1)

	verificarErrorPedido(
		t,
		servidor,
		http.MethodPost,
		"/pedidos",
		SolicitudPedido{
			ClienteID:  1,
			ProductoID: 2,
			Cantidad:   100,
		},
		http.StatusBadRequest,
	)

	crearPedidoPrueba(t, servidor, 2, 3, 1)

	pedido1 := consultarPedidoPrueba(t, servidor, 1)
	pedido2 := consultarPedidoPrueba(t, servidor, 2)

	verificarDatosPedido(
		t, pedido1, 1, 1, 2, 1, 10.50, 10.50,
	)

	verificarDatosPedido(
		t, pedido2, 2, 2, 3, 1, 3.00, 3.00,
	)

	verificarErrorPedido(
		t,
		servidor,
		http.MethodGet,
		"/pedidos/3",
		nil,
		http.StatusNotFound,
	)
}

// TestHTTPPedidoSolicitudesIdenticas verifica
// que cada solicitud valida cree un pedido independiente.
func TestHTTPPedidoSolicitudesIdenticas(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	crearPedidoPrueba(t, servidor, 1, 2, 2)
	crearPedidoPrueba(t, servidor, 1, 2, 2)

	pedido1 := consultarPedidoPrueba(t, servidor, 1)
	pedido2 := consultarPedidoPrueba(t, servidor, 2)

	verificarDatosPedido(
		t, pedido1, 1, 1, 2, 2, 10.50, 21.00,
	)

	verificarDatosPedido(
		t, pedido2, 2, 1, 2, 2, 10.50, 21.00,
	)

	stock := consultarStockPrueba(t, servidor, 2)

	verificarDatosInventario(t, stock, 2, 26)
}

// TestHTTPPedidoServidoresIndependientes verifica
// el aislamiento de pedidos y existencias.
func TestHTTPPedidoServidoresIndependientes(t *testing.T) {
	servidor1 := NewServidor()
	servidor2 := NewServidor()

	prepararDatosPedidos(t, servidor1)
	prepararDatosPedidos(t, servidor2)

	crearPedidoPrueba(t, servidor1, 1, 2, 2)

	verificarErrorPedido(
		t,
		servidor2,
		http.MethodGet,
		"/pedidos/1",
		nil,
		http.StatusNotFound,
	)

	crearPedidoPrueba(t, servidor2, 2, 3, 3)

	pedido1 := consultarPedidoPrueba(t, servidor1, 1)
	pedido2 := consultarPedidoPrueba(t, servidor2, 1)

	verificarDatosPedido(
		t, pedido1, 1, 1, 2, 2, 10.50, 21.00,
	)

	verificarDatosPedido(
		t, pedido2, 1, 2, 3, 3, 3.00, 9.00,
	)

	stock1 := consultarStockPrueba(t, servidor1, 2)
	stock2 := consultarStockPrueba(t, servidor2, 2)

	verificarDatosInventario(t, stock1, 2, 28)
	verificarDatosInventario(t, stock2, 2, 30)
}

// TestHTTPPedidoConsultasRepetidas verifica
// que las consultas no modifiquen el pedido ni el stock.
func TestHTTPPedidoConsultasRepetidas(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	crearPedidoPrueba(t, servidor, 1, 2, 2)

	original := consultarPedidoPrueba(t, servidor, 1)

	for i := 0; i < 10; i++ {
		datos := consultarPedidoPrueba(t, servidor, 1)

		verificarDatosPedido(
			t, datos, 1, 1, 2, 2, 10.50, 21.00,
		)

		if !datos.Fecha.Equal(original.Fecha) {
			t.Error("La fecha original del pedido fue modificada")
		}
	}

	stock := consultarStockPrueba(t, servidor, 2)

	verificarDatosInventario(t, stock, 2, 28)
}

// TestHTTPPedidoRelacionClientesProductos verifica
// que crear pedidos no modifique clientes ni productos.
func TestHTTPPedidoRelacionClientesProductos(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	productosAntes := listarProductosPrueba(t, servidor)

	crearPedidoPrueba(t, servidor, 1, 2, 2)
	crearPedidoPrueba(t, servidor, 2, 3, 3)

	cliente1 := consultarClientePrueba(t, servidor, 1)
	cliente2 := consultarClientePrueba(t, servidor, 2)

	verificarDatosCliente(
		t,
		cliente1,
		1,
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	verificarDatosCliente(
		t,
		cliente2,
		2,
		"Carlos Lopez",
		"0987654321",
		"carlos@example.com",
	)

	productosDespues := listarProductosPrueba(t, servidor)

	verificarListadoProductos(
		t,
		productosDespues,
		productosAntes.Productos,
	)
}

// TestHTTPPedidoModulosIndependientes verifica
// la conservacion de empleados y categorias.
func TestHTTPPedidoModulosIndependientes(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	registrarEmpleadoPrueba(
		t,
		servidor,
		"Juan Martinez",
		"Chef",
		850,
	)

	categoriasAntes := listarCategoriasPrueba(t, servidor)

	crearPedidoPrueba(t, servidor, 1, 2, 2)

	empleado := consultarEmpleadoPrueba(t, servidor, 1)

	verificarDatosEmpleado(
		t,
		empleado,
		1,
		"Juan Martinez",
		"Chef",
		850,
	)

	categoriasDespues := listarCategoriasPrueba(t, servidor)

	verificarListadoCategorias(
		t,
		categoriasDespues,
		categoriasAntes.Categorias,
	)
}

// TestHTTPPedidoCantidadMaxima verifica el rechazo
// de cantidades superiores al stock disponible.
func TestHTTPPedidoCantidadMaxima(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	maxInt := int(^uint(0) >> 1)

	verificarErrorPedido(
		t,
		servidor,
		http.MethodPost,
		"/pedidos",
		SolicitudPedido{
			ClienteID:  1,
			ProductoID: 2,
			Cantidad:   maxInt,
		},
		http.StatusBadRequest,
	)

	stock := consultarStockPrueba(t, servidor, 2)

	verificarDatosInventario(t, stock, 2, 30)

	crearPedidoPrueba(t, servidor, 1, 2, 1)

	datos := consultarPedidoPrueba(t, servidor, 1)

	verificarDatosPedido(
		t, datos, 1, 1, 2, 1, 10.50, 10.50,
	)
}
