package reportes

import (
	"strings"
	"testing"
	"time"

	"restaugest/categorias"
	"restaugest/clientes"
	"restaugest/inventario"
	"restaugest/pagos"
	"restaugest/pedidos"
	"restaugest/productos"
)

// verificarExito comprueba que una operacion sea exitosa.
func verificarExito(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}
}

// verificarError comprueba que una operacion invalida
// devuelva un error.
func verificarError(t *testing.T, err error) {
	t.Helper()

	if err == nil {
		t.Fatal("Se esperaba un error")
	}
}

// prepararGestor crea las dependencias necesarias
// para realizar pruebas independientes.
func prepararGestor(t *testing.T) *GestorReportes {
	t.Helper()

	gestorClientes := clientes.NewGestorClientes()

	verificarExito(t, gestorClientes.RegistrarCliente(
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	))

	verificarExito(t, gestorClientes.RegistrarCliente(
		"Carlos Lopez",
		"0987654321",
		"carlos@example.com",
	))

	gestorCategorias := categorias.NewGestorCategorias()

	verificarExito(t, gestorCategorias.CrearCategoria(
		"Platos fuertes",
		"Platos principales del restaurante",
	))

	verificarExito(t, gestorCategorias.CrearCategoria(
		"Bebidas",
		"Bebidas del restaurante",
	))

	verificarExito(t, gestorCategorias.CrearCategoria(
		"Postres",
		"Postres del restaurante",
	))

	gestorProductos := productos.NewGestorProductos(
		gestorCategorias,
	)

	verificarExito(t, gestorProductos.AgregarProducto(
		"Pollo a la plancha", 10.50, 1,
	))

	verificarExito(t, gestorProductos.AgregarProducto(
		"Jugo de naranja", 3.00, 2,
	))

	verificarExito(t, gestorProductos.AgregarProducto(
		"Tiramisu", 4.50, 3,
	))

	gestorInventario := inventario.NewGestorInventario(
		gestorProductos,
	)

	verificarExito(t, gestorInventario.RegistrarStock(
		1, 30,
	))

	verificarExito(t, gestorInventario.RegistrarStock(
		2, 50,
	))

	verificarExito(t, gestorInventario.RegistrarStock(
		3, 15,
	))

	gestorPedidos := pedidos.NewGestorPedidos(
		gestorClientes,
		gestorProductos,
		gestorInventario,
	)

	// Pedido 1: $21.00.
	verificarExito(t, gestorPedidos.CrearPedido(
		1, 1, 2,
	))

	// Pedido 2: $9.00.
	verificarExito(t, gestorPedidos.CrearPedido(
		2, 2, 3,
	))

	// Pedido 3: $4.50.
	verificarExito(t, gestorPedidos.CrearPedido(
		1, 3, 1,
	))

	gestorPagos := pagos.NewGestorPagos(
		gestorPedidos,
	)

	return NewGestorReportes(gestorPagos)
}

// registrarPagos registra tres pagos de prueba.
func registrarPagos(
	t *testing.T,
	gestor *GestorReportes,
) {
	t.Helper()

	verificarExito(t, gestor.pagos.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	verificarExito(t, gestor.pagos.RegistrarPago(
		2, 9.00, "Tarjeta",
	))

	verificarExito(t, gestor.pagos.RegistrarPago(
		3, 4.50, "Transferencia",
	))
}

// periodoPagos obtiene las fechas reales de los pagos.
// Evita depender de una fecha fija del calendario.
func periodoPagos(
	t *testing.T,
	gestor *GestorReportes,
) (string, string) {
	t.Helper()

	registros := gestor.pagos.ObtenerPagos()

	if len(registros) == 0 {
		t.Fatal("No existen pagos para determinar el periodo")
	}

	inicio := registros[0].Fecha().In(time.Local)
	fin := inicio

	for _, pago := range registros {
		fecha := pago.Fecha().In(time.Local)

		if fecha.Before(inicio) {
			inicio = fecha
		}

		if fecha.After(fin) {
			fin = fecha
		}
	}

	return inicio.Format("2006-01-02"),
		fin.Format("2006-01-02")
}

// verificarReporte comprueba los principales
// indicadores de un reporte.
func verificarReporte(
	t *testing.T,
	reporte *ReporteVentas,
	cantidad int,
	total float64,
	promedio float64,
) {
	t.Helper()

	if reporte.Cantidad() != cantidad {
		t.Errorf(
			"Cantidad esperada: %d. Obtenida: %d",
			cantidad,
			reporte.Cantidad(),
		)
	}

	if reporte.Total() != total {
		t.Errorf(
			"Total esperado: %.2f. Obtenido: %.2f",
			total,
			reporte.Total(),
		)
	}

	if reporte.Promedio() != promedio {
		t.Errorf(
			"Promedio esperado: %.2f. Obtenido: %.2f",
			promedio,
			reporte.Promedio(),
		)
	}
}

// verificarContenido comprueba que un texto
// contenga la informacion esperada.
func verificarContenido(
	t *testing.T,
	texto string,
	contenido string,
) {
	t.Helper()

	if !strings.Contains(texto, contenido) {
		t.Errorf(
			"No se encontro el contenido esperado: %s",
			contenido,
		)
	}
}

// TestNewReporteVentasValido verifica el constructor
// y los valores iniciales.
func TestNewReporteVentasValido(t *testing.T) {
	reporte, err := NewReporteVentas(
		"2026-12-01",
		"2026-12-31",
	)

	verificarExito(t, err)

	if reporte.FechaInicio() != "2026-12-01" {
		t.Error("Fecha de inicio incorrecta")
	}

	if reporte.FechaFin() != "2026-12-31" {
		t.Error("Fecha de fin incorrecta")
	}

	verificarReporte(t, reporte, 0, 0, 0)

	if reporte.totalMetodo == nil {
		t.Error("El mapa de metodos debe estar inicializado")
	}
}

// TestNewReporteVentasMismoDia verifica que
// pueda consultarse un solo dia.
func TestNewReporteVentasMismoDia(t *testing.T) {
	reporte, err := NewReporteVentas(
		"2026-12-09",
		"2026-12-09",
	)

	verificarExito(t, err)

	if reporte.FechaInicio() != reporte.FechaFin() {
		t.Error("Las fechas deben coincidir")
	}

	verificarReporte(t, reporte, 0, 0, 0)
}

// TestNewReporteVentasFechaInicioInvalida verifica
// el rechazo de fechas iniciales incorrectas.
func TestNewReporteVentasFechaInicioInvalida(t *testing.T) {
	casos := []string{
		"",
		"09-12-2026",
		"2026/12/09",
		"2026-13-01",
		"2026-00-01",
		"2026-02-30",
		"2026-02-29",
		"2026-04-31",
		"fecha-invalida",
	}

	for _, fecha := range casos {
		t.Run(fecha, func(t *testing.T) {
			reporte, err := NewReporteVentas(
				fecha,
				"2026-12-31",
			)

			verificarError(t, err)

			if reporte != nil {
				t.Error("No debe crearse un reporte invalido")
			}

			if err.Error() != "la fecha de inicio no es valida; use AAAA-MM-DD" {
				t.Errorf("Error incorrecto: %v", err)
			}
		})
	}
}

// TestNewReporteVentasFechaFinInvalida verifica
// el rechazo de fechas finales incorrectas.
func TestNewReporteVentasFechaFinInvalida(t *testing.T) {
	casos := []string{
		"",
		"31-12-2026",
		"2026/12/31",
		"2026-13-01",
		"2026-12-32",
		"2026-02-30",
		"2026-02-29",
		"fecha-invalida",
	}

	for _, fecha := range casos {
		t.Run(fecha, func(t *testing.T) {
			reporte, err := NewReporteVentas(
				"2026-01-01",
				fecha,
			)

			verificarError(t, err)

			if reporte != nil {
				t.Error("No debe crearse un reporte invalido")
			}

			if err.Error() != "la fecha de fin no es valida; use AAAA-MM-DD" {
				t.Errorf("Error incorrecto: %v", err)
			}
		})
	}
}

// TestNewReporteVentasRangoInvertido comprueba
// que la fecha inicial no sea posterior a la final.
func TestNewReporteVentasRangoInvertido(t *testing.T) {
	reporte, err := NewReporteVentas(
		"2026-12-31",
		"2026-12-01",
	)

	verificarError(t, err)

	if reporte != nil {
		t.Error("No debe crearse un reporte con rango invertido")
	}

	if err.Error() != "la fecha de inicio no puede ser posterior a la fecha de fin" {
		t.Errorf("Error incorrecto: %v", err)
	}
}

// TestNewReporteVentasAnioBisiesto verifica
// la aceptacion de fechas bisiestas validas.
func TestNewReporteVentasAnioBisiesto(t *testing.T) {
	reporte, err := NewReporteVentas(
		"2024-02-29",
		"2024-02-29",
	)

	verificarExito(t, err)

	if reporte.FechaInicio() != "2024-02-29" {
		t.Error("Fecha bisiesta incorrecta")
	}
}

// TestNewReporteVentasCambioAnio verifica
// periodos que abarcan diferentes anios.
func TestNewReporteVentasCambioAnio(t *testing.T) {
	reporte, err := NewReporteVentas(
		"2026-12-31",
		"2027-01-01",
	)

	verificarExito(t, err)

	if reporte.FechaInicio() != "2026-12-31" ||
		reporte.FechaFin() != "2027-01-01" {

		t.Error("Periodo incorrecto")
	}
}

// TestReporteVentasSinPagos verifica los indicadores
// de un reporte sin transacciones.
func TestReporteVentasSinPagos(t *testing.T) {
	reporte, err := NewReporteVentas(
		"2026-12-01",
		"2026-12-31",
	)

	verificarExito(t, err)

	verificarReporte(t, reporte, 0, 0, 0)

	metodos := []string{
		"Efectivo",
		"Tarjeta",
		"Transferencia",
		"Desconocido",
	}

	for _, metodo := range metodos {
		if reporte.TotalPorMetodo(metodo) != 0 {
			t.Errorf(
				"El metodo %s debe tener total cero",
				metodo,
			)
		}
	}
}

// TestAgregarPago verifica la actualizacion
// de los acumuladores del reporte.
func TestAgregarPago(t *testing.T) {
	reporte, err := NewReporteVentas(
		"2026-12-01",
		"2026-12-31",
	)

	verificarExito(t, err)

	pago, err := pagos.NewPago(
		1, 1, 21.00, "Efectivo",
	)

	verificarExito(t, err)

	reporte.agregarPago(*pago)

	verificarReporte(t, reporte, 1, 21.00, 21.00)

	if reporte.TotalPorMetodo("Efectivo") != 21.00 {
		t.Error("Total en efectivo incorrecto")
	}
}

// TestAgregarMultiplesPagos verifica la acumulacion
// de importes de diferentes metodos.
func TestAgregarMultiplesPagos(t *testing.T) {
	reporte, err := NewReporteVentas(
		"2026-12-01",
		"2026-12-31",
	)

	verificarExito(t, err)

	pago1, err := pagos.NewPago(
		1, 1, 21.00, "Efectivo",
	)

	verificarExito(t, err)

	pago2, err := pagos.NewPago(
		2, 2, 9.00, "Tarjeta",
	)

	verificarExito(t, err)

	pago3, err := pagos.NewPago(
		3, 3, 4.50, "Transferencia",
	)

	verificarExito(t, err)

	reporte.agregarPago(*pago1)
	reporte.agregarPago(*pago2)
	reporte.agregarPago(*pago3)

	verificarReporte(t, reporte, 3, 34.50, 11.50)

	if reporte.TotalPorMetodo("Efectivo") != 21.00 {
		t.Error("Total en efectivo incorrecto")
	}

	if reporte.TotalPorMetodo("Tarjeta") != 9.00 {
		t.Error("Total con tarjeta incorrecto")
	}

	if reporte.TotalPorMetodo("Transferencia") != 4.50 {
		t.Error("Total por transferencia incorrecto")
	}
}

// TestAgregarPagosMismoMetodo verifica que los
// importes del mismo metodo se acumulen.
func TestAgregarPagosMismoMetodo(t *testing.T) {
	reporte, err := NewReporteVentas(
		"2026-12-01",
		"2026-12-31",
	)

	verificarExito(t, err)

	pago1, err := pagos.NewPago(
		1, 1, 21.00, "Efectivo",
	)

	verificarExito(t, err)

	pago2, err := pagos.NewPago(
		2, 2, 9.00, "Efectivo",
	)

	verificarExito(t, err)

	reporte.agregarPago(*pago1)
	reporte.agregarPago(*pago2)

	verificarReporte(t, reporte, 2, 30.00, 15.00)

	if reporte.TotalPorMetodo("Efectivo") != 30.00 {
		t.Error("Los importes no se acumularon correctamente")
	}
}

// TestReporteTotalRedondeo verifica la precision
// decimal del total acumulado.
func TestReporteTotalRedondeo(t *testing.T) {
	reporte, err := NewReporteVentas(
		"2026-12-01",
		"2026-12-31",
	)

	verificarExito(t, err)

	pago1, err := pagos.NewPago(
		1, 1, 0.10, "Efectivo",
	)

	verificarExito(t, err)

	pago2, err := pagos.NewPago(
		2, 2, 0.20, "Efectivo",
	)

	verificarExito(t, err)

	reporte.agregarPago(*pago1)
	reporte.agregarPago(*pago2)

	verificarReporte(t, reporte, 2, 0.30, 0.15)

	if reporte.TotalPorMetodo("Efectivo") != 0.30 {
		t.Error("Redondeo incorrecto por metodo")
	}
}

// TestReportePromedioRedondeo comprueba el
// redondeo del promedio a dos decimales.
func TestReportePromedioRedondeo(t *testing.T) {
	reporte, err := NewReporteVentas(
		"2026-12-01",
		"2026-12-31",
	)

	verificarExito(t, err)

	montos := []float64{
		10.00,
		10.00,
		10.01,
	}

	for i, monto := range montos {
		pago, err := pagos.NewPago(
			i+1,
			i+1,
			monto,
			"Efectivo",
		)

		verificarExito(t, err)

		reporte.agregarPago(*pago)
	}

	verificarReporte(t, reporte, 3, 30.01, 10.00)
}

// TestTotalPorMetodoNormalizado verifica que
// las mayusculas y espacios no afecten la consulta.
func TestTotalPorMetodoNormalizado(t *testing.T) {
	reporte, err := NewReporteVentas(
		"2026-12-01",
		"2026-12-31",
	)

	verificarExito(t, err)

	pago, err := pagos.NewPago(
		1, 1, 21.00, "Efectivo",
	)

	verificarExito(t, err)

	reporte.agregarPago(*pago)

	casos := []string{
		"Efectivo",
		"efectivo",
		"EFECTIVO",
		"  Efectivo  ",
	}

	for _, metodo := range casos {
		t.Run(metodo, func(t *testing.T) {
			if reporte.TotalPorMetodo(metodo) != 21.00 {
				t.Error("Total por metodo incorrecto")
			}
		})
	}
}

// TestTotalPorMetodoInexistente verifica
// el comportamiento ante metodos no registrados.
func TestTotalPorMetodoInexistente(t *testing.T) {
	reporte, err := NewReporteVentas(
		"2026-12-01",
		"2026-12-31",
	)

	verificarExito(t, err)

	pago, err := pagos.NewPago(
		1, 1, 21.00, "Efectivo",
	)

	verificarExito(t, err)

	reporte.agregarPago(*pago)

	casos := []string{
		"",
		"Cheque",
		"Bitcoin",
		"Tarjeta",
		"Transferencia",
	}

	for _, metodo := range casos {
		if reporte.TotalPorMetodo(metodo) != 0 {
			t.Errorf(
				"El metodo %s debe devolver cero",
				metodo,
			)
		}
	}
}

// TestResumenConVentas verifica el contenido
// y los porcentajes del reporte textual.
func TestResumenConVentas(t *testing.T) {
	reporte, err := NewReporteVentas(
		"2026-12-01",
		"2026-12-31",
	)

	verificarExito(t, err)

	pago1, err := pagos.NewPago(
		1, 1, 50.00, "Efectivo",
	)

	verificarExito(t, err)

	pago2, err := pagos.NewPago(
		2, 2, 30.00, "Tarjeta",
	)

	verificarExito(t, err)

	pago3, err := pagos.NewPago(
		3, 3, 20.00, "Transferencia",
	)

	verificarExito(t, err)

	reporte.agregarPago(*pago1)
	reporte.agregarPago(*pago2)
	reporte.agregarPago(*pago3)

	resumen := reporte.Resumen()

	contenidos := []string{
		"========== REPORTE DE VENTAS ==========",
		"Periodo: 2026-12-01 hasta 2026-12-31",
		"Cantidad de pagos: 3",
		"Total de ingresos: $100.00",
		"Promedio por transaccion: $33.33",
		"--- Ingresos por metodo de pago ---",
		"Efectivo: $50.00 (50.00%)",
		"Tarjeta: $30.00 (30.00%)",
		"Transferencia: $20.00 (20.00%)",
	}

	for _, contenido := range contenidos {
		verificarContenido(t, resumen, contenido)
	}

	if strings.Contains(
		resumen,
		"No existen ventas registradas",
	) {
		t.Error("El reporte contiene un mensaje incorrecto")
	}
}

// TestResumenSinVentas verifica el contenido
// cuando no existen transacciones.
func TestResumenSinVentas(t *testing.T) {
	reporte, err := NewReporteVentas(
		"2026-12-01",
		"2026-12-31",
	)

	verificarExito(t, err)

	resumen := reporte.Resumen()

	contenidos := []string{
		"Cantidad de pagos: 0",
		"Total de ingresos: $0.00",
		"Promedio por transaccion: $0.00",
		"Efectivo: $0.00 (0.00%)",
		"Tarjeta: $0.00 (0.00%)",
		"Transferencia: $0.00 (0.00%)",
		"No existen ventas registradas en este periodo.",
	}

	for _, contenido := range contenidos {
		verificarContenido(t, resumen, contenido)
	}

	if strings.Contains(resumen, "NaN") ||
		strings.Contains(resumen, "Inf") {

		t.Error("El resumen contiene valores invalidos")
	}
}

// TestResumenOrdenMetodos verifica que los metodos
// se presenten siempre en el orden establecido.
func TestResumenOrdenMetodos(t *testing.T) {
	reporte, err := NewReporteVentas(
		"2026-12-01",
		"2026-12-31",
	)

	verificarExito(t, err)

	resumen := reporte.Resumen()

	efectivo := strings.Index(
		resumen,
		"Efectivo:",
	)

	tarjeta := strings.Index(
		resumen,
		"Tarjeta:",
	)

	transferencia := strings.Index(
		resumen,
		"Transferencia:",
	)

	if efectivo < 0 ||
		tarjeta < 0 ||
		transferencia < 0 {

		t.Fatal("No se encontraron todos los metodos")
	}

	if !(efectivo < tarjeta &&
		tarjeta < transferencia) {

		t.Error("Orden de metodos incorrecto")
	}
}

// TestNewGestorReportes verifica la inicializacion
// y la asociacion con el gestor de pagos.
func TestNewGestorReportes(t *testing.T) {
	gestorPagos := pagos.NewGestorPagos(nil)

	gestor := NewGestorReportes(
		gestorPagos,
	)

	if gestor == nil {
		t.Fatal("El gestor no debe ser nil")
	}

	if gestor.pagos != gestorPagos {
		t.Error("El gestor de pagos asociado es incorrecto")
	}
}

// TestObtenerReporteSinGestorPagos verifica
// el manejo de dependencias no disponibles.
func TestObtenerReporteSinGestorPagos(t *testing.T) {
	gestor := NewGestorReportes(nil)

	reporte, err := gestor.ObtenerReporteVentas(
		"2026-12-01",
		"2026-12-31",
	)

	verificarError(t, err)

	if reporte != nil {
		t.Error("No debe generarse un reporte sin gestor")
	}

	if err.Error() != "el gestor de pagos no esta disponible" {
		t.Errorf("Error incorrecto: %v", err)
	}
}

// TestObtenerReporteFechasInvalidas comprueba
// la propagacion de errores del constructor.
func TestObtenerReporteFechasInvalidas(t *testing.T) {
	gestor := prepararGestor(t)

	casos := []struct {
		nombre string
		inicio string
		fin    string
	}{
		{
			"Inicio invalido",
			"fecha-invalida",
			"2026-12-31",
		},
		{
			"Fin invalido",
			"2026-12-01",
			"2026-02-30",
		},
		{
			"Rango invertido",
			"2026-12-31",
			"2026-12-01",
		},
		{
			"Fechas vacias",
			"",
			"",
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			reporte, err := gestor.ObtenerReporteVentas(
				caso.inicio,
				caso.fin,
			)

			verificarError(t, err)

			if reporte != nil {
				t.Error("No debe generarse un reporte invalido")
			}
		})
	}
}

// TestObtenerReporteSinPagos verifica un periodo
// valido cuando no existen pagos registrados.
func TestObtenerReporteSinPagos(t *testing.T) {
	gestor := prepararGestor(t)

	reporte, err := gestor.ObtenerReporteVentas(
		"2026-01-01",
		"2026-12-31",
	)

	verificarExito(t, err)

	verificarReporte(t, reporte, 0, 0, 0)
}

// TestObtenerReporteConPagos verifica la integracion
// con los pagos registrados en el sistema.
func TestObtenerReporteConPagos(t *testing.T) {
	gestor := prepararGestor(t)

	registrarPagos(t, gestor)

	inicio, fin := periodoPagos(t, gestor)

	reporte, err := gestor.ObtenerReporteVentas(
		inicio,
		fin,
	)

	verificarExito(t, err)

	verificarReporte(t, reporte, 3, 34.50, 11.50)

	if reporte.TotalPorMetodo("Efectivo") != 21.00 {
		t.Error("Total en efectivo incorrecto")
	}

	if reporte.TotalPorMetodo("Tarjeta") != 9.00 {
		t.Error("Total con tarjeta incorrecto")
	}

	if reporte.TotalPorMetodo("Transferencia") != 4.50 {
		t.Error("Total por transferencia incorrecto")
	}
}

// TestObtenerReportePeriodoAmplio verifica que
// un rango amplio incluya todos los pagos.
func TestObtenerReportePeriodoAmplio(t *testing.T) {
	gestor := prepararGestor(t)

	registrarPagos(t, gestor)

	inicioTexto, finTexto := periodoPagos(t, gestor)

	inicio, err := time.ParseInLocation(
		"2006-01-02",
		inicioTexto,
		time.Local,
	)

	verificarExito(t, err)

	fin, err := time.ParseInLocation(
		"2006-01-02",
		finTexto,
		time.Local,
	)

	verificarExito(t, err)

	reporte, err := gestor.ObtenerReporteVentas(
		inicio.AddDate(0, -1, 0).Format("2006-01-02"),
		fin.AddDate(0, 1, 0).Format("2006-01-02"),
	)

	verificarExito(t, err)

	verificarReporte(t, reporte, 3, 34.50, 11.50)
}

// TestObtenerReportePeriodoAnterior verifica
// la exclusion de pagos posteriores al rango.
func TestObtenerReportePeriodoAnterior(t *testing.T) {
	gestor := prepararGestor(t)

	registrarPagos(t, gestor)

	inicioTexto, _ := periodoPagos(t, gestor)

	inicio, err := time.ParseInLocation(
		"2006-01-02",
		inicioTexto,
		time.Local,
	)

	verificarExito(t, err)

	fechaInicio := inicio.AddDate(
		0, 0, -30,
	).Format("2006-01-02")

	fechaFin := inicio.AddDate(
		0, 0, -1,
	).Format("2006-01-02")

	reporte, err := gestor.ObtenerReporteVentas(
		fechaInicio,
		fechaFin,
	)

	verificarExito(t, err)

	verificarReporte(t, reporte, 0, 0, 0)
}

// TestObtenerReportePeriodoPosterior verifica
// la exclusion de pagos anteriores al rango.
func TestObtenerReportePeriodoPosterior(t *testing.T) {
	gestor := prepararGestor(t)

	registrarPagos(t, gestor)

	_, finTexto := periodoPagos(t, gestor)

	fin, err := time.ParseInLocation(
		"2006-01-02",
		finTexto,
		time.Local,
	)

	verificarExito(t, err)

	fechaInicio := fin.AddDate(
		0, 0, 1,
	).Format("2006-01-02")

	fechaFin := fin.AddDate(
		0, 0, 30,
	).Format("2006-01-02")

	reporte, err := gestor.ObtenerReporteVentas(
		fechaInicio,
		fechaFin,
	)

	verificarExito(t, err)

	verificarReporte(t, reporte, 0, 0, 0)
}

// TestObtenerReporteUnSoloDia verifica que
// se incluyan los pagos del dia consultado.
func TestObtenerReporteUnSoloDia(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.pagos.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	pago, err := gestor.pagos.ObtenerPago(1)

	verificarExito(t, err)

	fecha := pago.Fecha().In(
		time.Local,
	).Format("2006-01-02")

	reporte, err := gestor.ObtenerReporteVentas(
		fecha,
		fecha,
	)

	verificarExito(t, err)

	verificarReporte(t, reporte, 1, 21.00, 21.00)
}

// TestObtenerReporteLimiteInicial verifica
// la inclusion de pagos del primer dia.
func TestObtenerReporteLimiteInicial(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.pagos.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	pago, err := gestor.pagos.ObtenerPago(1)

	verificarExito(t, err)

	fecha := pago.Fecha().In(time.Local)

	reporte, err := gestor.ObtenerReporteVentas(
		fecha.Format("2006-01-02"),
		fecha.AddDate(0, 0, 7).Format("2006-01-02"),
	)

	verificarExito(t, err)

	verificarReporte(t, reporte, 1, 21.00, 21.00)
}

// TestObtenerReporteLimiteFinal verifica
// la inclusion de pagos del ultimo dia.
func TestObtenerReporteLimiteFinal(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.pagos.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	pago, err := gestor.pagos.ObtenerPago(1)

	verificarExito(t, err)

	fecha := pago.Fecha().In(time.Local)

	reporte, err := gestor.ObtenerReporteVentas(
		fecha.AddDate(0, 0, -7).Format("2006-01-02"),
		fecha.Format("2006-01-02"),
	)

	verificarExito(t, err)

	verificarReporte(t, reporte, 1, 21.00, 21.00)
}

// TestGenerarReporteVentas verifica la generacion
// del reporte en formato de texto.
func TestGenerarReporteVentas(t *testing.T) {
	gestor := prepararGestor(t)

	registrarPagos(t, gestor)

	inicio, fin := periodoPagos(t, gestor)

	resumen, err := gestor.GenerarReporteVentas(
		inicio,
		fin,
	)

	verificarExito(t, err)

	contenidos := []string{
		"REPORTE DE VENTAS",
		"Cantidad de pagos: 3",
		"Total de ingresos: $34.50",
		"Promedio por transaccion: $11.50",
		"Efectivo: $21.00 (60.87%)",
		"Tarjeta: $9.00 (26.09%)",
		"Transferencia: $4.50 (13.04%)",
	}

	for _, contenido := range contenidos {
		verificarContenido(t, resumen, contenido)
	}
}

// TestGenerarReporteVentasSinPagos verifica
// la generacion de reportes vacios.
func TestGenerarReporteVentasSinPagos(t *testing.T) {
	gestor := prepararGestor(t)

	resumen, err := gestor.GenerarReporteVentas(
		"2026-01-01",
		"2026-12-31",
	)

	verificarExito(t, err)

	verificarContenido(
		t,
		resumen,
		"Cantidad de pagos: 0",
	)

	verificarContenido(
		t,
		resumen,
		"No existen ventas registradas en este periodo.",
	)
}

// TestGenerarReporteVentasInvalido verifica
// el manejo de errores al generar reportes.
func TestGenerarReporteVentasInvalido(t *testing.T) {
	gestor := prepararGestor(t)

	resumen, err := gestor.GenerarReporteVentas(
		"2026-12-31",
		"2026-12-01",
	)

	verificarError(t, err)

	if resumen != "" {
		t.Error("No debe generarse un resumen invalido")
	}
}

// TestGenerarReporteSinGestorPagos verifica
// la propagacion de errores de dependencias.
func TestGenerarReporteSinGestorPagos(t *testing.T) {
	gestor := NewGestorReportes(nil)

	resumen, err := gestor.GenerarReporteVentas(
		"2026-12-01",
		"2026-12-31",
	)

	verificarError(t, err)

	if resumen != "" {
		t.Error("No debe generarse un resumen sin gestor")
	}
}

// TestReporteIndependiente verifica que modificar
// un reporte no altere los pagos originales.
func TestReporteIndependiente(t *testing.T) {
	gestor := prepararGestor(t)

	registrarPagos(t, gestor)

	inicio, fin := periodoPagos(t, gestor)

	reporte, err := gestor.ObtenerReporteVentas(
		inicio,
		fin,
	)

	verificarExito(t, err)

	// Se modifica el reporte local para comprobar
	// que los pagos originales permanezcan intactos.
	reporte.cantidad = 99
	reporte.total = 1000
	reporte.totalMetodo["Efectivo"] = 500

	nuevoReporte, err := gestor.ObtenerReporteVentas(
		inicio,
		fin,
	)

	verificarExito(t, err)

	verificarReporte(
		t,
		nuevoReporte,
		3,
		34.50,
		11.50,
	)

	if nuevoReporte.TotalPorMetodo("Efectivo") != 21.00 {
		t.Error("El reporte original altero los pagos")
	}

	if gestor.pagos.TotalRecaudado() != 34.50 {
		t.Error("La recaudacion original fue modificada")
	}
}

// TestReporteActualizacionPagos verifica que
// los nuevos pagos aparezcan en nuevos reportes.
func TestReporteActualizacionPagos(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.pagos.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	inicio, fin := periodoPagos(t, gestor)

	primerReporte, err := gestor.ObtenerReporteVentas(
		inicio,
		fin,
	)

	verificarExito(t, err)

	verificarReporte(
		t,
		primerReporte,
		1,
		21.00,
		21.00,
	)

	verificarExito(t, gestor.pagos.RegistrarPago(
		2, 9.00, "Tarjeta",
	))

	verificarExito(t, gestor.pagos.RegistrarPago(
		3, 4.50, "Transferencia",
	))

	inicio, fin = periodoPagos(t, gestor)

	segundoReporte, err := gestor.ObtenerReporteVentas(
		inicio,
		fin,
	)

	verificarExito(t, err)

	verificarReporte(
		t,
		segundoReporte,
		3,
		34.50,
		11.50,
	)

	// El primer reporte conserva sus datos originales.
	verificarReporte(
		t,
		primerReporte,
		1,
		21.00,
		21.00,
	)
}

// TestIntegridadReportes verifica que las consultas
// validas e invalidas no modifiquen los pagos.
func TestIntegridadReportes(t *testing.T) {
	gestor := prepararGestor(t)

	registrarPagos(t, gestor)

	inicio, fin := periodoPagos(t, gestor)

	pagosAntes := gestor.pagos.ObtenerPagos()

	totalAntes := gestor.pagos.TotalRecaudado()

	// Consultas validas repetidas.
	for i := 0; i < 5; i++ {
		reporte, err := gestor.ObtenerReporteVentas(
			inicio,
			fin,
		)

		verificarExito(t, err)

		verificarReporte(
			t,
			reporte,
			3,
			34.50,
			11.50,
		)
	}

	// Consulta con fechas invalidas.
	_, err := gestor.ObtenerReporteVentas(
		"fecha-invalida",
		fin,
	)

	verificarError(t, err)

	// Consulta con rango invertido.
	_, err = gestor.GenerarReporteVentas(
		"2026-12-31",
		"2026-12-01",
	)

	verificarError(t, err)

	pagosDespues := gestor.pagos.ObtenerPagos()

	if len(pagosAntes) != len(pagosDespues) {
		t.Fatal("La cantidad de pagos fue modificada")
	}

	for i := range pagosAntes {
		antes := pagosAntes[i]
		despues := pagosDespues[i]

		if antes.ID() != despues.ID() ||
			antes.PedidoID() != despues.PedidoID() ||
			antes.Monto() != despues.Monto() ||
			antes.Metodo() != despues.Metodo() ||
			!antes.Fecha().Equal(despues.Fecha()) {

			t.Error("Los datos originales fueron modificados")
		}
	}

	if gestor.pagos.TotalRecaudado() != totalAntes {
		t.Error("El total recaudado fue modificado")
	}
}
