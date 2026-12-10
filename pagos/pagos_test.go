package pagos

import (
	"math"
	"testing"
	"time"

	"restaugest/categorias"
	"restaugest/clientes"
	"restaugest/inventario"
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
func prepararGestor(t *testing.T) *GestorPagos {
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

	return NewGestorPagos(gestorPedidos)
}

// verificarTotal comprueba el importe recaudado.
func verificarTotal(
	t *testing.T,
	gestor *GestorPagos,
	esperado float64,
) {
	t.Helper()

	obtenido := gestor.TotalRecaudado()

	if obtenido != esperado {
		t.Errorf(
			"Total esperado: %.2f. Total obtenido: %.2f",
			esperado,
			obtenido,
		)
	}
}

// TestValidarMontoValido verifica montos positivos y finitos.
func TestValidarMontoValido(t *testing.T) {
	montos := []float64{
		0.01,
		1.00,
		4.50,
		21.00,
		1000.00,
		math.MaxFloat64,
	}

	for _, monto := range montos {
		verificarExito(t, validarMonto(monto))
	}
}

// TestValidarMontoInvalido comprueba el rechazo
// de montos negativos, cero y valores no finitos.
func TestValidarMontoInvalido(t *testing.T) {
	casos := []struct {
		nombre string
		monto  float64
	}{
		{"Monto cero", 0},
		{"Monto negativo", -10},
		{"Monto NaN", math.NaN()},
		{"Infinito positivo", math.Inf(1)},
		{"Infinito negativo", math.Inf(-1)},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			verificarError(t, validarMonto(caso.monto))
		})
	}
}

// TestPagoEfectivo verifica la implementacion
// del metodo de pago en efectivo.
func TestPagoEfectivo(t *testing.T) {
	metodo := PagoEfectivo{}

	if metodo.Nombre() != "Efectivo" {
		t.Error("Nombre del metodo incorrecto")
	}

	verificarExito(t, metodo.Procesar(21.00))
	verificarError(t, metodo.Procesar(0))
	verificarError(t, metodo.Procesar(-10))
	verificarError(t, metodo.Procesar(math.NaN()))
	verificarError(t, metodo.Procesar(math.Inf(1)))
}

// TestPagoTarjeta verifica la implementacion
// del metodo de pago con tarjeta.
func TestPagoTarjeta(t *testing.T) {
	metodo := PagoTarjeta{}

	if metodo.Nombre() != "Tarjeta" {
		t.Error("Nombre del metodo incorrecto")
	}

	verificarExito(t, metodo.Procesar(9.00))
	verificarError(t, metodo.Procesar(0))
	verificarError(t, metodo.Procesar(-10))
	verificarError(t, metodo.Procesar(math.NaN()))
	verificarError(t, metodo.Procesar(math.Inf(1)))
}

// TestPagoTransferencia verifica la implementacion
// del metodo de pago mediante transferencia.
func TestPagoTransferencia(t *testing.T) {
	metodo := PagoTransferencia{}

	if metodo.Nombre() != "Transferencia" {
		t.Error("Nombre del metodo incorrecto")
	}

	verificarExito(t, metodo.Procesar(4.50))
	verificarError(t, metodo.Procesar(0))
	verificarError(t, metodo.Procesar(-10))
	verificarError(t, metodo.Procesar(math.NaN()))
	verificarError(t, metodo.Procesar(math.Inf(1)))
}

// TestPolimorfismoMetodoPago comprueba que los tres
// tipos puedan utilizarse mediante la misma interfaz.
func TestPolimorfismoMetodoPago(t *testing.T) {
	metodos := []MetodoPago{
		PagoEfectivo{},
		PagoTarjeta{},
		PagoTransferencia{},
	}

	nombres := []string{
		"Efectivo",
		"Tarjeta",
		"Transferencia",
	}

	for i, metodo := range metodos {
		t.Run(nombres[i], func(t *testing.T) {
			if metodo.Nombre() != nombres[i] {
				t.Error("Nombre del metodo incorrecto")
			}

			verificarExito(t, metodo.Procesar(25.00))
			verificarError(t, metodo.Procesar(-25.00))
		})
	}
}

// TestSeleccionarMetodoValido comprueba la seleccion
// y normalizacion de los metodos de pago.
func TestSeleccionarMetodoValido(t *testing.T) {
	casos := []struct {
		entrada  string
		esperado string
	}{
		{"efectivo", "Efectivo"},
		{"EFECTIVO", "Efectivo"},
		{"  Efectivo  ", "Efectivo"},
		{"tarjeta", "Tarjeta"},
		{"TARJETA", "Tarjeta"},
		{"  Tarjeta  ", "Tarjeta"},
		{"transferencia", "Transferencia"},
		{"TRANSFERENCIA", "Transferencia"},
		{"  Transferencia  ", "Transferencia"},
	}

	for _, caso := range casos {
		t.Run(caso.entrada, func(t *testing.T) {
			metodo, err := seleccionarMetodo(
				caso.entrada,
			)

			verificarExito(t, err)

			if metodo.Nombre() != caso.esperado {
				t.Error("Metodo seleccionado incorrecto")
			}
		})
	}
}

// TestSeleccionarMetodoInvalido verifica el rechazo
// de metodos de pago no admitidos.
func TestSeleccionarMetodoInvalido(t *testing.T) {
	casos := []string{
		"",
		"   ",
		"Cheque",
		"Bitcoin",
		"12345",
	}

	for _, caso := range casos {
		t.Run(caso, func(t *testing.T) {
			metodo, err := seleccionarMetodo(caso)

			verificarError(t, err)

			if metodo != nil {
				t.Error("No debe devolverse un metodo invalido")
			}
		})
	}
}

// TestNewPagoValido verifica el constructor
// y todos los getters.
func TestNewPagoValido(t *testing.T) {
	antes := time.Now()

	pago, err := NewPago(
		1, 2, 9.00, "tarjeta",
	)

	despues := time.Now()

	verificarExito(t, err)

	if pago.ID() != 1 {
		t.Error("ID del pago incorrecto")
	}

	if pago.PedidoID() != 2 {
		t.Error("ID del pedido incorrecto")
	}

	if pago.Monto() != 9.00 {
		t.Error("Monto incorrecto")
	}

	if pago.Metodo() != "Tarjeta" {
		t.Error("Metodo incorrecto")
	}

	if pago.Fecha().IsZero() {
		t.Error("La fecha no debe estar vacia")
	}

	if pago.Fecha().Before(antes) ||
		pago.Fecha().After(despues) {

		t.Error("Fecha de registro incorrecta")
	}
}

// TestNewPagoInvalido comprueba las validaciones
// del constructor.
func TestNewPagoInvalido(t *testing.T) {
	casos := []struct {
		nombre   string
		id       int
		pedidoID int
		monto    float64
		metodo   string
	}{
		{"ID cero", 0, 1, 21, "Efectivo"},
		{"ID negativo", -1, 1, 21, "Efectivo"},
		{"Pedido cero", 1, 0, 21, "Efectivo"},
		{"Pedido negativo", 1, -1, 21, "Efectivo"},
		{"Monto cero", 1, 1, 0, "Efectivo"},
		{"Monto negativo", 1, 1, -21, "Efectivo"},
		{"Monto NaN", 1, 1, math.NaN(), "Efectivo"},
		{"Infinito positivo", 1, 1, math.Inf(1), "Efectivo"},
		{"Infinito negativo", 1, 1, math.Inf(-1), "Efectivo"},
		{"Metodo vacio", 1, 1, 21, ""},
		{"Metodo invalido", 1, 1, 21, "Cheque"},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			pago, err := NewPago(
				caso.id,
				caso.pedidoID,
				caso.monto,
				caso.metodo,
			)

			verificarError(t, err)

			if pago != nil {
				t.Error("No debe crearse un pago invalido")
			}
		})
	}
}

// TestNewPagoNormalizarMetodo verifica que se almacene
// el nombre normalizado del metodo de pago.
func TestNewPagoNormalizarMetodo(t *testing.T) {
	pago, err := NewPago(
		1, 1, 21.00, "  EFECTIVO  ",
	)

	verificarExito(t, err)

	if pago.Metodo() != "Efectivo" {
		t.Error("El metodo no fue normalizado")
	}
}

// TestRegistrarPagoEfectivo verifica el registro
// de un pago en efectivo.
func TestRegistrarPagoEfectivo(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	pago, err := gestor.ObtenerPago(1)

	verificarExito(t, err)

	if pago.ID() != 1 ||
		pago.PedidoID() != 1 ||
		pago.Monto() != 21.00 ||
		pago.Metodo() != "Efectivo" {

		t.Error("Datos del pago incorrectos")
	}

	if !gestor.PedidoPagado(1) {
		t.Error("El pedido debe constar como pagado")
	}

	verificarTotal(t, gestor, 21.00)
}

// TestRegistrarPagoTarjeta verifica el registro
// de un pago con tarjeta.
func TestRegistrarPagoTarjeta(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarPago(
		2, 9.00, "Tarjeta",
	))

	pago, err := gestor.ObtenerPago(1)

	verificarExito(t, err)

	if pago.PedidoID() != 2 ||
		pago.Monto() != 9.00 ||
		pago.Metodo() != "Tarjeta" {

		t.Error("Datos del pago incorrectos")
	}

	if !gestor.PedidoPagado(2) {
		t.Error("El pedido debe constar como pagado")
	}

	verificarTotal(t, gestor, 9.00)
}

// TestRegistrarPagoTransferencia verifica el registro
// de un pago mediante transferencia.
func TestRegistrarPagoTransferencia(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarPago(
		3, 4.50, "Transferencia",
	))

	pago, err := gestor.ObtenerPago(1)

	verificarExito(t, err)

	if pago.PedidoID() != 3 ||
		pago.Monto() != 4.50 ||
		pago.Metodo() != "Transferencia" {

		t.Error("Datos del pago incorrectos")
	}

	if !gestor.PedidoPagado(3) {
		t.Error("El pedido debe constar como pagado")
	}

	verificarTotal(t, gestor, 4.50)
}

// TestRegistrarPagosConsecutivos verifica la asignacion
// consecutiva de identificadores.
func TestRegistrarPagosConsecutivos(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	verificarExito(t, gestor.RegistrarPago(
		2, 9.00, "Tarjeta",
	))

	verificarExito(t, gestor.RegistrarPago(
		3, 4.50, "Transferencia",
	))

	for id := 1; id <= 3; id++ {
		pago, err := gestor.ObtenerPago(id)

		verificarExito(t, err)

		if pago.ID() != id {
			t.Error("Identificador incorrecto")
		}

		if !gestor.PedidoPagado(id) {
			t.Error("El pedido debe constar como pagado")
		}
	}

	verificarTotal(t, gestor, 34.50)
}

// TestRegistrarPagoSinGestorPedidos verifica
// el manejo de dependencias no disponibles.
func TestRegistrarPagoSinGestorPedidos(t *testing.T) {
	gestor := NewGestorPagos(nil)

	verificarError(t, gestor.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	verificarTotal(t, gestor, 0)
}

// TestRegistrarPagoMontoInvalido comprueba que
// los montos invalidos no generen registros.
func TestRegistrarPagoMontoInvalido(t *testing.T) {
	gestor := prepararGestor(t)

	casos := []struct {
		nombre string
		monto  float64
	}{
		{"Monto cero", 0},
		{"Monto negativo", -21},
		{"Monto NaN", math.NaN()},
		{"Infinito positivo", math.Inf(1)},
		{"Infinito negativo", math.Inf(-1)},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			verificarError(t, gestor.RegistrarPago(
				1, caso.monto, "Efectivo",
			))

			if gestor.PedidoPagado(1) {
				t.Error("El pedido no debe constar como pagado")
			}

			verificarTotal(t, gestor, 0)
		})
	}

	_, err := gestor.ObtenerPago(1)

	verificarError(t, err)
}

// TestRegistrarPagoPedidoInexistente verifica
// la integridad entre pagos y pedidos.
func TestRegistrarPagoPedidoInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	verificarError(t, gestor.RegistrarPago(
		99, 21.00, "Efectivo",
	))

	if gestor.PedidoPagado(99) {
		t.Error("Un pedido inexistente no debe estar pagado")
	}

	verificarTotal(t, gestor, 0)
}

// TestRegistrarPagoDuplicado verifica que un pedido
// no pueda cobrarse dos veces.
func TestRegistrarPagoDuplicado(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	verificarError(t, gestor.RegistrarPago(
		1, 21.00, "Tarjeta",
	))

	verificarError(t, gestor.RegistrarPago(
		1, 21.00, "Transferencia",
	))

	verificarTotal(t, gestor, 21.00)

	pagos := gestor.ObtenerPagos()

	if len(pagos) != 1 {
		t.Error("Solo debe existir un pago registrado")
	}

	if pagos[0].Metodo() != "Efectivo" {
		t.Error("El metodo original fue modificado")
	}
}

// TestRegistrarPagoDecimalesInvalidos comprueba
// el rechazo de importes con mas de dos decimales.
func TestRegistrarPagoDecimalesInvalidos(t *testing.T) {
	gestor := prepararGestor(t)

	montos := []float64{
		21.001,
		21.005,
		21.009,
		20.999,
	}

	for _, monto := range montos {
		err := gestor.RegistrarPago(
			1, monto, "Efectivo",
		)

		verificarError(t, err)

		if err.Error() != "el monto debe tener como maximo dos decimales" {
			t.Errorf("Error incorrecto: %v", err)
		}

		if gestor.PedidoPagado(1) {
			t.Error("No debe registrarse un monto invalido")
		}

		verificarTotal(t, gestor, 0)
	}
}

// TestRegistrarPagoMontoDiferente verifica que
// el importe coincida con el total del pedido.
func TestRegistrarPagoMontoDiferente(t *testing.T) {
	gestor := prepararGestor(t)

	montos := []float64{
		20.00,
		20.99,
		21.01,
		25.00,
	}

	for _, monto := range montos {
		err := gestor.RegistrarPago(
			1, monto, "Efectivo",
		)

		verificarError(t, err)

		if err.Error() != "el monto debe coincidir con el total del pedido" {
			t.Errorf("Error incorrecto: %v", err)
		}

		verificarTotal(t, gestor, 0)
	}

	if gestor.PedidoPagado(1) {
		t.Error("El pedido no debe constar como pagado")
	}
}

// TestRegistrarPagoPrecisionDecimal verifica
// la tolerancia frente a errores de precision float64.
func TestRegistrarPagoPrecisionDecimal(t *testing.T) {
	gestor := prepararGestor(t)

	monto := 21.00000001

	verificarExito(t, gestor.RegistrarPago(
		1, monto, "Efectivo",
	))

	pago, err := gestor.ObtenerPago(1)

	verificarExito(t, err)

	if pago.Monto() != 21.00 {
		t.Error("El monto no fue redondeado correctamente")
	}

	verificarTotal(t, gestor, 21.00)
}

// TestRegistrarPagoMetodoInvalido verifica el rechazo
// de formas de pago no admitidas.
func TestRegistrarPagoMetodoInvalido(t *testing.T) {
	gestor := prepararGestor(t)

	metodos := []string{
		"",
		"   ",
		"Cheque",
		"Bitcoin",
	}

	for _, metodo := range metodos {
		verificarError(t, gestor.RegistrarPago(
			1, 21.00, metodo,
		))
	}

	if gestor.PedidoPagado(1) {
		t.Error("El pedido no debe constar como pagado")
	}

	verificarTotal(t, gestor, 0)
}

// TestRegistrarPagoIDInvalido simula un estado
// interno incorrecto del contador.
func TestRegistrarPagoIDInvalido(t *testing.T) {
	gestor := prepararGestor(t)

	gestor.siguiente = 0

	verificarError(t, gestor.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	if gestor.PedidoPagado(1) {
		t.Error("No debe registrarse un pago invalido")
	}

	if len(gestor.pagos) != 0 {
		t.Error("No deben almacenarse pagos invalidos")
	}

	verificarTotal(t, gestor, 0)
}

// TestObtenerPagoInexistente verifica la busqueda
// de identificadores no registrados.
func TestObtenerPagoInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	pago, err := gestor.ObtenerPago(99)

	verificarError(t, err)

	if pago != nil {
		t.Error("No debe devolverse un pago inexistente")
	}
}

// TestObtenerPagoCopia comprueba la encapsulacion
// y la proteccion del registro original.
func TestObtenerPagoCopia(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	copia, err := gestor.ObtenerPago(1)

	verificarExito(t, err)

	copia.id = 99
	copia.pedidoID = 99
	copia.monto = 500
	copia.metodo = "Tarjeta"
	copia.fecha = time.Time{}

	original, err := gestor.ObtenerPago(1)

	verificarExito(t, err)

	if original.ID() != 1 ||
		original.PedidoID() != 1 ||
		original.Monto() != 21.00 ||
		original.Metodo() != "Efectivo" ||
		original.Fecha().IsZero() {

		t.Error("La copia modifico el pago original")
	}

	verificarTotal(t, gestor, 21.00)
}

// TestConsultarPago verifica la informacion
// presentada al consultar un pago.
func TestConsultarPago(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	datos, err := gestor.ConsultarPago(1)

	verificarExito(t, err)

	esperado := "ID: 1 | Pedido: 1 | Monto: $21.00 | Metodo: Efectivo"

	if datos != esperado {
		t.Errorf(
			"Esperado: %s. Obtenido: %s",
			esperado,
			datos,
		)
	}
}

// TestConsultarPagoInexistente verifica la consulta
// de pagos no registrados.
func TestConsultarPagoInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	datos, err := gestor.ConsultarPago(99)

	verificarError(t, err)

	if datos != "" {
		t.Error("No debe devolverse informacion")
	}
}

// TestPedidoPagado comprueba el estado de pago
// antes y despues del registro.
func TestPedidoPagado(t *testing.T) {
	gestor := prepararGestor(t)

	if gestor.PedidoPagado(1) {
		t.Error("El pedido aun no debe estar pagado")
	}

	verificarExito(t, gestor.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	if !gestor.PedidoPagado(1) {
		t.Error("El pedido debe estar pagado")
	}

	if gestor.PedidoPagado(2) {
		t.Error("El segundo pedido no debe estar pagado")
	}

	if gestor.PedidoPagado(99) {
		t.Error("Un pedido inexistente no debe estar pagado")
	}
}

// TestListarPagos verifica el contenido
// y el orden de registro.
func TestListarPagos(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarPago(
		2, 9.00, "Tarjeta",
	))

	verificarExito(t, gestor.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	verificarExito(t, gestor.RegistrarPago(
		3, 4.50, "Transferencia",
	))

	listado, err := gestor.ListarPagos()

	verificarExito(t, err)

	esperado := []string{
		"ID: 1 | Pedido: 2 | Monto: $9.00 | Metodo: Tarjeta",
		"ID: 2 | Pedido: 1 | Monto: $21.00 | Metodo: Efectivo",
		"ID: 3 | Pedido: 3 | Monto: $4.50 | Metodo: Transferencia",
	}

	if len(listado) != len(esperado) {
		t.Fatalf(
			"Cantidad incorrecta de pagos: %d",
			len(listado),
		)
	}

	for i := range esperado {
		if listado[i] != esperado[i] {
			t.Errorf(
				"Esperado: %s. Obtenido: %s",
				esperado[i],
				listado[i],
			)
		}
	}
}

// TestListarPagosVacio verifica el comportamiento
// cuando no existen pagos registrados.
func TestListarPagosVacio(t *testing.T) {
	gestor := prepararGestor(t)

	listado, err := gestor.ListarPagos()

	verificarError(t, err)

	if listado != nil {
		t.Error("El listado debe ser nil")
	}
}

// TestListarPagosInconsistentes simula un estado
// interno incorrecto para verificar el manejo de errores.
func TestListarPagosInconsistentes(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	// Se simula un identificador inexistente.
	gestor.orden = append(gestor.orden, 99)

	listado, err := gestor.ListarPagos()

	verificarError(t, err)

	if listado != nil {
		t.Error("No debe devolverse un listado inconsistente")
	}
}

// TestObtenerPagos verifica la recuperacion
// de todos los pagos registrados.
func TestObtenerPagos(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	verificarExito(t, gestor.RegistrarPago(
		2, 9.00, "Tarjeta",
	))

	verificarExito(t, gestor.RegistrarPago(
		3, 4.50, "Transferencia",
	))

	pagos := gestor.ObtenerPagos()

	if len(pagos) != 3 {
		t.Fatalf(
			"Cantidad incorrecta de pagos: %d",
			len(pagos),
		)
	}

	montos := []float64{
		21.00,
		9.00,
		4.50,
	}

	for i, pago := range pagos {
		if pago.ID() != i+1 {
			t.Error("Orden de registro incorrecto")
		}

		if pago.Monto() != montos[i] {
			t.Error("Monto incorrecto")
		}
	}
}

// TestObtenerPagosVacio verifica la recuperacion
// de pagos cuando no existen registros.
func TestObtenerPagosVacio(t *testing.T) {
	gestor := prepararGestor(t)

	pagos := gestor.ObtenerPagos()

	if len(pagos) != 0 {
		t.Error("No deben existir pagos registrados")
	}
}

// TestObtenerPagosCopia verifica que reportes pueda
// consultar los pagos sin modificar los originales.
func TestObtenerPagosCopia(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	verificarExito(t, gestor.RegistrarPago(
		2, 9.00, "Tarjeta",
	))

	copia := gestor.ObtenerPagos()

	copia[0].monto = 500
	copia[0].metodo = "Transferencia"
	copia[0].pedidoID = 99

	copia[1].monto = 1000

	originales := gestor.ObtenerPagos()

	if originales[0].Monto() != 21.00 ||
		originales[0].Metodo() != "Efectivo" ||
		originales[0].PedidoID() != 1 {

		t.Error("El primer pago original fue modificado")
	}

	if originales[1].Monto() != 9.00 {
		t.Error("El segundo pago original fue modificado")
	}

	verificarTotal(t, gestor, 30.00)
}

// TestTotalRecaudado verifica el calculo
// de los importes acumulados.
func TestTotalRecaudado(t *testing.T) {
	gestor := prepararGestor(t)

	verificarTotal(t, gestor, 0)

	verificarExito(t, gestor.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	verificarTotal(t, gestor, 21.00)

	verificarExito(t, gestor.RegistrarPago(
		2, 9.00, "Tarjeta",
	))

	verificarTotal(t, gestor, 30.00)

	verificarExito(t, gestor.RegistrarPago(
		3, 4.50, "Transferencia",
	))

	verificarTotal(t, gestor, 34.50)
}

// TestTotalRecaudadoRedondeo verifica el redondeo
// de la suma de importes decimales.
func TestTotalRecaudadoRedondeo(t *testing.T) {
	gestor := NewGestorPagos(nil)

	pago1, err := NewPago(
		1, 1, 0.10, "Efectivo",
	)

	verificarExito(t, err)

	pago2, err := NewPago(
		2, 2, 0.20, "Tarjeta",
	)

	verificarExito(t, err)

	// Se preparan registros internos para aislar
	// la prueba del calculo de recaudacion.
	gestor.pagos[1] = pago1
	gestor.pagos[2] = pago2
	gestor.pagosPorPedido[1] = 1
	gestor.pagosPorPedido[2] = 2
	gestor.orden = []int{1, 2}
	gestor.siguiente = 3

	verificarTotal(t, gestor, 0.30)
}

// TestIntegridadPagos comprueba que las operaciones
// fallidas no alteren los registros ni los identificadores.
func TestIntegridadPagos(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarPago(
		1, 21.00, "Efectivo",
	))

	verificarError(t, gestor.RegistrarPago(
		1, 21.00, "Tarjeta",
	))

	verificarError(t, gestor.RegistrarPago(
		99, 21.00, "Efectivo",
	))

	verificarError(t, gestor.RegistrarPago(
		2, -9.00, "Tarjeta",
	))

	verificarError(t, gestor.RegistrarPago(
		2, 5.00, "Tarjeta",
	))

	verificarError(t, gestor.RegistrarPago(
		2, 9.00, "Cheque",
	))

	verificarError(t, gestor.RegistrarPago(
		2, 9.001, "Tarjeta",
	))

	verificarTotal(t, gestor, 21.00)

	if gestor.PedidoPagado(2) {
		t.Error("El segundo pedido no debe estar pagado")
	}

	verificarExito(t, gestor.RegistrarPago(
		2, 9.00, "Tarjeta",
	))

	pago, err := gestor.ObtenerPago(2)

	verificarExito(t, err)

	if pago.ID() != 2 {
		t.Error("Los pagos fallidos consumieron identificadores")
	}

	if pago.PedidoID() != 2 ||
		pago.Monto() != 9.00 {

		t.Error("Datos del segundo pago incorrectos")
	}

	verificarTotal(t, gestor, 30.00)

	_, err = gestor.ObtenerPago(3)

	verificarError(t, err)

	verificarExito(t, gestor.RegistrarPago(
		3, 4.50, "Transferencia",
	))

	verificarTotal(t, gestor, 34.50)

	if len(gestor.ObtenerPagos()) != 3 {
		t.Error("Solo deben existir tres pagos validos")
	}

	for id := 1; id <= 3; id++ {
		if !gestor.PedidoPagado(id) {
			t.Errorf("El pedido %d debe estar pagado", id)
		}
	}
}
