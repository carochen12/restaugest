
package api

import (
	"fmt"
	"math"
	"net/http"
	"net/url"
	"testing"
	"time"
)

// prepararDatosReportes registra los datos necesarios
// para evaluar los reportes de ventas.
func prepararDatosReportes(t *testing.T, servidor *Servidor) {
	t.Helper()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(t, servidor, 1, 21.00, "efectivo")
	registrarPagoPrueba(t, servidor, 2, 9.00, "tarjeta")
	registrarPagoPrueba(t, servidor, 3, 4.50, "transferencia")
}

// periodoReportePrueba obtiene las fechas de los pagos
// sin depender de una fecha fija de ejecucion.
func periodoReportePrueba(
	t *testing.T,
	servidor *Servidor,
) (string, string) {
	t.Helper()

	primero := consultarPagoPrueba(t, servidor, 1)
	ultimo := consultarPagoPrueba(t, servidor, 3)

	inicio := primero.Fecha.In(time.Local).Format("2006-01-02")
	fin := ultimo.Fecha.In(time.Local).Format("2006-01-02")

	return inicio, fin
}

// rutaReportePrueba construye la URL del servicio.
func rutaReportePrueba(inicio, fin string) string {
	parametros := url.Values{}

	parametros.Set("fecha_inicio", inicio)
	parametros.Set("fecha_fin", fin)

	return "/reportes/ventas?" + parametros.Encode()
}

// consultarReportePrueba ejecuta una consulta HTTP.
func consultarReportePrueba(
	t *testing.T,
	servidor *Servidor,
	inicio, fin string,
) RespuestaReporteVentas {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		rutaReportePrueba(inicio, fin),
		nil,
	)

	verificarEstado(t, respuesta, http.StatusOK)

	var datos RespuestaReporteVentas

	decodificarRespuesta(t, respuesta, &datos)

	return datos
}

// verificarMontoReporte compara cantidades monetarias.
func verificarMontoReporte(
	t *testing.T,
	campo string,
	obtenido, esperado float64,
) {
	t.Helper()

	if math.Abs(obtenido-esperado) > 0.000001 {
		t.Errorf(
			"%s esperado: %.2f. Obtenido: %.2f",
			campo,
			esperado,
			obtenido,
		)
	}
}

// verificarDatosReporte comprueba todos los resultados.
func verificarDatosReporte(
	t *testing.T,
	datos RespuestaReporteVentas,
	inicio, fin string,
	cantidad int,
	total, promedio float64,
	efectivo, tarjeta, transferencia float64,
) {
	t.Helper()

	if datos.FechaInicio != inicio {
		t.Errorf(
			"Fecha inicial esperada: %s. Obtenida: %s",
			inicio,
			datos.FechaInicio,
		)
	}

	if datos.FechaFin != fin {
		t.Errorf(
			"Fecha final esperada: %s. Obtenida: %s",
			fin,
			datos.FechaFin,
		)
	}

	if datos.CantidadPagos != cantidad {
		t.Errorf(
			"Cantidad esperada: %d. Obtenida: %d",
			cantidad,
			datos.CantidadPagos,
		)
	}

	verificarMontoReporte(
		t, "Total de ventas", datos.TotalVentas, total,
	)

	verificarMontoReporte(
		t, "Promedio de ventas", datos.PromedioVenta, promedio,
	)

	if len(datos.TotalPorMetodo) != 3 {
		t.Errorf(
			"Se esperaban 3 metodos de pago. Obtenidos: %d",
			len(datos.TotalPorMetodo),
		)
	}

	esperados := map[string]float64{
		"efectivo":      efectivo,
		"tarjeta":       tarjeta,
		"transferencia": transferencia,
	}

	for metodo, esperado := range esperados {
		obtenido, existe := datos.TotalPorMetodo[metodo]

		if !existe {
			t.Errorf("No existe el metodo: %s", metodo)
			continue
		}

		verificarMontoReporte(
			t, metodo, obtenido, esperado,
		)
	}
}

// verificarErrorReporte comprueba respuestas invalidas.
func verificarErrorReporte(
	t *testing.T,
	servidor *Servidor,
	ruta string,
	mensaje string,
) {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		ruta,
		nil,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		mensaje,
	)
}

// TestHTTPGenerarReporteVentas verifica el reporte completo.
func TestHTTPGenerarReporteVentas(t *testing.T) {
	servidor := NewServidor()

	prepararDatosReportes(t, servidor)

	inicio, fin := periodoReportePrueba(t, servidor)

	datos := consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	verificarDatosReporte(
		t, datos, inicio, fin,
		3, 34.50, 11.50,
		21.00, 9.00, 4.50,
	)
}

// TestHTTPReporteCantidadPagos verifica el numero de pagos.
func TestHTTPReporteCantidadPagos(t *testing.T) {
	servidor := NewServidor()

	prepararDatosReportes(t, servidor)

	inicio, fin := periodoReportePrueba(t, servidor)

	datos := consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	if datos.CantidadPagos != 3 {
		t.Errorf(
			"Se esperaban 3 pagos. Obtenidos: %d",
			datos.CantidadPagos,
		)
	}
}

// TestHTTPReporteTotalVentas verifica los ingresos.
func TestHTTPReporteTotalVentas(t *testing.T) {
	servidor := NewServidor()

	prepararDatosReportes(t, servidor)

	inicio, fin := periodoReportePrueba(t, servidor)

	datos := consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	verificarMontoReporte(
		t, "Total", datos.TotalVentas, 34.50,
	)
}

// TestHTTPReportePromedioVentas verifica el promedio.
func TestHTTPReportePromedioVentas(t *testing.T) {
	servidor := NewServidor()

	prepararDatosReportes(t, servidor)

	inicio, fin := periodoReportePrueba(t, servidor)

	datos := consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	verificarMontoReporte(
		t, "Promedio", datos.PromedioVenta, 11.50,
	)
}

// TestHTTPReporteTotalPorMetodo verifica los tres metodos.
func TestHTTPReporteTotalPorMetodo(t *testing.T) {
	servidor := NewServidor()

	prepararDatosReportes(t, servidor)

	inicio, fin := periodoReportePrueba(t, servidor)

	datos := consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	casos := []struct {
		metodo string
		total  float64
	}{
		{"efectivo", 21.00},
		{"tarjeta", 9.00},
		{"transferencia", 4.50},
	}

	for _, caso := range casos {
		t.Run(caso.metodo, func(t *testing.T) {
			total, existe := datos.TotalPorMetodo[caso.metodo]

			if !existe {
				t.Fatalf(
					"Metodo inexistente: %s",
					caso.metodo,
				)
			}

			verificarMontoReporte(
				t, caso.metodo, total, caso.total,
			)
		})
	}
}

// TestHTTPReporteSinPagos verifica un servidor vacio.
func TestHTTPReporteSinPagos(t *testing.T) {
	servidor := NewServidor()

	inicio := "2026-01-01"
	fin := "2026-12-31"

	datos := consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	verificarDatosReporte(
		t, datos, inicio, fin,
		0, 0, 0, 0, 0, 0,
	)
}

// TestHTTPReportePedidosSinPagar verifica que los pedidos
// pendientes no se contabilicen como ingresos.
func TestHTTPReportePedidosSinPagar(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	fecha := time.Now().Format("2006-01-02")

	datos := consultarReportePrueba(
		t, servidor, fecha, fecha,
	)

	verificarDatosReporte(
		t, datos, fecha, fecha,
		0, 0, 0, 0, 0, 0,
	)
}

// TestHTTPReporteUnSoloPago verifica un pago individual.
func TestHTTPReporteUnSoloPago(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(
		t, servidor, 1, 21.00, "efectivo",
	)

	pago := consultarPagoPrueba(t, servidor, 1)

	fecha := pago.Fecha.In(time.Local).Format("2006-01-02")

	datos := consultarReportePrueba(
		t, servidor, fecha, fecha,
	)

	verificarDatosReporte(
		t, datos, fecha, fecha,
		1, 21.00, 21.00,
		21.00, 0, 0,
	)
}

// TestHTTPReportePagosParciales verifica que solamente
// se incluyan los pedidos que ya fueron pagados.
func TestHTTPReportePagosParciales(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(
		t, servidor, 1, 21.00, "efectivo",
	)

	registrarPagoPrueba(
		t, servidor, 2, 9.00, "tarjeta",
	)

	pago1 := consultarPagoPrueba(t, servidor, 1)
	pago2 := consultarPagoPrueba(t, servidor, 2)

	inicio := pago1.Fecha.In(time.Local).Format("2006-01-02")
	fin := pago2.Fecha.In(time.Local).Format("2006-01-02")

	datos := consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	verificarDatosReporte(
		t, datos, inicio, fin,
		2, 30.00, 15.00,
		21.00, 9.00, 0,
	)
}

// TestHTTPReporteMismoMetodo verifica varios pagos
// correspondientes a un mismo metodo.
func TestHTTPReporteMismoMetodo(t *testing.T) {
	casos := []struct {
		metodo        string
		efectivo      float64
		tarjeta       float64
		transferencia float64
	}{
		{"efectivo", 34.50, 0, 0},
		{"tarjeta", 0, 34.50, 0},
		{"transferencia", 0, 0, 34.50},
	}

	for _, caso := range casos {
		t.Run(caso.metodo, func(t *testing.T) {
			servidor := NewServidor()

			prepararDatosPagos(t, servidor)

			registrarPagoPrueba(
				t, servidor, 1, 21.00, caso.metodo,
			)

			registrarPagoPrueba(
				t, servidor, 2, 9.00, caso.metodo,
			)

			registrarPagoPrueba(
				t, servidor, 3, 4.50, caso.metodo,
			)

			inicio, fin := periodoReportePrueba(
				t, servidor,
			)

			datos := consultarReportePrueba(
				t, servidor, inicio, fin,
			)

			verificarDatosReporte(
				t, datos, inicio, fin,
				3, 34.50, 11.50,
				caso.efectivo,
				caso.tarjeta,
				caso.transferencia,
			)
		})
	}
}

// TestHTTPReportePeriodoAmplio verifica un intervalo
// que incluye todos los pagos registrados.
func TestHTTPReportePeriodoAmplio(t *testing.T) {
	servidor := NewServidor()

	prepararDatosReportes(t, servidor)

	primero := consultarPagoPrueba(t, servidor, 1)
	ultimo := consultarPagoPrueba(t, servidor, 3)

	inicio := primero.Fecha.In(time.Local).
		AddDate(0, -1, 0).
		Format("2006-01-02")

	fin := ultimo.Fecha.In(time.Local).
		AddDate(0, 1, 0).
		Format("2006-01-02")

	datos := consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	verificarDatosReporte(
		t, datos, inicio, fin,
		3, 34.50, 11.50,
		21.00, 9.00, 4.50,
	)
}

// TestHTTPReportePeriodoAnterior verifica la exclusion
// de pagos posteriores al intervalo solicitado.
func TestHTTPReportePeriodoAnterior(t *testing.T) {
	servidor := NewServidor()

	prepararDatosReportes(t, servidor)

	pago := consultarPagoPrueba(t, servidor, 1)

	inicio := pago.Fecha.In(time.Local).
		AddDate(0, -1, 0).
		Format("2006-01-02")

	fin := pago.Fecha.In(time.Local).
		AddDate(0, 0, -1).
		Format("2006-01-02")

	datos := consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	verificarDatosReporte(
		t, datos, inicio, fin,
		0, 0, 0, 0, 0, 0,
	)
}

// TestHTTPReportePeriodoPosterior verifica la exclusion
// de pagos anteriores al intervalo solicitado.
func TestHTTPReportePeriodoPosterior(t *testing.T) {
	servidor := NewServidor()

	prepararDatosReportes(t, servidor)

	pago := consultarPagoPrueba(t, servidor, 3)

	inicio := pago.Fecha.In(time.Local).
		AddDate(0, 0, 1).
		Format("2006-01-02")

	fin := pago.Fecha.In(time.Local).
		AddDate(0, 1, 0).
		Format("2006-01-02")

	datos := consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	verificarDatosReporte(
		t, datos, inicio, fin,
		0, 0, 0, 0, 0, 0,
	)
}

// TestHTTPReporteMismoDia verifica fechas inicial
// y final iguales.
func TestHTTPReporteMismoDia(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(
		t, servidor, 1, 21.00, "efectivo",
	)

	pago := consultarPagoPrueba(t, servidor, 1)

	fecha := pago.Fecha.In(time.Local).Format("2006-01-02")

	datos := consultarReportePrueba(
		t, servidor, fecha, fecha,
	)

	verificarDatosReporte(
		t, datos, fecha, fecha,
		1, 21.00, 21.00,
		21.00, 0, 0,
	)
}

// TestHTTPReporteFechasInvertidas verifica HTTP 400.
func TestHTTPReporteFechasInvertidas(t *testing.T) {
	servidor := NewServidor()

	verificarErrorReporte(
		t,
		servidor,
		rutaReportePrueba("2026-12-31", "2026-01-01"),
		"la fecha de inicio no puede ser posterior a la fecha de fin",
	)
}

// TestHTTPReporteParametrosFaltantes verifica
// la ausencia de parametros obligatorios.
func TestHTTPReporteParametrosFaltantes(t *testing.T) {
	casos := []struct {
		nombre string
		ruta   string
	}{
		{
			"Sin fecha inicial",
			"/reportes/ventas?fecha_fin=2026-12-31",
		},
		{
			"Sin fecha final",
			"/reportes/ventas?fecha_inicio=2026-01-01",
		},
		{
			"Sin parametros",
			"/reportes/ventas",
		},
		{
			"Fecha inicial vacia",
			"/reportes/ventas?fecha_inicio=&fecha_fin=2026-12-31",
		},
		{
			"Fecha final vacia",
			"/reportes/ventas?fecha_inicio=2026-01-01&fecha_fin=",
		},
		{
			"Ambas fechas vacias",
			"/reportes/ventas?fecha_inicio=&fecha_fin=",
		},
		{
			"Parametros incorrectos",
			"/reportes/ventas?inicio=2026-01-01&fin=2026-12-31",
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			verificarErrorReporte(
				t,
				servidor,
				caso.ruta,
				"Debe proporcionar fecha_inicio y fecha_fin",
			)
		})
	}
}

// TestHTTPReporteFechaInicioInvalida verifica
// formatos y fechas iniciales incorrectas.
func TestHTTPReporteFechaInicioInvalida(t *testing.T) {
	fechas := []string{
		"01/12/2026",
		"2026/12/01",
		"01-12-2026",
		"2026-13-01",
		"2026-00-01",
		"2026-02-30",
		"2026-02-29",
		"2026-04-31",
		"2026-12-00",
		"2026-12-32",
		"2026",
		"abc",
		"   ",
		"2026-12-01T10:00:00",
	}

	for i, fecha := range fechas {
		t.Run(fmt.Sprintf("Caso_%d", i+1), func(t *testing.T) {
			servidor := NewServidor()

			verificarErrorReporte(
				t,
				servidor,
				rutaReportePrueba(fecha, "2026-12-31"),
				"la fecha de inicio no es valida; use AAAA-MM-DD",
			)
		})
	}
}

// TestHTTPReporteFechaFinInvalida verifica
// formatos y fechas finales incorrectas.
func TestHTTPReporteFechaFinInvalida(t *testing.T) {
	fechas := []string{
		"31/12/2026",
		"2026/12/31",
		"31-12-2026",
		"2026-13-01",
		"2026-00-01",
		"2026-02-30",
		"2026-02-29",
		"2026-04-31",
		"2026-12-00",
		"2026-12-32",
		"2026",
		"abc",
		"   ",
		"2026-12-31T23:59:59",
	}

	for i, fecha := range fechas {
		t.Run(fmt.Sprintf("Caso_%d", i+1), func(t *testing.T) {
			servidor := NewServidor()

			verificarErrorReporte(
				t,
				servidor,
				rutaReportePrueba("2026-01-01", fecha),
				"la fecha de fin no es valida; use AAAA-MM-DD",
			)
		})
	}
}

// TestHTTPReporteAmbasFechasInvalidas verifica
// el orden de validacion de las fechas.
func TestHTTPReporteAmbasFechasInvalidas(t *testing.T) {
	servidor := NewServidor()

	verificarErrorReporte(
		t,
		servidor,
		rutaReportePrueba("incorrecta", "invalida"),
		"la fecha de inicio no es valida; use AAAA-MM-DD",
	)
}

// TestHTTPReporteFechasValidas verifica diferentes
// intervalos permitidos por el calendario.
func TestHTTPReporteFechasValidas(t *testing.T) {
	casos := []struct {
		nombre string
		inicio string
		fin    string
	}{
		{"Un dia", "2026-12-10", "2026-12-10"},
		{"Un mes", "2026-12-01", "2026-12-31"},
		{"Un anio", "2026-01-01", "2026-12-31"},
		{"Cambio de anio", "2026-12-31", "2027-01-01"},
		{"Anio bisiesto", "2024-02-29", "2024-02-29"},
		{"Febrero", "2026-02-01", "2026-02-28"},
		{"Abril", "2026-04-01", "2026-04-30"},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			datos := consultarReportePrueba(
				t, servidor, caso.inicio, caso.fin,
			)

			verificarDatosReporte(
				t, datos, caso.inicio, caso.fin,
				0, 0, 0, 0, 0, 0,
			)
		})
	}
}

// TestHTTPReporteRespuestaJSON verifica la estructura
// completa de la respuesta del servicio web.
func TestHTTPReporteRespuestaJSON(t *testing.T) {
	servidor := NewServidor()

	prepararDatosReportes(t, servidor)

	inicio, fin := periodoReportePrueba(t, servidor)

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		rutaReportePrueba(inicio, fin),
		nil,
	)

	verificarEstado(t, respuesta, http.StatusOK)

	var datos map[string]any

	decodificarRespuesta(t, respuesta, &datos)

	if len(datos) != 6 {
		t.Errorf(
			"Se esperaban 6 campos JSON. Obtenidos: %d",
			len(datos),
		)
	}

	if datos["fecha_inicio"] != inicio {
		t.Error("Campo fecha_inicio incorrecto")
	}

	if datos["fecha_fin"] != fin {
		t.Error("Campo fecha_fin incorrecto")
	}

	esperados := map[string]float64{
		"cantidad_pagos": 3,
		"total_ventas":   34.50,
		"promedio_venta": 11.50,
	}

	for campo, esperado := range esperados {
		valor, correcto := datos[campo].(float64)

		if !correcto {
			t.Errorf("Tipo JSON incorrecto: %s", campo)
			continue
		}

		verificarMontoReporte(
			t, campo, valor, esperado,
		)
	}

	metodos, correcto := datos["total_por_metodo"].(map[string]any)

	if !correcto {
		t.Fatal("total_por_metodo debe ser un objeto JSON")
	}

	if len(metodos) != 3 {
		t.Error("Se esperaban tres metodos de pago")
	}

	totales := map[string]float64{
		"efectivo":      21.00,
		"tarjeta":       9.00,
		"transferencia": 4.50,
	}

	for metodo, esperado := range totales {
		valor, correcto := metodos[metodo].(float64)

		if !correcto {
			t.Errorf("Metodo JSON incorrecto: %s", metodo)
			continue
		}

		verificarMontoReporte(
			t, metodo, valor, esperado,
		)
	}
}

// TestHTTPReporteConsistenciaTotales verifica que
// los ingresos por metodo coincidan con el total.
func TestHTTPReporteConsistenciaTotales(t *testing.T) {
	servidor := NewServidor()

	prepararDatosReportes(t, servidor)

	inicio, fin := periodoReportePrueba(t, servidor)

	datos := consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	suma := 0.0

	for _, total := range datos.TotalPorMetodo {
		suma += total
	}

	verificarMontoReporte(
		t, "Suma por metodo", suma, datos.TotalVentas,
	)

	promedio := datos.TotalVentas / float64(datos.CantidadPagos)

	verificarMontoReporte(
		t, "Promedio", promedio, datos.PromedioVenta,
	)
}

// TestHTTPReporteRedondeoPromedio verifica el
// redondeo monetario a dos decimales.
func TestHTTPReporteRedondeoPromedio(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPedidos(t, servidor)

	agregarProductoPrueba(
		t, servidor, "Cafe especial", 2.35, 3,
	)

	registrarStockPrueba(t, servidor, 5, 20)

	crearPedidoPrueba(t, servidor, 1, 5, 1)
	crearPedidoPrueba(t, servidor, 1, 3, 1)
	crearPedidoPrueba(t, servidor, 2, 4, 1)

	registrarPagoPrueba(t, servidor, 1, 2.35, "efectivo")
	registrarPagoPrueba(t, servidor, 2, 3.00, "tarjeta")
	registrarPagoPrueba(t, servidor, 3, 4.50, "transferencia")

	inicio, fin := periodoReportePrueba(t, servidor)

	datos := consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	verificarDatosReporte(
		t, datos, inicio, fin,
		3, 9.85, 3.28,
		2.35, 3.00, 4.50,
	)
}

// TestHTTPReporteActualizacionVentas verifica que
// nuevos pagos se reflejen en consultas posteriores.
func TestHTTPReporteActualizacionVentas(t *testing.T) {
	servidor := NewServidor()

	prepararDatosPagos(t, servidor)

	registrarPagoPrueba(t, servidor, 1, 21.00, "efectivo")

	pago := consultarPagoPrueba(t, servidor, 1)

	inicio := pago.Fecha.In(time.Local).Format("2006-01-02")

	fin := pago.Fecha.In(time.Local).
		AddDate(0, 0, 1).
		Format("2006-01-02")

	reporte1 := consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	verificarDatosReporte(
		t, reporte1, inicio, fin,
		1, 21.00, 21.00,
		21.00, 0, 0,
	)

	registrarPagoPrueba(t, servidor, 2, 9.00, "tarjeta")

	reporte2 := consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	verificarDatosReporte(
		t, reporte2, inicio, fin,
		2, 30.00, 15.00,
		21.00, 9.00, 0,
	)

	registrarPagoPrueba(
		t, servidor, 3, 4.50, "transferencia",
	)

	reporte3 := consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	verificarDatosReporte(
		t, reporte3, inicio, fin,
		3, 34.50, 11.50,
		21.00, 9.00, 4.50,
	)
}

// TestHTTPReportePagoDuplicado verifica que un pago
// rechazado no incremente los ingresos.
func TestHTTPReportePagoDuplicado(t *testing.T) {
	servidor := NewServidor()

	prepararDatosReportes(t, servidor)

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/pagos",
		SolicitudPago{
			PedidoID: 1,
			Monto:    21.00,
			Metodo:   "tarjeta",
		},
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"el pedido ya tiene un pago registrado",
	)

	inicio, fin := periodoReportePrueba(t, servidor)

	datos := consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	verificarDatosReporte(
		t, datos, inicio, fin,
		3, 34.50, 11.50,
		21.00, 9.00, 4.50,
	)
}

// TestHTTPReporteIntegridad verifica que consultas
// invalidas no modifiquen los ingresos registrados.
func TestHTTPReporteIntegridad(t *testing.T) {
	servidor := NewServidor()

	prepararDatosReportes(t, servidor)

	verificarErrorReporte(
		t,
		servidor,
		"/reportes/ventas",
		"Debe proporcionar fecha_inicio y fecha_fin",
	)

	verificarErrorReporte(
		t,
		servidor,
		rutaReportePrueba("incorrecta", "2026-12-31"),
		"la fecha de inicio no es valida; use AAAA-MM-DD",
	)

	verificarErrorReporte(
		t,
		servidor,
		rutaReportePrueba("2026-12-31", "2026-01-01"),
		"la fecha de inicio no puede ser posterior a la fecha de fin",
	)

	inicio, fin := periodoReportePrueba(t, servidor)

	datos := consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	verificarDatosReporte(
		t, datos, inicio, fin,
		3, 34.50, 11.50,
		21.00, 9.00, 4.50,
	)
}

// TestHTTPReporteConsultasRepetidas verifica que
// generar reportes no altere las transacciones.
func TestHTTPReporteConsultasRepetidas(t *testing.T) {
	servidor := NewServidor()

	prepararDatosReportes(t, servidor)

	inicio, fin := periodoReportePrueba(t, servidor)

	for i := 0; i < 10; i++ {
		datos := consultarReportePrueba(
			t, servidor, inicio, fin,
		)

		verificarDatosReporte(
			t, datos, inicio, fin,
			3, 34.50, 11.50,
			21.00, 9.00, 4.50,
		)
	}
}

// TestHTTPReporteServidoresIndependientes verifica
// el aislamiento de los datos entre servidores.
func TestHTTPReporteServidoresIndependientes(t *testing.T) {
	servidor1 := NewServidor()
	servidor2 := NewServidor()

	prepararDatosReportes(t, servidor1)

	inicio, fin := periodoReportePrueba(t, servidor1)

	reporte1 := consultarReportePrueba(
		t, servidor1, inicio, fin,
	)

	reporte2 := consultarReportePrueba(
		t, servidor2, inicio, fin,
	)

	verificarDatosReporte(
		t, reporte1, inicio, fin,
		3, 34.50, 11.50,
		21.00, 9.00, 4.50,
	)

	verificarDatosReporte(
		t, reporte2, inicio, fin,
		0, 0, 0, 0, 0, 0,
	)
}

// TestHTTPReporteRelacionPagos verifica que generar
// un reporte conserve las transacciones originales.
func TestHTTPReporteRelacionPagos(t *testing.T) {
	servidor := NewServidor()

	prepararDatosReportes(t, servidor)

	antes := consultarPagoPrueba(t, servidor, 1)

	inicio, fin := periodoReportePrueba(t, servidor)

	consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	pago1 := consultarPagoPrueba(t, servidor, 1)
	pago2 := consultarPagoPrueba(t, servidor, 2)
	pago3 := consultarPagoPrueba(t, servidor, 3)

	verificarDatosPago(
		t, pago1, 1, 1, 21.00, "Efectivo",
	)

	verificarDatosPago(
		t, pago2, 2, 2, 9.00, "Tarjeta",
	)

	verificarDatosPago(
		t, pago3, 3, 3, 4.50, "Transferencia",
	)

	if !antes.Fecha.Equal(pago1.Fecha) {
		t.Error("La fecha del pago original fue modificada")
	}
}

// TestHTTPReporteInventarioIndependiente verifica
// que generar reportes no modifique las existencias.
func TestHTTPReporteInventarioIndependiente(t *testing.T) {
	servidor := NewServidor()

	prepararDatosReportes(t, servidor)

	esperados := []int{20, 28, 47, 14}

	inicio, fin := periodoReportePrueba(t, servidor)

	consultarReportePrueba(
		t, servidor, inicio, fin,
	)

	for i, cantidad := range esperados {
		stock := consultarStockPrueba(
			t, servidor, i+1,
		)

		verificarDatosInventario(
			t, stock, i+1, cantidad,
		)
	}
}

// TestHTTPReporteModulosIndependientes verifica
// la conservacion de los datos de otros modulos.
func TestHTTPReporteModulosIndependientes(t *testing.T) {
	servidor := NewServidor()

	prepararDatosReportes(t, servidor)

	registrarEmpleadoPrueba(
		t, servidor, "Juan Martinez", "Chef", 850,
	)

	productosAntes := listarProductosPrueba(t, servidor)
	categoriasAntes := listarCategoriasPrueba(t, servidor)

	inicio, fin := periodoReportePrueba(t, servidor)

	consultarReportePrueba(
		t, servidor, inicio, fin,
	)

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

	pedido := consultarPedidoPrueba(t, servidor, 1)

	verificarDatosPedido(
		t, pedido, 1, 1, 2, 2, 10.50, 21.00,
	)
}
