package inventario

import (
	"testing"

	"restaugest/categorias"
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
func prepararGestor(t *testing.T) *GestorInventario {
	t.Helper()

	gestorCategorias := categorias.NewGestorCategorias()

	verificarExito(t, gestorCategorias.CrearCategoria(
		"Entradas", "Entradas del restaurante",
	))

	verificarExito(t, gestorCategorias.CrearCategoria(
		"Bebidas", "Bebidas del restaurante",
	))

	gestorProductos := productos.NewGestorProductos(
		gestorCategorias,
	)

	verificarExito(t, gestorProductos.AgregarProducto(
		"Ensalada Cesar", 5.50, 1,
	))

	verificarExito(t, gestorProductos.AgregarProducto(
		"Jugo de naranja", 3.00, 2,
	))

	return NewGestorInventario(gestorProductos)
}

// verificarStock comprueba la cantidad disponible.
func verificarStock(
	t *testing.T,
	gestor *GestorInventario,
	productoID, esperado int,
) {
	t.Helper()

	cantidad, err := gestor.ConsultarStock(productoID)

	verificarExito(t, err)

	if cantidad != esperado {
		t.Errorf(
			"Stock esperado: %d. Stock obtenido: %d",
			esperado,
			cantidad,
		)
	}
}

// TestNewExistenciaValida verifica el constructor
// y los getters.
func TestNewExistenciaValida(t *testing.T) {
	existencia, err := NewExistencia(1, 20)

	verificarExito(t, err)

	if existencia.ProductoID() != 1 {
		t.Error("ID del producto incorrecto")
	}

	if existencia.Cantidad() != 20 {
		t.Error("Cantidad incorrecta")
	}
}

// TestNewExistenciaStockCero comprueba que se permita
// registrar un producto sin existencias.
func TestNewExistenciaStockCero(t *testing.T) {
	existencia, err := NewExistencia(1, 0)

	verificarExito(t, err)

	if existencia.Cantidad() != 0 {
		t.Error("El stock debe ser cero")
	}
}

// TestNewExistenciaInvalida verifica las validaciones
// del constructor.
func TestNewExistenciaInvalida(t *testing.T) {
	casos := []struct {
		nombre     string
		productoID int
		cantidad   int
	}{
		{"ID cero", 0, 20},
		{"ID negativo", -1, 20},
		{"Cantidad negativa", 1, -10},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			existencia, err := NewExistencia(
				caso.productoID,
				caso.cantidad,
			)

			verificarError(t, err)

			if existencia != nil {
				t.Error("No debe crearse una existencia invalida")
			}
		})
	}
}

// TestExistenciaSetCantidadValida verifica
// las modificaciones permitidas.
func TestExistenciaSetCantidadValida(t *testing.T) {
	existencia, err := NewExistencia(1, 20)

	verificarExito(t, err)

	verificarExito(t, existencia.SetCantidad(45))

	if existencia.Cantidad() != 45 {
		t.Error("La cantidad no fue actualizada")
	}

	verificarExito(t, existencia.SetCantidad(0))

	if existencia.Cantidad() != 0 {
		t.Error("La cantidad debe ser cero")
	}
}

// TestExistenciaSetCantidadInvalida verifica que
// un cambio invalido conserve los datos originales.
func TestExistenciaSetCantidadInvalida(t *testing.T) {
	existencia, err := NewExistencia(1, 20)

	verificarExito(t, err)

	verificarError(t, existencia.SetCantidad(-10))

	if existencia.Cantidad() != 20 {
		t.Error("El stock original fue modificado")
	}
}

// TestRegistrarStock comprueba el registro
// de existencias iniciales.
func TestRegistrarStock(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarStock(1, 20))
	verificarExito(t, gestor.RegistrarStock(2, 50))

	verificarStock(t, gestor, 1, 20)
	verificarStock(t, gestor, 2, 50)
}

// TestRegistrarStockCero verifica el registro
// de existencias con cantidad cero.
func TestRegistrarStockCero(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarStock(1, 0))

	verificarStock(t, gestor, 1, 0)
}

// TestRegistrarStockNegativo verifica que no se
// almacenen cantidades negativas.
func TestRegistrarStockNegativo(t *testing.T) {
	gestor := prepararGestor(t)

	verificarError(t, gestor.RegistrarStock(1, -10))

	_, err := gestor.ConsultarStock(1)

	verificarError(t, err)

	verificarExito(t, gestor.RegistrarStock(1, 20))

	verificarStock(t, gestor, 1, 20)
}

// TestRegistrarStockProductoInexistente comprueba
// la integridad entre inventario y productos.
func TestRegistrarStockProductoInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	verificarError(t, gestor.RegistrarStock(99, 20))

	_, err := gestor.ConsultarStock(99)

	verificarError(t, err)
}

// TestRegistrarStockSinGestorProductos verifica
// el manejo de dependencias no disponibles.
func TestRegistrarStockSinGestorProductos(t *testing.T) {
	gestor := NewGestorInventario(nil)

	verificarError(t, gestor.RegistrarStock(1, 20))
}

// TestRegistrarStockDuplicado verifica que un producto
// no pueda tener dos registros de existencias.
func TestRegistrarStockDuplicado(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarStock(1, 20))

	verificarError(t, gestor.RegistrarStock(1, 100))

	verificarStock(t, gestor, 1, 20)
}

// TestConsultarStockInexistente verifica la consulta
// de un producto sin existencias registradas.
func TestConsultarStockInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	cantidad, err := gestor.ConsultarStock(99)

	verificarError(t, err)

	if cantidad != 0 {
		t.Error("La cantidad devuelta debe ser cero")
	}
}

// TestActualizarStock verifica el reemplazo
// de la cantidad disponible.
func TestActualizarStock(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarStock(1, 20))

	verificarExito(t, gestor.ActualizarStock(1, 45))

	verificarStock(t, gestor, 1, 45)

	verificarExito(t, gestor.ActualizarStock(1, 0))

	verificarStock(t, gestor, 1, 0)
}

// TestActualizarStockNegativo verifica que una
// actualizacion invalida no modifique el inventario.
func TestActualizarStockNegativo(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarStock(1, 20))

	verificarError(t, gestor.ActualizarStock(1, -10))

	verificarStock(t, gestor, 1, 20)
}

// TestActualizarStockInexistente verifica que no se
// actualicen existencias no registradas.
func TestActualizarStockInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	verificarError(t, gestor.ActualizarStock(99, 20))
}

// TestAumentarStock verifica las entradas de productos.
func TestAumentarStock(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarStock(1, 20))

	verificarExito(t, gestor.AumentarStock(1, 10))

	verificarStock(t, gestor, 1, 30)

	verificarExito(t, gestor.AumentarStock(1, 5))

	verificarStock(t, gestor, 1, 35)
}

// TestAumentarStockCantidadInvalida verifica
// que las entradas sean positivas.
func TestAumentarStockCantidadInvalida(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarStock(1, 20))

	casos := []struct {
		nombre   string
		cantidad int
	}{
		{"Cantidad cero", 0},
		{"Cantidad negativa", -10},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			verificarError(t, gestor.AumentarStock(
				1, caso.cantidad,
			))

			verificarStock(t, gestor, 1, 20)
		})
	}
}

// TestAumentarStockInexistente verifica el manejo
// de entradas para existencias no registradas.
func TestAumentarStockInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	verificarError(t, gestor.AumentarStock(99, 10))
}

// TestAumentarStockLimite verifica la proteccion
// contra desbordamiento de numeros enteros.
func TestAumentarStockLimite(t *testing.T) {
	gestor := prepararGestor(t)

	maxInt := int(^uint(0) >> 1)

	verificarExito(t, gestor.RegistrarStock(
		1, maxInt-1,
	))

	verificarExito(t, gestor.AumentarStock(1, 1))

	verificarStock(t, gestor, 1, maxInt)

	verificarError(t, gestor.AumentarStock(1, 1))

	verificarStock(t, gestor, 1, maxInt)
}

// TestDisminuirStock verifica las salidas de productos.
func TestDisminuirStock(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarStock(1, 20))

	verificarExito(t, gestor.DisminuirStock(1, 5))

	verificarStock(t, gestor, 1, 15)

	verificarExito(t, gestor.DisminuirStock(1, 3))

	verificarStock(t, gestor, 1, 12)
}

// TestDisminuirStockHastaCero verifica que se pueda
// retirar la totalidad de las existencias.
func TestDisminuirStockHastaCero(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarStock(1, 20))

	verificarExito(t, gestor.DisminuirStock(1, 20))

	verificarStock(t, gestor, 1, 0)
}

// TestDisminuirStockCantidadInvalida verifica
// que las salidas sean positivas.
func TestDisminuirStockCantidadInvalida(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarStock(1, 20))

	casos := []struct {
		nombre   string
		cantidad int
	}{
		{"Cantidad cero", 0},
		{"Cantidad negativa", -5},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			verificarError(t, gestor.DisminuirStock(
				1, caso.cantidad,
			))

			verificarStock(t, gestor, 1, 20)
		})
	}
}

// TestDisminuirStockInexistente comprueba el manejo
// de salidas para existencias no registradas.
func TestDisminuirStockInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	verificarError(t, gestor.DisminuirStock(99, 5))
}

// TestDisminuirStockInsuficiente verifica que
// las existencias nunca sean negativas.
func TestDisminuirStockInsuficiente(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarStock(1, 20))

	verificarError(t, gestor.DisminuirStock(1, 25))

	verificarStock(t, gestor, 1, 20)
}

// TestDisminuirStockAgotado verifica que no se
// retiren productos cuando el stock es cero.
func TestDisminuirStockAgotado(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarStock(1, 0))

	verificarError(t, gestor.DisminuirStock(1, 1))

	verificarStock(t, gestor, 1, 0)
}

// TestListarInventario verifica el contenido
// y el orden de registro.
func TestListarInventario(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarStock(2, 50))
	verificarExito(t, gestor.RegistrarStock(1, 20))

	listado, err := gestor.ListarInventario()

	verificarExito(t, err)

	esperado := []string{
		"ID: 2 | Producto: Jugo de naranja | Stock: 50 unidades",
		"ID: 1 | Producto: Ensalada Cesar | Stock: 20 unidades",
	}

	if len(listado) != len(esperado) {
		t.Fatalf(
			"Cantidad incorrecta de registros: %d",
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

// TestListarInventarioVacio verifica el comportamiento
// cuando no existen registros.
func TestListarInventarioVacio(t *testing.T) {
	gestor := prepararGestor(t)

	listado, err := gestor.ListarInventario()

	verificarError(t, err)

	if listado != nil {
		t.Error("El listado debe ser nil")
	}
}

// TestListarInventarioSinGestorProductos verifica
// el manejo de dependencias no disponibles.
func TestListarInventarioSinGestorProductos(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarStock(1, 20))

	// Se simula una dependencia no disponible.
	gestor.productos = nil

	listado, err := gestor.ListarInventario()

	verificarError(t, err)

	if listado != nil {
		t.Error("No debe devolverse un listado")
	}
}

// TestListarInventarioProductoInexistente simula
// una inconsistencia entre inventario y productos.
func TestListarInventarioProductoInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarStock(1, 20))

	// Se simula un gestor sin los productos originales.
	gestor.productos = productos.NewGestorProductos(
		categorias.NewGestorCategorias(),
	)

	listado, err := gestor.ListarInventario()

	verificarError(t, err)

	if listado != nil {
		t.Error("No debe devolverse un listado inconsistente")
	}
}

// TestIntegridadInventario comprueba que las operaciones
// exitosas y fallidas mantengan cantidades coherentes.
func TestIntegridadInventario(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.RegistrarStock(1, 20))
	verificarExito(t, gestor.RegistrarStock(2, 50))

	verificarExito(t, gestor.AumentarStock(1, 10))
	verificarExito(t, gestor.DisminuirStock(1, 5))

	verificarError(t, gestor.DisminuirStock(1, 100))
	verificarError(t, gestor.ActualizarStock(1, -10))
	verificarError(t, gestor.RegistrarStock(1, 200))

	verificarStock(t, gestor, 1, 25)
	verificarStock(t, gestor, 2, 50)
}
