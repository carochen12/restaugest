
package api

import (
	"fmt"
	"math"
	"net/http"
	"testing"
	"time"
)

// prepararDatosPagos registra clientes, productos,
// existencias y pedidos necesarios para las pruebas.
func prepararDatosPagos(t *testing.T, servidor *Servidor) {
	t.Helper()

	prepararDatosPedidos(t, servidor)

	crearPedidoPrueba(t, servidor, 1, 2, 2)
	crearPedidoPrueba(t, servidor, 2, 3, 3)
	crearPedidoPrueba(t, servidor, 1, 4, 1)
}

// registrarPagoPrueba registra un pago mediante HTTP.
func registrarPagoPrueba(
	t *testing.T,
	servidor *Servidor,
	pedidoID int,
	monto float64,
	metodo string,
) {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/pagos",
		SolicitudPago{
			PedidoID: pedidoID,
			Monto:    monto,
			Metodo:   metodo,
		},
	)

	verificarEstado(t, respuesta, http.StatusCreated)

	var datos map[string]string

	decodificarRespuesta(t, respuesta, &datos)

	if datos["mensaje"] != "Pago registrado correctamente" {
		t.Errorf("Mensaje incorrecto: %s", datos["mensaje"])
	}
}

// consultarPagoPrueba consulta un pago mediante HTTP.
func consultarPagoPrueba(
	t *testing.T,
	servidor *Servidor,
	id int,
) RespuestaPago {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		fmt.Sprintf("/pagos/%d", id),
		nil,
	)

	verificarEstado(t, respuesta, http.StatusOK)

	var datos RespuestaPago

	decodificarRespuesta(t, respuesta, &datos)

	return datos
}

// verificarDatosPago comprueba los datos de una transaccion.
func verificarDatosPago(
	t *testing.T,
	datos RespuestaPago,
	id int,
	pedidoID int,
	monto float64,
	metodo string,
) {
	t.Helper()

	if datos.ID != id {
		t.Errorf("ID esperado: %d. Obtenido: %d", id, datos.ID)
	}

	if datos.PedidoID != pedidoID {
		t.Errorf(
			"Pedido esperado: %d. Obtenido: %d",
			pedidoID,
			datos.PedidoID,
		)
	}

	if math.Abs(datos.Monto-monto) > 0.000001 {
		t.Errorf(
			"Monto esperado: %.2f. Obtenido: %.2f",
			monto,
			datos.Monto,
		)
	}

	if datos.Metodo != metodo {
		t.Errorf(
			"Metodo esperado: %s. Obtenido: %s",
			metodo,
			datos.Metodo,
		)
	}

	if datos.Fecha.IsZero() {
		t.Error("La fecha del pago no puede estar vacia")
	}
}

// verificarErrorPago comprueba respuestas HTTP de error.
func verificarErrorPago(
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

// TestHTTPRegistrarPago verifica el registro exitoso.
func TestHTTPRegistrarPago(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(t, servidor, 1, 21.00, "efectivo")

	datos := consultarPagoPrueba(t, servidor, 1)

	verificarDatosPago(t, datos, 1, 1, 21.00, "Efectivo")
}

// TestHTTPConsultarPago verifica la consulta exitosa.
func TestHTTPConsultarPago(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(t, servidor, 2, 9.00, "tarjeta")

	datos := consultarPagoPrueba(t, servidor, 1)

	verificarDatosPago(t, datos, 1, 2, 9.00, "Tarjeta")
}

// TestHTTPRegistrarPagoEfectivo verifica el pago en efectivo.
func TestHTTPRegistrarPagoEfectivo(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(t, servidor, 1, 21.00, "efectivo")

	datos := consultarPagoPrueba(t, servidor, 1)

	verificarDatosPago(t, datos, 1, 1, 21.00, "Efectivo")
}

// TestHTTPRegistrarPagoTarjeta verifica el pago con tarjeta.
func TestHTTPRegistrarPagoTarjeta(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(t, servidor, 2, 9.00, "tarjeta")

	datos := consultarPagoPrueba(t, servidor, 1)

	verificarDatosPago(t, datos, 1, 2, 9.00, "Tarjeta")
}

// TestHTTPRegistrarPagoTransferencia verifica transferencias.
func TestHTTPRegistrarPagoTransferencia(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(t, servidor, 3, 4.50, "transferencia")

	datos := consultarPagoPrueba(t, servidor, 1)

	verificarDatosPago(t, datos, 1, 3, 4.50, "Transferencia")
}

// TestHTTPRegistrarPagosConsecutivos verifica varios pagos.
func TestHTTPRegistrarPagosConsecutivos(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(t, servidor, 1, 21.00, "efectivo")
	registrarPagoPrueba(t, servidor, 2, 9.00, "tarjeta")
	registrarPagoPrueba(t, servidor, 3, 4.50, "transferencia")

	pago1 := consultarPagoPrueba(t, servidor, 1)
	pago2 := consultarPagoPrueba(t, servidor, 2)
	pago3 := consultarPagoPrueba(t, servidor, 3)

	verificarDatosPago(t, pago1, 1, 1, 21.00, "Efectivo")
	verificarDatosPago(t, pago2, 2, 2, 9.00, "Tarjeta")
	verificarDatosPago(t, pago3, 3, 3, 4.50, "Transferencia")

	total := pago1.Monto + pago2.Monto + pago3.Monto

	if math.Abs(total-34.50) > 0.000001 {
		t.Errorf("Total esperado: 34.50. Obtenido: %.2f", total)
	}
}

// TestHTTPRegistrarPagoPedidoInexistente verifica
// el rechazo de pedidos no registrados.
func TestHTTPRegistrarPagoPedidoInexistente(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	verificarErrorPago(
		t,
		servidor,
		http.MethodPost,
		"/pagos",
		SolicitudPago{
			PedidoID: 99,
			Monto:    21.00,
			Metodo:   "efectivo",
		},
		http.StatusBadRequest,
	)
}

// TestHTTPRegistrarPagoSinPedidos verifica
// que no se puedan registrar pagos sin pedidos.
func TestHTTPRegistrarPagoSinPedidos(t *testing.T) {
	servidor := NewServidor()

	verificarErrorPago(
		t,
		servidor,
		http.MethodPost,
		"/pagos",
		SolicitudPago{
			PedidoID: 1,
			Monto:    21.00,
			Metodo:   "efectivo",
		},
		http.StatusBadRequest,
	)
}

// TestHTTPRegistrarPagoDuplicado verifica
// que un pedido no pueda pagarse dos veces.
func TestHTTPRegistrarPagoDuplicado(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(t, servidor, 1, 21.00, "efectivo")

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/pagos",
		SolicitudPago{
			PedidoID: 1,
			Monto:    21.00,
			Metodo:   "efectivo",
		},
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"el pedido ya tiene un pago registrado",
	)

	datos := consultarPagoPrueba(t, servidor, 1)

	verificarDatosPago(t, datos, 1, 1, 21.00, "Efectivo")

	verificarErrorPago(
		t,
		servidor,
		http.MethodGet,
		"/pagos/2",
		nil,
		http.StatusNotFound,
	)
}

// TestHTTPRegistrarPagoDuplicadoOtroMetodo verifica
// que cambiar el metodo no permita duplicar un pago.
func TestHTTPRegistrarPagoDuplicadoOtroMetodo(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(t, servidor, 1, 21.00, "efectivo")

	for _, metodo := range []string{"tarjeta", "transferencia"} {
		t.Run(metodo, func(t *testing.T) {
			respuesta := ejecutarSolicitud(
				t,
				servidor,
				http.MethodPost,
				"/pagos",
				SolicitudPago{
					PedidoID: 1,
					Monto:    21.00,
					Metodo:   metodo,
				},
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"el pedido ya tiene un pago registrado",
			)
		})
	}
}

// TestHTTPRegistrarPagoMontoIncorrecto verifica
// que el monto coincida con el total del pedido.
func TestHTTPRegistrarPagoMontoIncorrecto(t *testing.T) {
	casos := []struct {
		nombre string
		monto  float64
	}{
		{"Monto inferior", 10.00},
		{"Monto superior", 30.00},
		{"Un centavo menos", 20.99},
		{"Un centavo mas", 21.01},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			prepararDatosPagos(t, servidor)

			respuesta := ejecutarSolicitud(
				t,
				servidor,
				http.MethodPost,
				"/pagos",
				SolicitudPago{
					PedidoID: 1,
					Monto:    caso.monto,
					Metodo:   "efectivo",
				},
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"el monto debe coincidir con el total del pedido",
			)
		})
	}
}

// TestHTTPRegistrarPagoPrecisionDecimal verifica
// el rechazo de montos con mas de dos decimales.
func TestHTTPRegistrarPagoPrecisionDecimal(t *testing.T) {
	for _, monto := range []float64{21.001, 21.005, 21.009} {
		t.Run(fmt.Sprintf("%.3f", monto), func(t *testing.T) {
			servidor := NewServidor()

			prepararDatosPagos(t, servidor)

			verificarErrorPago(
				t,
				servidor,
				http.MethodPost,
				"/pagos",
				SolicitudPago{
					PedidoID: 1,
					Monto:    monto,
					Metodo:   "efectivo",
				},
				http.StatusBadRequest,
			)
		})
	}
}

// TestHTTPRegistrarPagoMetodoInvalido verifica
// el rechazo de metodos no implementados.
func TestHTTPRegistrarPagoMetodoInvalido(t *testing.T) {
	metodos := []string{
		"cheque",
		"bitcoin",
		"desconocido",
		"12345",
		"paypal",
	}

	for _, metodo := range metodos {
		t.Run(metodo, func(t *testing.T) {
			servidor := NewServidor()

			prepararDatosPagos(t, servidor)

			verificarErrorPago(
				t,
				servidor,
				http.MethodPost,
				"/pagos",
				SolicitudPago{
					PedidoID: 1,
					Monto:    21.00,
					Metodo:   metodo,
				},
				http.StatusBadRequest,
			)
		})
	}
}

// TestHTTPRegistrarPagoDatosInvalidos verifica
// identificadores, montos y metodos invalidos.
func TestHTTPRegistrarPagoDatosInvalidos(t *testing.T) {
	casos := []struct {
		nombre    string
		solicitud SolicitudPago
	}{
		{"Pedido cero", SolicitudPago{0, 21.00, "efectivo"}},
		{"Pedido negativo", SolicitudPago{-1, 21.00, "efectivo"}},
		{"Monto cero", SolicitudPago{1, 0, "efectivo"}},
		{"Monto negativo", SolicitudPago{1, -21.00, "efectivo"}},
		{"Monto decimal negativo", SolicitudPago{1, -0.50, "efectivo"}},
		{"Metodo vacio", SolicitudPago{1, 21.00, ""}},
		{"Metodo espacios", SolicitudPago{1, 21.00, "   "}},
		{"Metodo tabulaciones", SolicitudPago{1, 21.00, "\t"}},
		{"Todos invalidos", SolicitudPago{0, 0, ""}},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitud(
				t,
				servidor,
				http.MethodPost,
				"/pagos",
				caso.solicitud,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"El pedido, monto y metodo de pago deben ser validos",
			)
		})
	}
}

// TestHTTPRegistrarPagoCamposFaltantes verifica
// la ausencia de campos obligatorios.
func TestHTTPRegistrarPagoCamposFaltantes(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{"Pedido faltante", `{"monto":21,"metodo":"efectivo"}`},
		{"Monto faltante", `{"pedido_id":1,"metodo":"efectivo"}`},
		{"Metodo faltante", `{"pedido_id":1,"monto":21}`},
		{"Objeto vacio", `{}`},
		{"JSON nulo", `null`},
		{"Pedido nulo", `{"pedido_id":null,"monto":21,"metodo":"efectivo"}`},
		{"Monto nulo", `{"pedido_id":1,"monto":null,"metodo":"efectivo"}`},
		{"Metodo nulo", `{"pedido_id":1,"monto":21,"metodo":null}`},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/pagos",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"El pedido, monto y metodo de pago deben ser validos",
			)
		})
	}
}

// TestHTTPRegistrarPagoJSONMalformado verifica
// solicitudes con sintaxis JSON incorrecta.
func TestHTTPRegistrarPagoJSONMalformado(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{"Objeto incompleto", `{"pedido_id":1`},
		{"Texto incorrecto", `datos incorrectos`},
		{"Coma incorrecta", `{"pedido_id":1,}`},
		{"Valor incompleto", `{"monto":}`},
		{"Cuerpo vacio", ""},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/pagos",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Los datos JSON del pago no son validos",
			)
		})
	}
}

// TestHTTPRegistrarPagoCamposDesconocidos verifica
// que no se acepten campos adicionales.
func TestHTTPRegistrarPagoCamposDesconocidos(t *testing.T) {
	casos := []string{
		`{"pedido_id":1,"monto":21,"metodo":"efectivo","id":99}`,
		`{"pedido_id":1,"monto":21,"metodo":"efectivo","estado":"pagado"}`,
		`{"pedido_id":1,"monto":21,"metodo":"efectivo","fecha":"2026-12-10"}`,
		`{"pedido_id":1,"monto":21,"metodo":"efectivo","cliente_id":1}`,
	}

	for i, cuerpo := range casos {
		t.Run(fmt.Sprintf("Caso_%d", i+1), func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/pagos",
				cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Los datos JSON del pago no son validos",
			)
		})
	}
}

// TestHTTPRegistrarPagoTiposIncorrectos verifica
// tipos incompatibles y valores fuera de rango.
func TestHTTPRegistrarPagoTiposIncorrectos(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{"Pedido cadena", `{"pedido_id":"1","monto":21,"metodo":"efectivo"}`},
		{"Pedido decimal", `{"pedido_id":1.5,"monto":21,"metodo":"efectivo"}`},
		{"Pedido booleano", `{"pedido_id":true,"monto":21,"metodo":"efectivo"}`},
		{"Pedido arreglo", `{"pedido_id":[1],"monto":21,"metodo":"efectivo"}`},
		{"Monto cadena", `{"pedido_id":1,"monto":"21","metodo":"efectivo"}`},
		{"Monto booleano", `{"pedido_id":1,"monto":true,"metodo":"efectivo"}`},
		{"Monto arreglo", `{"pedido_id":1,"monto":[21],"metodo":"efectivo"}`},
		{"Monto objeto", `{"pedido_id":1,"monto":{},"metodo":"efectivo"}`},
		{"Metodo numerico", `{"pedido_id":1,"monto":21,"metodo":123}`},
		{"Metodo booleano", `{"pedido_id":1,"monto":21,"metodo":true}`},
		{"Metodo arreglo", `{"pedido_id":1,"monto":21,"metodo":["efectivo"]}`},
		{"Metodo objeto", `{"pedido_id":1,"monto":21,"metodo":{}}`},
		{"Pedido fuera de rango", `{"pedido_id":999999999999999999999999,"monto":21,"metodo":"efectivo"}`},
		{"Monto fuera de rango", `{"pedido_id":1,"monto":1e309,"metodo":"efectivo"}`},
		{"Arreglo JSON", `[]`},
		{"Cadena JSON", `"pago"`},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/pagos",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Los datos JSON del pago no son validos",
			)
		})
	}
}

// TestHTTPConsultarPagoInexistente verifica HTTP 404.
func TestHTTPConsultarPagoInexistente(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(t, servidor, 1, 21.00, "efectivo")

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/pagos/99",
		nil,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusNotFound,
		"pago con ID 99 no encontrado",
	)
}

// TestHTTPConsultarPagoSinRegistros verifica
// la consulta cuando no existen pagos.
func TestHTTPConsultarPagoSinRegistros(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/pagos/1",
		nil,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusNotFound,
		"pago con ID 1 no encontrado",
	)
}

// TestHTTPConsultarPagoIDInvalido verifica
// identificadores incorrectos en la URL.
func TestHTTPConsultarPagoIDInvalido(t *testing.T) {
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
				"/pagos/"+id,
				nil,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"El identificador del pago no es valido",
			)
		})
	}
}

// TestHTTPPagoNormalizacionMetodo verifica
// mayusculas, minusculas y espacios externos.
func TestHTTPPagoNormalizacionMetodo(t *testing.T) {
	casos := []struct {
		entrada  string
		esperado string
	}{
		{"EFECTIVO", "Efectivo"},
		{"Efectivo", "Efectivo"},
		{"  efectivo  ", "Efectivo"},
		{"TARJETA", "Tarjeta"},
		{"  Tarjeta  ", "Tarjeta"},
		{"TRANSFERENCIA", "Transferencia"},
		{"  Transferencia  ", "Transferencia"},
		{"tRaNsFeReNcIa", "Transferencia"},
	}

	for i, caso := range casos {
		t.Run(fmt.Sprintf("Caso_%d", i+1), func(t *testing.T) {
			servidor := NewServidor()

			prepararDatosPagos(t, servidor)

			registrarPagoPrueba(
				t,
				servidor,
				1,
				21.00,
				caso.entrada,
			)

			datos := consultarPagoPrueba(t, servidor, 1)

			verificarDatosPago(
				t, datos, 1, 1, 21.00, caso.esperado,
			)
		})
	}
}

// TestHTTPPagoMontoDecimal verifica pagos decimales.
func TestHTTPPagoMontoDecimal(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(t, servidor, 3, 4.50, "tarjeta")

	datos := consultarPagoPrueba(t, servidor, 1)

	verificarDatosPago(t, datos, 1, 3, 4.50, "Tarjeta")
}

// TestHTTPPagoMontoDecimalCalculado verifica
// el pago de un pedido con precio decimal.
func TestHTTPPagoMontoDecimalCalculado(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	agregarProductoPrueba(
		t, servidor, "Cafe especial", 2.35, 3,
	)

	registrarStockPrueba(t, servidor, 5, 20)

	crearPedidoPrueba(t, servidor, 1, 5, 3)

	registrarPagoPrueba(t, servidor, 1, 7.05, "efectivo")

	datos := consultarPagoPrueba(t, servidor, 1)

	verificarDatosPago(t, datos, 1, 1, 7.05, "Efectivo")
}

// TestHTTPPagoFecha verifica la fecha de la transaccion.
func TestHTTPPagoFecha(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	antes := time.Now()

	registrarPagoPrueba(t, servidor, 1, 21.00, "efectivo")

	despues := time.Now()

	datos := consultarPagoPrueba(t, servidor, 1)

	if datos.Fecha.Before(antes) {
		t.Error("La fecha del pago es anterior a su registro")
	}

	if datos.Fecha.After(despues) {
		t.Error("La fecha del pago es posterior a su registro")
	}
}

// TestHTTPPagoMensajeRegistro verifica la respuesta POST.
func TestHTTPPagoMensajeRegistro(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/pagos",
		SolicitudPago{
			PedidoID: 1,
			Monto:    21.00,
			Metodo:   "efectivo",
		},
	)

	verificarEstado(t, respuesta, http.StatusCreated)

	var datos map[string]string

	decodificarRespuesta(t, respuesta, &datos)

	if len(datos) != 1 {
		t.Error("La respuesta debe contener un solo campo")
	}

	if datos["mensaje"] != "Pago registrado correctamente" {
		t.Error("Mensaje de registro incorrecto")
	}
}

// TestHTTPPagoRespuestaJSON verifica
// los cinco campos de la respuesta GET.
func TestHTTPPagoRespuestaJSON(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(t, servidor, 1, 21.00, "efectivo")

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/pagos/1",
		nil,
	)

	verificarEstado(t, respuesta, http.StatusOK)

	var datos map[string]any

	decodificarRespuesta(t, respuesta, &datos)

	if len(datos) != 5 {
		t.Errorf(
			"Se esperaban 5 campos. Obtenidos: %d",
			len(datos),
		)
	}

	esperados := map[string]float64{
		"id":        1,
		"pedido_id": 1,
		"monto":     21.00,
	}

	for campo, esperado := range esperados {
		valor, correcto := datos[campo].(float64)

		if !correcto || math.Abs(valor-esperado) > 0.000001 {
			t.Errorf("Campo JSON incorrecto: %s", campo)
		}
	}

	metodo, correcto := datos["metodo"].(string)

	if !correcto || metodo != "Efectivo" {
		t.Error("El metodo de pago es incorrecto")
	}

	fecha, correcto := datos["fecha"].(string)

	if !correcto {
		t.Fatal("La fecha debe ser una cadena JSON")
	}

	_, err := time.Parse(time.RFC3339Nano, fecha)

	verificarExito(t, err)
}

// TestHTTPPagoIntegridad verifica que las solicitudes
// invalidas no modifiquen las transacciones existentes.
func TestHTTPPagoIntegridad(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(t, servidor, 1, 21.00, "efectivo")

	original := consultarPagoPrueba(t, servidor, 1)

	casos := []SolicitudPago{
		{PedidoID: 1, Monto: 21.00, Metodo: "tarjeta"},
		{PedidoID: 99, Monto: 21.00, Metodo: "efectivo"},
		{PedidoID: 2, Monto: 5.00, Metodo: "efectivo"},
		{PedidoID: 2, Monto: -9.00, Metodo: "efectivo"},
		{PedidoID: 2, Monto: 9.00, Metodo: "desconocido"},
		{PedidoID: 2, Monto: 0, Metodo: "efectivo"},
	}

	for _, solicitud := range casos {
		verificarErrorPago(
			t,
			servidor,
			http.MethodPost,
			"/pagos",
			solicitud,
			http.StatusBadRequest,
		)
	}

	respuesta := ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPost,
		"/pagos",
		`{"monto":`,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"Los datos JSON del pago no son validos",
	)

	datos := consultarPagoPrueba(t, servidor, 1)

	verificarDatosPago(t, datos, 1, 1, 21.00, "Efectivo")

	if !datos.Fecha.Equal(original.Fecha) {
		t.Error("La fecha del pago original fue modificada")
	}

	verificarErrorPago(
		t,
		servidor,
		http.MethodGet,
		"/pagos/2",
		nil,
		http.StatusNotFound,
	)

	registrarPagoPrueba(t, servidor, 2, 9.00, "tarjeta")

	pago2 := consultarPagoPrueba(t, servidor, 2)

	verificarDatosPago(t, pago2, 2, 2, 9.00, "Tarjeta")
}

// TestHTTPPagoIdentificadoresConsecutivos verifica
// que los pagos fallidos no consuman identificadores.
func TestHTTPPagoIdentificadoresConsecutivos(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	verificarErrorPago(
		t,
		servidor,
		http.MethodPost,
		"/pagos",
		SolicitudPago{
			PedidoID: 1,
			Monto:    10.00,
			Metodo:   "efectivo",
		},
		http.StatusBadRequest,
	)

	registrarPagoPrueba(t, servidor, 1, 21.00, "efectivo")

	verificarErrorPago(
		t,
		servidor,
		http.MethodPost,
		"/pagos",
		SolicitudPago{
			PedidoID: 2,
			Monto:    9.00,
			Metodo:   "desconocido",
		},
		http.StatusBadRequest,
	)

	registrarPagoPrueba(t, servidor, 2, 9.00, "tarjeta")

	pago1 := consultarPagoPrueba(t, servidor, 1)
	pago2 := consultarPagoPrueba(t, servidor, 2)

	verificarDatosPago(t, pago1, 1, 1, 21.00, "Efectivo")
	verificarDatosPago(t, pago2, 2, 2, 9.00, "Tarjeta")

	verificarErrorPago(
		t,
		servidor,
		http.MethodGet,
		"/pagos/3",
		nil,
		http.StatusNotFound,
	)
}

// TestHTTPPagoOrdenRegistro verifica que el ID del pago
// sea independiente del ID del pedido.
func TestHTTPPagoOrdenRegistro(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(t, servidor, 3, 4.50, "transferencia")
	registrarPagoPrueba(t, servidor, 1, 21.00, "efectivo")
	registrarPagoPrueba(t, servidor, 2, 9.00, "tarjeta")

	pago1 := consultarPagoPrueba(t, servidor, 1)
	pago2 := consultarPagoPrueba(t, servidor, 2)
	pago3 := consultarPagoPrueba(t, servidor, 3)

	verificarDatosPago(t, pago1, 1, 3, 4.50, "Transferencia")
	verificarDatosPago(t, pago2, 2, 1, 21.00, "Efectivo")
	verificarDatosPago(t, pago3, 3, 2, 9.00, "Tarjeta")
}

// TestHTTPPagoServidoresIndependientes verifica
// el aislamiento de las transacciones.
func TestHTTPPagoServidoresIndependientes(t *testing.T) {
	servidor1 := NewServidor()
	servidor2 := NewServidor()

	prepararDatosPagos(t, servidor1)
	prepararDatosPagos(t, servidor2)

	registrarPagoPrueba(t, servidor1, 1, 21.00, "efectivo")

	verificarErrorPago(
		t,
		servidor2,
		http.MethodGet,
		"/pagos/1",
		nil,
		http.StatusNotFound,
	)

	registrarPagoPrueba(t, servidor2, 2, 9.00, "tarjeta")

	pago1 := consultarPagoPrueba(t, servidor1, 1)
	pago2 := consultarPagoPrueba(t, servidor2, 1)

	verificarDatosPago(t, pago1, 1, 1, 21.00, "Efectivo")
	verificarDatosPago(t, pago2, 1, 2, 9.00, "Tarjeta")
}

// TestHTTPPagoConsultasRepetidas verifica
// que las consultas no alteren las transacciones.
func TestHTTPPagoConsultasRepetidas(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(t, servidor, 1, 21.00, "efectivo")

	original := consultarPagoPrueba(t, servidor, 1)

	for i := 0; i < 10; i++ {
		datos := consultarPagoPrueba(t, servidor, 1)

		verificarDatosPago(t, datos, 1, 1, 21.00, "Efectivo")

		if !datos.Fecha.Equal(original.Fecha) {
			t.Error("La fecha original fue modificada")
		}
	}
}

// TestHTTPPagoRelacionPedidos verifica
// que el pago no modifique los datos del pedido.
func TestHTTPPagoRelacionPedidos(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	antes := consultarPedidoPrueba(t, servidor, 1)

	registrarPagoPrueba(t, servidor, 1, 21.00, "efectivo")

	despues := consultarPedidoPrueba(t, servidor, 1)

	verificarDatosPedido(
		t, despues, 1, 1, 2, 2, 10.50, 21.00,
	)

	if !antes.Fecha.Equal(despues.Fecha) {
		t.Error("La fecha original del pedido fue modificada")
	}
}

// TestHTTPPagoInventarioIndependiente verifica
// que pagar no vuelva a descontar existencias.
func TestHTTPPagoInventarioIndependiente(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	esperados := []int{20, 28, 47, 14}

	for i, cantidad := range esperados {
		stock := consultarStockPrueba(t, servidor, i+1)

		verificarDatosInventario(t, stock, i+1, cantidad)
	}

	registrarPagoPrueba(t, servidor, 1, 21.00, "efectivo")
	registrarPagoPrueba(t, servidor, 2, 9.00, "tarjeta")
	registrarPagoPrueba(t, servidor, 3, 4.50, "transferencia")

	total := 0

	for i, cantidad := range esperados {
		stock := consultarStockPrueba(t, servidor, i+1)

		verificarDatosInventario(t, stock, i+1, cantidad)

		total += stock.Cantidad
	}

	if total != 109 {
		t.Errorf("Stock esperado: 109. Obtenido: %d", total)
	}
}

// TestHTTPPagoModulosIndependientes verifica
// la conservacion de clientes, empleados y productos.
func TestHTTPPagoModulosIndependientes(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarEmpleadoPrueba(
		t, servidor, "Juan Martinez", "Chef", 850,
	)

	productosAntes := listarProductosPrueba(t, servidor)
	categoriasAntes := listarCategoriasPrueba(t, servidor)

	registrarPagoPrueba(t, servidor, 1, 21.00, "efectivo")

	cliente := consultarClientePrueba(t, servidor, 1)

	verificarDatosCliente(
		t,
		cliente,
		1,
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	empleado := consultarEmpleadoPrueba(t, servidor, 1)

	verificarDatosEmpleado(
		t, empleado, 1, "Juan Martinez", "Chef", 850,
	)

	productosDespues := listarProductosPrueba(t, servidor)
	categoriasDespues := listarCategoriasPrueba(t, servidor)

	verificarListadoProductos(
		t, productosDespues, productosAntes.Productos,
	)

	verificarListadoCategorias(
		t, categoriasDespues, categoriasAntes.Categorias,
	)
}

// TestHTTPPagoRecuperacionTrasError verifica
// que un pago rechazado pueda corregirse.
func TestHTTPPagoRecuperacionTrasError(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	verificarErrorPago(
		t,
		servidor,
		http.MethodPost,
		"/pagos",
		SolicitudPago{
			PedidoID: 3,
			Monto:    2.00,
			Metodo:   "efectivo",
		},
		http.StatusBadRequest,
	)

	registrarPagoPrueba(t, servidor, 3, 4.50, "efectivo")

	datos := consultarPagoPrueba(t, servidor, 1)

	verificarDatosPago(t, datos, 1, 3, 4.50, "Efectivo")
}

// TestHTTPPagoMontoMaximo verifica el rechazo
// de un monto que excede el total del pedido.
func TestHTTPPagoMontoMaximo(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	verificarErrorPago(
		t,
		servidor,
		http.MethodPost,
		"/pagos",
		SolicitudPago{
			PedidoID: 1,
			Monto:    math.MaxFloat64,
			Metodo:   "efectivo",
		},
		http.StatusBadRequest,
	)

	registrarPagoPrueba(t, servidor, 1, 21.00, "efectivo")

	datos := consultarPagoPrueba(t, servidor, 1)

	verificarDatosPago(t, datos, 1, 1, 21.00, "Efectivo")
}
