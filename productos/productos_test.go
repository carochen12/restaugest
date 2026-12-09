package productos

import (
	"math"
	"testing"

	"restaugest/categorias"
)

// verificarError comprueba que una operacion invalida
// devuelva un error.
func verificarError(t *testing.T, err error) {
	t.Helper()

	if err == nil {
		t.Fatal("Se esperaba un error")
	}
}

// verificarExito comprueba que una operacion sea exitosa.
func verificarExito(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}
}

// prepararGestor crea las dependencias necesarias
// para realizar pruebas independientes.
func prepararGestor(t *testing.T) *GestorProductos {
	t.Helper()

	gestorCategorias := categorias.NewGestorCategorias()

	verificarExito(t, gestorCategorias.CrearCategoria(
		"Entradas", "Entradas del restaurante",
	))

	verificarExito(t, gestorCategorias.CrearCategoria(
		"Bebidas", "Bebidas del restaurante",
	))

	return NewGestorProductos(gestorCategorias)
}

// TestNewProductoValido verifica el constructor y los getters.
func TestNewProductoValido(t *testing.T) {
	producto, err := NewProducto(1, "Ensalada Cesar", 5.50, 1)

	verificarExito(t, err)

	if producto.ID() != 1 {
		t.Error("ID incorrecto")
	}

	if producto.Nombre() != "Ensalada Cesar" {
		t.Error("Nombre incorrecto")
	}

	if producto.Precio() != 5.50 {
		t.Error("Precio incorrecto")
	}

	if producto.CategoriaID() != 1 {
		t.Error("Categoria incorrecta")
	}
}

// TestNewProductoInvalido comprueba las validaciones
// del constructor.
func TestNewProductoInvalido(t *testing.T) {
	casos := []struct {
		nombrePrueba string
		id           int
		nombre       string
		precio       float64
		categoriaID  int
	}{
		{"ID cero", 0, "Ensalada", 5.50, 1},
		{"ID negativo", -1, "Ensalada", 5.50, 1},
		{"Nombre vacio", 1, "", 5.50, 1},
		{"Nombre con espacios", 1, "   ", 5.50, 1},
		{"Nombre numerico", 1, "12345", 5.50, 1},
		{"Nombre sin letras", 1, "---", 5.50, 1},
		{"Precio negativo", 1, "Ensalada", -5, 1},
		{"Precio cero", 1, "Ensalada", 0, 1},
		{"Precio NaN", 1, "Ensalada", math.NaN(), 1},
		{"Precio infinito positivo", 1, "Ensalada", math.Inf(1), 1},
		{"Precio infinito negativo", 1, "Ensalada", math.Inf(-1), 1},
		{"Categoria cero", 1, "Ensalada", 5.50, 0},
		{"Categoria negativa", 1, "Ensalada", 5.50, -1},
	}

	for _, caso := range casos {
		t.Run(caso.nombrePrueba, func(t *testing.T) {
			producto, err := NewProducto(
				caso.id,
				caso.nombre,
				caso.precio,
				caso.categoriaID,
			)

			verificarError(t, err)

			if producto != nil {
				t.Error("No debe crearse un producto invalido")
			}
		})
	}
}

// TestProductoSettersValidos verifica las modificaciones.
func TestProductoSettersValidos(t *testing.T) {
	producto, err := NewProducto(1, "Ensalada", 5.50, 1)

	verificarExito(t, err)

	verificarExito(t, producto.SetNombre("Jugo de naranja"))
	verificarExito(t, producto.SetPrecio(3.25))
	verificarExito(t, producto.SetCategoriaID(2))

	if producto.Nombre() != "Jugo de naranja" {
		t.Error("El nombre no fue actualizado")
	}

	if producto.Precio() != 3.25 {
		t.Error("El precio no fue actualizado")
	}

	if producto.CategoriaID() != 2 {
		t.Error("La categoria no fue actualizada")
	}
}

// TestProductoSettersInvalidos verifica que los datos
// originales se conserven ante modificaciones invalidas.
func TestProductoSettersInvalidos(t *testing.T) {
	producto, err := NewProducto(1, "Ensalada", 5.50, 1)

	verificarExito(t, err)

	verificarError(t, producto.SetNombre(""))
	verificarError(t, producto.SetNombre("12345"))
	verificarError(t, producto.SetPrecio(-10))
	verificarError(t, producto.SetPrecio(0))
	verificarError(t, producto.SetPrecio(math.NaN()))
	verificarError(t, producto.SetPrecio(math.Inf(1)))
	verificarError(t, producto.SetPrecio(math.Inf(-1)))
	verificarError(t, producto.SetCategoriaID(0))
	verificarError(t, producto.SetCategoriaID(-1))

	if producto.Nombre() != "Ensalada" ||
		producto.Precio() != 5.50 ||
		producto.CategoriaID() != 1 {

		t.Error("Los datos originales fueron modificados")
	}
}

// TestProductoEliminarEspacios comprueba la limpieza del nombre.
func TestProductoEliminarEspacios(t *testing.T) {
	producto, err := NewProducto(
		1, "  Ensalada Cesar  ", 5.50, 1,
	)

	verificarExito(t, err)

	if producto.Nombre() != "Ensalada Cesar" {
		t.Error("No se eliminaron los espacios")
	}
}

// TestAgregarProducto verifica el registro y la asignacion
// consecutiva de identificadores.
func TestAgregarProducto(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.AgregarProducto(
		"Ensalada Cesar", 5.50, 1,
	))

	verificarExito(t, gestor.AgregarProducto(
		"Jugo de naranja", 3.00, 2,
	))

	producto1, err := gestor.ObtenerProducto(1)
	verificarExito(t, err)

	producto2, err := gestor.ObtenerProducto(2)
	verificarExito(t, err)

	if producto1.ID() != 1 ||
		producto1.Nombre() != "Ensalada Cesar" ||
		producto1.Precio() != 5.50 ||
		producto1.CategoriaID() != 1 {

		t.Error("Primer producto incorrecto")
	}

	if producto2.ID() != 2 ||
		producto2.Nombre() != "Jugo de naranja" ||
		producto2.Precio() != 3.00 ||
		producto2.CategoriaID() != 2 {

		t.Error("Segundo producto incorrecto")
	}
}

// TestAgregarProductoInvalido comprueba que los registros
// fallidos no consuman identificadores.
func TestAgregarProductoInvalido(t *testing.T) {
	gestor := prepararGestor(t)

	verificarError(t, gestor.AgregarProducto("", 5.50, 1))
	verificarError(t, gestor.AgregarProducto("Ensalada", -5, 1))
	verificarError(t, gestor.AgregarProducto("Ensalada", 5.50, 0))

	verificarExito(t, gestor.AgregarProducto(
		"Ensalada", 5.50, 1,
	))

	producto, err := gestor.ObtenerProducto(1)
	verificarExito(t, err)

	if producto.ID() != 1 {
		t.Error("Los registros fallidos consumieron identificadores")
	}

	_, err = gestor.ObtenerProducto(2)
	verificarError(t, err)
}

// TestAgregarProductoCategoriaInexistente verifica
// la integridad entre productos y categorias.
func TestAgregarProductoCategoriaInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	verificarError(t, gestor.AgregarProducto(
		"Ensalada", 5.50, 99,
	))

	_, err := gestor.ObtenerProducto(1)
	verificarError(t, err)
}

// TestAgregarProductoSinGestorCategorias comprueba
// el manejo de dependencias no disponibles.
func TestAgregarProductoSinGestorCategorias(t *testing.T) {
	gestor := NewGestorProductos(nil)

	verificarError(t, gestor.AgregarProducto(
		"Ensalada", 5.50, 1,
	))
}

// TestAgregarProductoDuplicado verifica la deteccion
// de nombres duplicados.
func TestAgregarProductoDuplicado(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.AgregarProducto(
		"Ensalada Cesar", 5.50, 1,
	))

	nombres := []string{
		"Ensalada Cesar",
		"ENSALADA CESAR",
		"ensalada cesar",
		"  Ensalada Cesar  ",
	}

	for _, nombre := range nombres {
		t.Run(nombre, func(t *testing.T) {
			verificarError(t, gestor.AgregarProducto(
				nombre, 6.00, 1,
			))
		})
	}

	listado, err := gestor.ListarProductos()
	verificarExito(t, err)

	if len(listado) != 1 {
		t.Error("Se almacenaron productos duplicados")
	}
}

// TestObtenerProductoInexistente comprueba la busqueda
// de identificadores no registrados.
func TestObtenerProductoInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	producto, err := gestor.ObtenerProducto(99)

	verificarError(t, err)

	if producto != nil {
		t.Error("No debe devolverse un producto inexistente")
	}
}

// TestObtenerProductoCopia comprueba la encapsulacion.
func TestObtenerProductoCopia(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.AgregarProducto(
		"Ensalada", 5.50, 1,
	))

	copia, err := gestor.ObtenerProducto(1)
	verificarExito(t, err)

	verificarExito(t, copia.SetNombre("Producto modificado"))
	verificarExito(t, copia.SetPrecio(100))
	verificarExito(t, copia.SetCategoriaID(2))

	original, err := gestor.ObtenerProducto(1)
	verificarExito(t, err)

	if original.Nombre() != "Ensalada" ||
		original.Precio() != 5.50 ||
		original.CategoriaID() != 1 {

		t.Error("La copia modifico el producto original")
	}
}

// TestActualizarProducto verifica una actualizacion exitosa.
func TestActualizarProducto(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.AgregarProducto(
		"Ensalada", 5.50, 1,
	))

	verificarExito(t, gestor.ActualizarProducto(
		1, "Jugo natural", 3.50, 2,
	))

	producto, err := gestor.ObtenerProducto(1)
	verificarExito(t, err)

	if producto.ID() != 1 ||
		producto.Nombre() != "Jugo natural" ||
		producto.Precio() != 3.50 ||
		producto.CategoriaID() != 2 {

		t.Error("La actualizacion fue incorrecta")
	}
}

// TestActualizarProductoMismoNombre permite modificar
// el precio sin cambiar el nombre.
func TestActualizarProductoMismoNombre(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.AgregarProducto(
		"Ensalada", 5.50, 1,
	))

	verificarExito(t, gestor.ActualizarProducto(
		1, "Ensalada", 6.50, 1,
	))

	producto, err := gestor.ObtenerProducto(1)
	verificarExito(t, err)

	if producto.Precio() != 6.50 {
		t.Error("El precio no fue actualizado")
	}
}

// TestActualizarProductoInexistente verifica que no
// se modifiquen productos que no existen.
func TestActualizarProductoInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	verificarError(t, gestor.ActualizarProducto(
		99, "Ensalada", 5.50, 1,
	))
}

// TestActualizarProductoInvalido comprueba las validaciones
// y la integridad de los datos originales.
func TestActualizarProductoInvalido(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.AgregarProducto(
		"Ensalada", 5.50, 1,
	))

	verificarExito(t, gestor.AgregarProducto(
		"Jugo", 3.00, 2,
	))

	casos := []struct {
		prueba      string
		nombre      string
		precio      float64
		categoriaID int
	}{
		{"Nombre vacio", "", 6.00, 1},
		{"Nombre numerico", "123", 6.00, 1},
		{"Precio negativo", "Ensalada nueva", -5, 1},
		{"Precio cero", "Ensalada nueva", 0, 1},
		{"Precio NaN", "Ensalada nueva", math.NaN(), 1},
		{"Precio infinito", "Ensalada nueva", math.Inf(1), 1},
		{"Categoria invalida", "Ensalada nueva", 6.00, 0},
		{"Categoria inexistente", "Ensalada nueva", 6.00, 99},
		{"Nombre duplicado", "Jugo", 6.00, 2},
		{"Duplicado mayusculas", "JUGO", 6.00, 2},
		{"Duplicado minusculas", "jugo", 6.00, 2},
	}

	for _, caso := range casos {
		t.Run(caso.prueba, func(t *testing.T) {
			verificarError(t, gestor.ActualizarProducto(
				1,
				caso.nombre,
				caso.precio,
				caso.categoriaID,
			))

			producto, err := gestor.ObtenerProducto(1)
			verificarExito(t, err)

			if producto.Nombre() != "Ensalada" ||
				producto.Precio() != 5.50 ||
				producto.CategoriaID() != 1 {

				t.Error("Una actualizacion fallida modifico los datos")
			}
		})
	}
}

// TestActualizarProductoSinGestorCategorias comprueba
// el manejo de una dependencia no disponible.
func TestActualizarProductoSinGestorCategorias(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.AgregarProducto(
		"Ensalada", 5.50, 1,
	))

	// Se simula una dependencia no disponible.
	gestor.categorias = nil

	verificarError(t, gestor.ActualizarProducto(
		1, "Ensalada nueva", 6.50, 1,
	))

	producto, err := gestor.ObtenerProducto(1)
	verificarExito(t, err)

	if producto.Nombre() != "Ensalada" ||
		producto.Precio() != 5.50 {

		t.Error("Los datos originales fueron modificados")
	}
}

// TestListarProductos verifica el contenido y el orden.
func TestListarProductos(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.AgregarProducto(
		"Ensalada Cesar", 5.50, 1,
	))

	verificarExito(t, gestor.AgregarProducto(
		"Jugo de naranja", 3.00, 2,
	))

	listado, err := gestor.ListarProductos()
	verificarExito(t, err)

	esperado := []string{
		"ID: 1 | Nombre: Ensalada Cesar | Precio: $5.50 | Categoria: Entradas",
		"ID: 2 | Nombre: Jugo de naranja | Precio: $3.00 | Categoria: Bebidas",
	}

	if len(listado) != len(esperado) {
		t.Fatalf("Cantidad incorrecta: %d", len(listado))
	}

	for i := range esperado {
		if listado[i] != esperado[i] {
			t.Errorf(
				"Producto incorrecto. Esperado: %s. Obtenido: %s",
				esperado[i],
				listado[i],
			)
		}
	}
}

// TestListarProductosVacio verifica el listado sin registros.
func TestListarProductosVacio(t *testing.T) {
	gestor := prepararGestor(t)

	listado, err := gestor.ListarProductos()

	verificarError(t, err)

	if listado != nil {
		t.Error("El listado debe ser nil")
	}
}

// TestListarProductosSinGestorCategorias comprueba
// el manejo de dependencias no disponibles.
func TestListarProductosSinGestorCategorias(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.AgregarProducto(
		"Ensalada", 5.50, 1,
	))

	gestor.categorias = nil

	listado, err := gestor.ListarProductos()

	verificarError(t, err)

	if listado != nil {
		t.Error("No debe devolverse un listado")
	}
}

// TestListarProductosCategoriaInexistente simula
// una inconsistencia entre productos y categorias.
func TestListarProductosCategoriaInexistente(t *testing.T) {
	gestor := prepararGestor(t)

	verificarExito(t, gestor.AgregarProducto(
		"Ensalada", 5.50, 1,
	))

	// Se simula un gestor sin las categorias originales.
	gestor.categorias = categorias.NewGestorCategorias()

	listado, err := gestor.ListarProductos()

	verificarError(t, err)

	if listado != nil {
		t.Error("No debe devolverse un listado inconsistente")
	}
}
