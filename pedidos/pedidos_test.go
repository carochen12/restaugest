package pedidos

import (
	"math"
	"testing"
	"time"

	"restaugest/categorias"
	"restaugest/clientes"
	"restaugest/inventario"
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
func prepararGestor(t *testing.T) *GestorPedidos {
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

	gestorProductos := productos.NewGestorProductos(
		gestorCategorias,
	)

	verificarExito(t, gestorProductos.AgregarProducto(
		"Pollo a la plancha", 10.50, 1,
	))

	verificarExito(t, gestorProductos.AgregarProducto(
		"Jugo de naranja", 3.00, 2,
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

	return NewGestorPedidos(
		gestorClientes,
		gestorProductos,
		gestorInventario,
	)
}

// verificarStock comprueba la cantidad disponible.
func verificarStock(
	t *testing.T,
	gestor *GestorPedidos,
	productoID, esperado int,
) {
	t.Helper()

	cantidad, err := gestor.inventario.ConsultarStock(
		productoID,
	)

	verificarExito(t, err)

	if cantidad != esperado {
		t.Errorf(
			"Stock esperado: %d. Stock obtenido: %d",
			esperado,
			cantidad,
		)
	}
}

// TestNewPedidoValido verifica el constructor
// y todos los getters.
func TestNewPedidoValido(t *testing.T) {
	antes := time.Now()

	pedido, err := NewPedido(
		1, 1, 2, 3, 10.50,
	)

	despues := time.Now()

	verificarExito(t, err)

	if pedido.ID() != 1 {
		t.Error("ID del pedido incorrecto")
	}

	if pedido.ClienteID() != 1 {
		t.Error("ID del cliente incorrecto")
	}

	if pedido.ProductoID() != 2 {
		t.Error("ID del producto incorrecto")
	}

	if pedido.Cantidad() != 3 {
		t.Error("Cantidad incorrecta")
	}

	if pedido.PrecioUnitario() != 10.50 {
		t.Error("Precio unitario incorrecto")
	}

	if pedido.Total() != 31.50 {
		t.Error("Total incorrecto")
	}

	if pedido.Fecha().IsZero() {
		t.Error("La fecha no debe estar vacia")
	}

	if pedido.Fecha().Before(antes) ||
		pedido.Fecha().After(despues) {

		t.Error("Fecha de creacion incorrecta")
	}
}

// TestNewPedidoInvalido comprueba las validaciones
// del constructor.
func TestNewPedidoInvalido(t *testing.T) {
	casos := []struct {
		nombre         string
		id             int
		clienteID      int
		productoID     int
		cantidad       int
		precioUnitario float64
	}{
		{"ID cero", 0, 1, 1, 2, 10.50},
		{"ID negativo", -1, 1, 1, 2, 10.50},
		{"Cliente cero", 1, 0, 1, 2, 10.50},
		{"Cliente negativo", 1, -1, 1, 2, 10.50},
		{"Producto cero", 1, 1, 0, 2, 10.50},
		{"Producto negativo", 1, 1, -1, 2, 10.50},
		{"Cantidad cero", 1, 1, 1, 0, 10.50},
		{"Cantidad negativa", 1, 1, 1, -2, 10.50},
		{"Precio cero", 1, 1, 1, 2, 0},
		{"Precio negativo", 1, 1, 1, 2, -10.50},
		{"Precio NaN", 1, 1, 1, 2, math.NaN()},
		{"Precio infinito positivo", 1, 1, 1, 2, math.Inf(1)},
		{"Precio infinito negativo", 1, 1, 1, 2, math.Inf(-1)},
		{"Total desbordado", 1, 1, 1, 2, math.MaxFloat64},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			pedido, err := NewPedido(
				caso.id,
				caso.clienteID,
				caso.productoID,
				caso.cantidad,
				caso.precioUnitario,
			)

			verificarError(t, err)

			if pedido != nil {
				t.Error("No debe crearse un pedido invalido")
			}
		})
	}
}

// TestPedidoRedondeo verifica el redondeo
// del importe a dos decimales.
func TestPedidoRedondeo(t *testing.T) {
	pedido, err := NewPedido(
		1, 1, 1, 3, 2.333,
	)

	verificarExito(t, err)

	if pedido.Total() != 7.00 {
		t.Errorf(
			"Total esperado: 7.00. Obtenido: %.2f",
			pedido.Total(),
		)
	}
}

// TestCrearPedido verifica el registro
// y el descuento automatico del inventario.
func TestCrearPedido(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.CrearPedido(
		1, 1, 2,
	))

	pedido, err := gestor.ObtenerPedido(1)

	verificarExito(t, err)

	if pedido.ID() != 1 ||
		pedido.ClienteID() != 1 ||
		pedido.ProductoID() != 1 ||
		pedido.Cantidad() != 2 ||
		pedido.PrecioUnitario() != 10.50 ||
		pedido.Total() != 21.00 {

		t.Error("Los datos del pedido son incorrectos")
	}

	verificarStock(t, gestor, 1, 28)
	verificarStock(t, gestor, 2, 50)
}

// TestCrearPedidosConsecutivos verifica la asignacion
// consecutiva de identificadores.
func TestCrearPedidosConsecutivos(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.CrearPedido(1, 1, 2))
	verificarExito(t, gestor.CrearPedido(2, 2, 3))
	verificarExito(t, gestor.CrearPedido(1, 1, 1))

	totales := []float64{
		21.00,
		9.00,
		10.50,
	}

	for i, total := range totales {
		pedido, err := gestor.ObtenerPedido(i + 1)

		verificarExito(t, err)

		if pedido.ID() != i+1 {
			t.Error("Identificador incorrecto")
		}

		if pedido.Total() != total {
			t.Error("Total incorrecto")
		}
	}

	verificarStock(t, gestor, 1, 27)
	verificarStock(t, gestor, 2, 47)
}

// TestCrearPedidoSinGestores verifica el manejo
// de dependencias no disponibles.
func TestCrearPedidoSinGestores(t *testing.T) {
	casos := []string{
		"Sin clientes",
		"Sin productos",
		"Sin inventario",
		"Sin gestores",
	}

	for _, caso := range casos {
		t.Run(caso, func(t *testing.T) {
			gestor := prepararGestor(t)

			switch caso {
			case "Sin clientes":
				gestor.clientes = nil

			case "Sin productos":
				gestor.productos = nil

			case "Sin inventario":
				gestor.inventario = nil

			case "Sin gestores":
				gestor = NewGestorPedidos(
					nil, nil, nil,
				)
			}

			verificarError(t, gestor.CrearPedido(
				1, 1, 2,
			))

			_, err := gestor.ObtenerPedido(1)

			verificarError(t, err)
		})
	}
}

// TestCrearPedidoCantidadInvalida verifica que
// las cantidades sean positivas.
func TestCrearPedidoCantidadInvalida(t *testing.T) {
	gestor := prepararGestor(t)

	casos := []struct {
		nombre   string
		cantidad int
	}{
		{"Cantidad cero", 0},
		{"Cantidad negativa", -5},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			verificarError(t, gestor.CrearPedido(
				1, 1, caso.cantidad,
			))

			verificarStock(t, gestor, 1, 30)
		})
	}

	_, err := gestor.ObtenerPedido(1)

	verificarError(t, err)
}

// TestCrearPedidoClienteInexistente verifica
// la integridad entre pedidos y clientes.
func TestCrearPedidoClienteInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	verificarError(t, gestor.CrearPedido(
		99, 1, 2,
	))

	verificarStock(t, gestor, 1, 30)

	_, err := gestor.ObtenerPedido(1)

	verificarError(t, err)
}

// TestCrearPedidoProductoInexistente verifica
// la integridad entre pedidos y productos.
func TestCrearPedidoProductoInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	verificarError(t, gestor.CrearPedido(
		1, 99, 2,
	))

	verificarStock(t, gestor, 1, 30)
	verificarStock(t, gestor, 2, 50)

	_, err := gestor.ObtenerPedido(1)

	verificarError(t, err)
}

// TestCrearPedidoSinStockRegistrado verifica
// el manejo de productos sin inventario.
func TestCrearPedidoSinStockRegistrado(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.productos.AgregarProducto(
		"Sopa de verduras", 5.00, 1,
	))

	verificarError(t, gestor.CrearPedido(
		1, 3, 2,
	))

	_, err := gestor.ObtenerPedido(1)

	verificarError(t, err)
}

// TestCrearPedidoStockInsuficiente verifica que
// no se vendan cantidades superiores al inventario.
func TestCrearPedidoStockInsuficiente(t *testing.T) {
	gestor := prepararGestor(t)

	verificarError(t, gestor.CrearPedido(
		1, 1, 100,
	))

	verificarStock(t, gestor, 1, 30)

	_, err := gestor.ObtenerPedido(1)

	verificarError(t, err)
}

// TestCrearPedidoStockExacto verifica que se pueda
// vender la totalidad de las existencias.
func TestCrearPedidoStockExacto(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.CrearPedido(
		1, 1, 30,
	))

	verificarStock(t, gestor, 1, 0)

	pedido, err := gestor.ObtenerPedido(1)

	verificarExito(t, err)

	if pedido.Total() != 315.00 {
		t.Error("Total incorrecto")
	}
}

// TestCrearPedidoStockAgotado verifica que no
// se creen pedidos cuando el inventario es cero.
func TestCrearPedidoStockAgotado(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.inventario.ActualizarStock(
		1, 0,
	))

	verificarError(t, gestor.CrearPedido(
		1, 1, 1,
	))

	verificarStock(t, gestor, 1, 0)

	_, err := gestor.ObtenerPedido(1)

	verificarError(t, err)
}

// TestCrearPedidoTotalInvalido verifica que un
// desbordamiento no modifique el inventario.
func TestCrearPedidoTotalInvalido(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.productos.AgregarProducto(
		"Producto especial",
		math.MaxFloat64,
		1,
	))

	verificarExito(t, gestor.inventario.RegistrarStock(
		3, 10,
	))

	verificarError(t, gestor.CrearPedido(
		1, 3, 2,
	))

	verificarStock(t, gestor, 3, 10)

	_, err := gestor.ObtenerPedido(1)

	verificarError(t, err)
}

// TestCrearPedidoConIDInvalido simula un estado
// interno incorrecto del contador.
func TestCrearPedidoConIDInvalido(t *testing.T) {
	gestor := prepararGestor(t)

	gestor.siguiente = 0

	verificarError(t, gestor.CrearPedido(
		1, 1, 2,
	))

	verificarStock(t, gestor, 1, 30)

	if len(gestor.pedidos) != 0 {
		t.Error("No debe almacenarse un pedido invalido")
	}
}

// TestPedidoConservarPrecio verifica que los pedidos
// mantengan el precio registrado originalmente.
func TestPedidoConservarPrecio(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.CrearPedido(
		1, 1, 2,
	))

	verificarExito(t, gestor.productos.ActualizarProducto(
		1, "Pollo a la plancha", 15.00, 1,
	))

	pedido, err := gestor.ObtenerPedido(1)

	verificarExito(t, err)

	if pedido.PrecioUnitario() != 10.50 ||
		pedido.Total() != 21.00 {

		t.Error("El pedido original cambio de precio")
	}

	verificarExito(t, gestor.CrearPedido(
		1, 1, 2,
	))

	nuevoPedido, err := gestor.ObtenerPedido(2)

	verificarExito(t, err)

	if nuevoPedido.PrecioUnitario() != 15.00 ||
		nuevoPedido.Total() != 30.00 {

		t.Error("El nuevo pedido no utiliza el precio actualizado")
	}

	verificarStock(t, gestor, 1, 26)
}

// TestObtenerPedidoInexistente verifica la busqueda
// de identificadores no registrados.
func TestObtenerPedidoInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	pedido, err := gestor.ObtenerPedido(99)

	verificarError(t, err)

	if pedido != nil {
		t.Error("No debe devolverse un pedido inexistente")
	}
}

// TestObtenerPedidoCopia comprueba la encapsulacion
// y la proteccion del registro original.
func TestObtenerPedidoCopia(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.CrearPedido(
		1, 1, 2,
	))

	copia, err := gestor.ObtenerPedido(1)

	verificarExito(t, err)

	copia.id = 99
	copia.clienteID = 2
	copia.productoID = 2
	copia.cantidad = 100
	copia.precioUnitario = 500
	copia.total = 50000

	original, err := gestor.ObtenerPedido(1)

	verificarExito(t, err)

	if original.ID() != 1 ||
		original.ClienteID() != 1 ||
		original.ProductoID() != 1 ||
		original.Cantidad() != 2 ||
		original.PrecioUnitario() != 10.50 ||
		original.Total() != 21.00 {

		t.Error("La copia modifico el pedido original")
	}

	verificarStock(t, gestor, 1, 28)
}

// TestConsultarPedido verifica la informacion
// presentada al consultar un pedido.
func TestConsultarPedido(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.CrearPedido(
		1, 1, 2,
	))

	datos, err := gestor.ConsultarPedido(1)

	verificarExito(t, err)

	esperado := "ID: 1 | Cliente: Ana Perez | Producto: Pollo a la plancha | Cantidad: 2 | Precio unitario: $10.50 | Total: $21.00"

	if datos != esperado {
		t.Errorf(
			"Esperado: %s. Obtenido: %s",
			esperado,
			datos,
		)
	}
}

// TestConsultarPedidoInexistente comprueba
// la consulta de pedidos no registrados.
func TestConsultarPedidoInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	datos, err := gestor.ConsultarPedido(99)

	verificarError(t, err)

	if datos != "" {
		t.Error("No debe devolverse informacion")
	}
}

// TestConsultarPedidoClienteInexistente simula
// una inconsistencia en los clientes registrados.
func TestConsultarPedidoClienteInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.CrearPedido(
		1, 1, 2,
	))

	gestor.clientes = clientes.NewGestorClientes()

	datos, err := gestor.ConsultarPedido(1)

	verificarError(t, err)

	if datos != "" {
		t.Error("No debe devolverse informacion inconsistente")
	}
}

// TestConsultarPedidoProductoInexistente simula
// una inconsistencia en los productos registrados.
func TestConsultarPedidoProductoInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.CrearPedido(
		1, 1, 2,
	))

	gestor.productos = productos.NewGestorProductos(
		categorias.NewGestorCategorias(),
	)

	datos, err := gestor.ConsultarPedido(1)

	verificarError(t, err)

	if datos != "" {
		t.Error("No debe devolverse informacion inconsistente")
	}
}

// TestListarPedidos verifica el contenido
// y el orden de registro.
func TestListarPedidos(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.CrearPedido(1, 1, 2))
	verificarExito(t, gestor.CrearPedido(2, 2, 3))

	listado, err := gestor.ListarPedidos()

	verificarExito(t, err)

	esperado := []string{
		"ID: 1 | Cliente: Ana Perez | Producto: Pollo a la plancha | Cantidad: 2 | Precio unitario: $10.50 | Total: $21.00",
		"ID: 2 | Cliente: Carlos Lopez | Producto: Jugo de naranja | Cantidad: 3 | Precio unitario: $3.00 | Total: $9.00",
	}

	if len(listado) != len(esperado) {
		t.Fatalf(
			"Cantidad incorrecta de pedidos: %d",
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

// TestListarPedidosVacio verifica el comportamiento
// cuando no existen pedidos registrados.
func TestListarPedidosVacio(t *testing.T) {
	gestor := prepararGestor(t)

	listado, err := gestor.ListarPedidos()

	verificarError(t, err)

	if listado != nil {
		t.Error("El listado debe ser nil")
	}
}

// TestListarPedidosInconsistentes verifica el manejo
// de errores durante la generacion del listado.
func TestListarPedidosInconsistentes(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.CrearPedido(
		1, 1, 2,
	))

	gestor.clientes = clientes.NewGestorClientes()

	listado, err := gestor.ListarPedidos()

	verificarError(t, err)

	if listado != nil {
		t.Error("No debe devolverse un listado inconsistente")
	}
}

// TestIntegridadPedidos comprueba que las operaciones
// fallidas no alteren el inventario ni los identificadores.
func TestIntegridadPedidos(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.CrearPedido(
		1, 1, 2,
	))

	verificarError(t, gestor.CrearPedido(
		99, 1, 2,
	))

	verificarError(t, gestor.CrearPedido(
		1, 99, 2,
	))

	verificarError(t, gestor.CrearPedido(
		1, 1, 100,
	))

	verificarError(t, gestor.CrearPedido(
		1, 1, -5,
	))

	verificarError(t, gestor.CrearPedido(
		1, 1, 0,
	))

	verificarStock(t, gestor, 1, 28)
	verificarStock(t, gestor, 2, 50)

	verificarExito(t, gestor.CrearPedido(
		2, 2, 3,
	))

	pedido, err := gestor.ObtenerPedido(2)

	verificarExito(t, err)

	if pedido.ID() != 2 {
		t.Error("Los pedidos fallidos consumieron identificadores")
	}

	if pedido.Total() != 9.00 {
		t.Error("Total incorrecto")
	}

	verificarStock(t, gestor, 1, 28)
	verificarStock(t, gestor, 2, 47)

	_, err = gestor.ObtenerPedido(3)

	verificarError(t, err)

	listado, err := gestor.ListarPedidos()

	verificarExito(t, err)

	if len(listado) != 2 {
		t.Error("Solo deben existir dos pedidos validos")
	}
}
