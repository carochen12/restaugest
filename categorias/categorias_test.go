
package categorias

import (
	"testing"
)

// TestNewCategoriaValida verifica el constructor
// y el funcionamiento de los getters.
func TestNewCategoriaValida(t *testing.T) {
	categoria, err := NewCategoria(
		1,
		"Entradas",
		"Entradas y aperitivos del restaurante",
	)

	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}

	if categoria.ID() != 1 {
		t.Errorf("ID incorrecto: %d", categoria.ID())
	}

	if categoria.Nombre() != "Entradas" {
		t.Errorf("Nombre incorrecto: %s", categoria.Nombre())
	}

	if categoria.Descripcion() != "Entradas y aperitivos del restaurante" {
		t.Errorf("Descripcion incorrecta: %s", categoria.Descripcion())
	}
}

// TestNewCategoriaInvalida verifica diferentes escenarios
// de validacion mediante pruebas basadas en tablas.
func TestNewCategoriaInvalida(t *testing.T) {
	casos := []struct {
		nombrePrueba string
		id           int
		nombre       string
		descripcion  string
	}{
		{"ID cero", 0, "Entradas", "Aperitivos"},
		{"ID negativo", -1, "Entradas", "Aperitivos"},
		{"Nombre vacio", 1, "", "Aperitivos"},
		{"Nombre con espacios", 1, "   ", "Aperitivos"},
		{"Nombre numerico", 1, "12345", "Aperitivos"},
		{"Nombre sin letras", 1, "---", "Aperitivos"},
		{"Descripcion vacia", 1, "Entradas", ""},
		{"Descripcion con espacios", 1, "Entradas", "   "},
	}

	for _, caso := range casos {
		t.Run(caso.nombrePrueba, func(t *testing.T) {
			categoria, err := NewCategoria(
				caso.id,
				caso.nombre,
				caso.descripcion,
			)

			if err == nil {
				t.Error("Se esperaba un error de validacion")
			}

			if categoria != nil {
				t.Error("No se debe crear una categoria invalida")
			}
		})
	}
}

// TestCategoriaSettersValidos verifica la modificacion
// de los atributos encapsulados.
func TestCategoriaSettersValidos(t *testing.T) {
	categoria, err := NewCategoria(
		1,
		"Entradas",
		"Aperitivos",
	)

	if err != nil {
		t.Fatalf("Error al crear categoria: %v", err)
	}

	if err := categoria.SetNombre("Entradas frias"); err != nil {
		t.Fatalf("Error al modificar nombre: %v", err)
	}

	if err := categoria.SetDescripcion("Aperitivos frios"); err != nil {
		t.Fatalf("Error al modificar descripcion: %v", err)
	}

	if categoria.Nombre() != "Entradas frias" {
		t.Error("El nombre no se actualizo correctamente")
	}

	if categoria.Descripcion() != "Aperitivos frios" {
		t.Error("La descripcion no se actualizo correctamente")
	}

	if categoria.ID() != 1 {
		t.Error("El identificador original fue modificado")
	}
}

// TestCategoriaSettersInvalidos verifica que los atributos
// originales se conservan ante modificaciones invalidas.
func TestCategoriaSettersInvalidos(t *testing.T) {
	categoria, err := NewCategoria(
		1,
		"Entradas",
		"Aperitivos",
	)

	if err != nil {
		t.Fatalf("Error al crear categoria: %v", err)
	}

	if err := categoria.SetNombre(""); err == nil {
		t.Error("Se esperaba un error por nombre vacio")
	}

	if err := categoria.SetNombre("12345"); err == nil {
		t.Error("Se esperaba un error por nombre numerico")
	}

	if err := categoria.SetDescripcion(""); err == nil {
		t.Error("Se esperaba un error por descripcion vacia")
	}

	if categoria.Nombre() != "Entradas" {
		t.Error("El nombre original fue modificado")
	}

	if categoria.Descripcion() != "Aperitivos" {
		t.Error("La descripcion original fue modificada")
	}
}

// TestCategoriaEliminarEspacios verifica la normalizacion
// de los datos ingresados.
func TestCategoriaEliminarEspacios(t *testing.T) {
	categoria, err := NewCategoria(
		1,
		"  Bebidas  ",
		"  Bebidas frias y calientes  ",
	)

	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}

	if categoria.Nombre() != "Bebidas" {
		t.Error("No se eliminaron los espacios del nombre")
	}

	if categoria.Descripcion() != "Bebidas frias y calientes" {
		t.Error("No se eliminaron los espacios de la descripcion")
	}
}

// TestCrearCategoria verifica el almacenamiento
// y la asignacion consecutiva de identificadores.
func TestCrearCategoria(t *testing.T) {
	gestor := NewGestorCategorias()

	if err := gestor.CrearCategoria(
		"Entradas",
		"Aperitivos",
	); err != nil {
		t.Fatalf("Error al crear primera categoria: %v", err)
	}

	if err := gestor.CrearCategoria(
		"Platos fuertes",
		"Platos principales",
	); err != nil {
		t.Fatalf("Error al crear segunda categoria: %v", err)
	}

	categoria1, err := gestor.ObtenerCategoria(1)

	if err != nil {
		t.Fatalf("Error al obtener primera categoria: %v", err)
	}

	categoria2, err := gestor.ObtenerCategoria(2)

	if err != nil {
		t.Fatalf("Error al obtener segunda categoria: %v", err)
	}

	if categoria1.ID() != 1 ||
		categoria1.Nombre() != "Entradas" ||
		categoria1.Descripcion() != "Aperitivos" {
		t.Error("Los datos de la primera categoria son incorrectos")
	}

	if categoria2.ID() != 2 ||
		categoria2.Nombre() != "Platos fuertes" ||
		categoria2.Descripcion() != "Platos principales" {
		t.Error("Los datos de la segunda categoria son incorrectos")
	}
}

// TestCrearCategoriaInvalida verifica que un registro
// fallido no almacena datos ni consume identificadores.
func TestCrearCategoriaInvalida(t *testing.T) {
	gestor := NewGestorCategorias()

	if err := gestor.CrearCategoria("", "Aperitivos"); err == nil {
		t.Error("Se esperaba un error por nombre vacio")
	}

	if err := gestor.CrearCategoria("Entradas", ""); err == nil {
		t.Error("Se esperaba un error por descripcion vacia")
	}

	if _, err := gestor.ObtenerCategoria(1); err == nil {
		t.Error("No se debe almacenar una categoria invalida")
	}

	if err := gestor.CrearCategoria(
		"Entradas",
		"Aperitivos",
	); err != nil {
		t.Fatalf("Error al crear categoria valida: %v", err)
	}

	categoria, err := gestor.ObtenerCategoria(1)

	if err != nil {
		t.Fatalf("El primer identificador debe seguir disponible: %v", err)
	}

	if categoria.ID() != 1 {
		t.Error("El registro fallido consumio un identificador")
	}
}

// TestCrearCategoriaDuplicada verifica la prevencion
// de nombres duplicados.
func TestCrearCategoriaDuplicada(t *testing.T) {
	gestor := NewGestorCategorias()

	if err := gestor.CrearCategoria(
		"Bebidas",
		"Bebidas frias y calientes",
	); err != nil {
		t.Fatalf("Error al crear categoria: %v", err)
	}

	casos := []struct {
		nombrePrueba string
		nombre       string
	}{
		{"Nombre identico", "Bebidas"},
		{"Nombre en mayusculas", "BEBIDAS"},
		{"Nombre en minusculas", "bebidas"},
		{"Nombre con espacios", "  Bebidas  "},
	}

	for _, caso := range casos {
		t.Run(caso.nombrePrueba, func(t *testing.T) {
			err := gestor.CrearCategoria(
				caso.nombre,
				"Categoria duplicada",
			)

			if err == nil {
				t.Error("Se esperaba un error por categoria duplicada")
			}
		})
	}

	listado, err := gestor.ListarCategorias()

	if err != nil {
		t.Fatalf("Error al listar categorias: %v", err)
	}

	if len(listado) != 1 {
		t.Errorf("Se esperaba una categoria, se obtuvieron %d", len(listado))
	}

	if err := gestor.CrearCategoria(
		"Postres",
		"Postres del restaurante",
	); err != nil {
		t.Fatalf("Error al crear nueva categoria: %v", err)
	}

	categoria, err := gestor.ObtenerCategoria(2)

	if err != nil {
		t.Fatalf("Error al obtener segunda categoria: %v", err)
	}

	if categoria.Nombre() != "Postres" {
		t.Error("Los registros duplicados consumieron identificadores")
	}
}

// TestObtenerCategoriaInexistente verifica el manejo
// de identificadores no registrados.
func TestObtenerCategoriaInexistente(t *testing.T) {
	gestor := NewGestorCategorias()

	categoria, err := gestor.ObtenerCategoria(99)

	if err == nil {
		t.Error("Se esperaba un error de categoria inexistente")
	}

	if categoria != nil {
		t.Error("No se debe devolver una categoria inexistente")
	}
}

// TestObtenerCategoriaCopia verifica que el gestor
// devuelve una copia y protege los datos originales.
func TestObtenerCategoriaCopia(t *testing.T) {
	gestor := NewGestorCategorias()

	if err := gestor.CrearCategoria(
		"Entradas",
		"Aperitivos",
	); err != nil {
		t.Fatalf("Error al crear categoria: %v", err)
	}

	copia, err := gestor.ObtenerCategoria(1)

	if err != nil {
		t.Fatalf("Error al obtener categoria: %v", err)
	}

	if err := copia.SetNombre("Nombre modificado"); err != nil {
		t.Fatalf("Error al modificar copia: %v", err)
	}

	if err := copia.SetDescripcion("Descripcion modificada"); err != nil {
		t.Fatalf("Error al modificar copia: %v", err)
	}

	original, err := gestor.ObtenerCategoria(1)

	if err != nil {
		t.Fatalf("Error al obtener categoria original: %v", err)
	}

	if original.Nombre() != "Entradas" {
		t.Error("La modificacion de la copia afecto al nombre original")
	}

	if original.Descripcion() != "Aperitivos" {
		t.Error("La modificacion de la copia afecto a la descripcion original")
	}
}

// TestActualizarCategoria verifica la actualizacion
// de una categoria existente.
func TestActualizarCategoria(t *testing.T) {
	gestor := NewGestorCategorias()

	if err := gestor.CrearCategoria(
		"Entradas",
		"Aperitivos",
	); err != nil {
		t.Fatalf("Error al crear categoria: %v", err)
	}

	if err := gestor.CrearCategoria(
		"Bebidas",
		"Bebidas frias",
	); err != nil {
		t.Fatalf("Error al crear segunda categoria: %v", err)
	}

	err := gestor.ActualizarCategoria(
		1,
		"Entradas calientes",
		"Aperitivos calientes",
	)

	if err != nil {
		t.Fatalf("Error al actualizar categoria: %v", err)
	}

	categoria, err := gestor.ObtenerCategoria(1)

	if err != nil {
		t.Fatalf("Error al obtener categoria: %v", err)
	}

	if categoria.ID() != 1 {
		t.Error("El identificador original fue modificado")
	}

	if categoria.Nombre() != "Entradas calientes" {
		t.Error("El nombre no se actualizo correctamente")
	}

	if categoria.Descripcion() != "Aperitivos calientes" {
		t.Error("La descripcion no se actualizo correctamente")
	}

	listado, err := gestor.ListarCategorias()

	if err != nil {
		t.Fatalf("Error al listar categorias: %v", err)
	}

	if len(listado) != 2 {
		t.Fatalf("Cantidad incorrecta de categorias: %d", len(listado))
	}

	if listado[0] != "ID: 1 | Nombre: Entradas calientes | Descripcion: Aperitivos calientes" {
		t.Error("La actualizacion altero el orden o los datos del listado")
	}
}

// TestActualizarCategoriaMismoNombre verifica que una
// categoria puede conservar su propio nombre.
func TestActualizarCategoriaMismoNombre(t *testing.T) {
	gestor := NewGestorCategorias()

	if err := gestor.CrearCategoria(
		"Bebidas",
		"Bebidas frias",
	); err != nil {
		t.Fatalf("Error al crear categoria: %v", err)
	}

	err := gestor.ActualizarCategoria(
		1,
		"Bebidas",
		"Bebidas frias y calientes",
	)

	if err != nil {
		t.Fatalf("No debe rechazarse el mismo nombre: %v", err)
	}

	categoria, err := gestor.ObtenerCategoria(1)

	if err != nil {
		t.Fatalf("Error al obtener categoria: %v", err)
	}

	if categoria.Nombre() != "Bebidas" ||
		categoria.Descripcion() != "Bebidas frias y calientes" {
		t.Error("La categoria no se actualizo correctamente")
	}
}

// TestActualizarCategoriaInexistente verifica el manejo
// de actualizaciones sobre identificadores inexistentes.
func TestActualizarCategoriaInexistente(t *testing.T) {
	gestor := NewGestorCategorias()

	err := gestor.ActualizarCategoria(
		99,
		"Postres",
		"Postres del restaurante",
	)

	if err == nil {
		t.Error("Se esperaba un error de categoria inexistente")
	}
}

// TestActualizarCategoriaInvalida verifica que las
// actualizaciones fallidas conservan los datos originales.
func TestActualizarCategoriaInvalida(t *testing.T) {
	gestor := NewGestorCategorias()

	if err := gestor.CrearCategoria(
		"Entradas",
		"Aperitivos",
	); err != nil {
		t.Fatalf("Error al crear categoria: %v", err)
	}

	if err := gestor.CrearCategoria(
		"Bebidas",
		"Bebidas frias",
	); err != nil {
		t.Fatalf("Error al crear segunda categoria: %v", err)
	}

	casos := []struct {
		nombrePrueba string
		nombre       string
		descripcion  string
	}{
		{"Nombre vacio", "", "Nueva descripcion"},
		{"Nombre numerico", "12345", "Nueva descripcion"},
		{"Descripcion vacia", "Nuevo nombre", ""},
		{"Nombre duplicado", "Bebidas", "Nueva descripcion"},
		{"Duplicado en mayusculas", "BEBIDAS", "Nueva descripcion"},
		{"Duplicado en minusculas", "bebidas", "Nueva descripcion"},
	}

	for _, caso := range casos {
		t.Run(caso.nombrePrueba, func(t *testing.T) {
			err := gestor.ActualizarCategoria(
				1,
				caso.nombre,
				caso.descripcion,
			)

			if err == nil {
				t.Error("Se esperaba un error de actualizacion")
			}

			categoria, err := gestor.ObtenerCategoria(1)

			if err != nil {
				t.Fatalf("Error al obtener categoria: %v", err)
			}

			if categoria.Nombre() != "Entradas" {
				t.Error("El nombre original fue modificado")
			}

			if categoria.Descripcion() != "Aperitivos" {
				t.Error("La descripcion original fue modificada")
			}

			if categoria.ID() != 1 {
				t.Error("El identificador original fue modificado")
			}
		})
	}
}

// TestListarCategorias verifica el formato y el orden
// de registro de las categorias.
func TestListarCategorias(t *testing.T) {
	gestor := NewGestorCategorias()

	datos := []struct {
		nombre      string
		descripcion string
	}{
		{"Entradas", "Aperitivos"},
		{"Platos fuertes", "Platos principales"},
		{"Bebidas", "Bebidas frias y calientes"},
		{"Postres", "Postres del restaurante"},
	}

	for _, dato := range datos {
		if err := gestor.CrearCategoria(
			dato.nombre,
			dato.descripcion,
		); err != nil {
			t.Fatalf("Error al crear categoria: %v", err)
		}
	}

	listado, err := gestor.ListarCategorias()

	if err != nil {
		t.Fatalf("Error al listar categorias: %v", err)
	}

	esperados := []string{
		"ID: 1 | Nombre: Entradas | Descripcion: Aperitivos",
		"ID: 2 | Nombre: Platos fuertes | Descripcion: Platos principales",
		"ID: 3 | Nombre: Bebidas | Descripcion: Bebidas frias y calientes",
		"ID: 4 | Nombre: Postres | Descripcion: Postres del restaurante",
	}

	if len(listado) != len(esperados) {
		t.Fatalf(
			"Se esperaban %d categorias, se obtuvieron %d",
			len(esperados),
			len(listado),
		)
	}

	for i, esperado := range esperados {
		if listado[i] != esperado {
			t.Errorf(
				"Categoria incorrecta en posicion %d: %s",
				i,
				listado[i],
			)
		}
	}
}

// TestListarCategoriasVacio verifica el manejo
// de un gestor sin categorias registradas.
func TestListarCategoriasVacio(t *testing.T) {
	gestor := NewGestorCategorias()

	listado, err := gestor.ListarCategorias()

	if err == nil {
		t.Error("Se esperaba un error por ausencia de categorias")
	}

	if listado != nil {
		t.Error("El listado debe ser nil cuando no existen categorias")
	}
}
