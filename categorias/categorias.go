
package categorias

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// Categoria representa una clasificacion de productos.
// Los campos no exportados permiten controlar sus modificaciones.
type Categoria struct {
	id          int
	nombre      string
	descripcion string
}

// NewCategoria construye una categoria y valida sus datos.
func NewCategoria(id int, nombre, descripcion string) (*Categoria, error) {
	if id <= 0 {
		return nil, errors.New("el ID debe ser positivo")
	}

	categoria := &Categoria{id: id}

	if err := categoria.SetNombre(nombre); err != nil {
		return nil, err
	}

	if err := categoria.SetDescripcion(descripcion); err != nil {
		return nil, err
	}

	return categoria, nil
}

// Los getters utilizan receptores por valor porque
// consultan informacion sin modificar el objeto original.

// ID devuelve el identificador de la categoria.
func (c Categoria) ID() int {
	return c.id
}

// Nombre devuelve el nombre de la categoria.
func (c Categoria) Nombre() string {
	return c.nombre
}

// Descripcion devuelve la descripcion de la categoria.
func (c Categoria) Descripcion() string {
	return c.descripcion
}

// SetNombre valida y modifica el nombre de la categoria.
// El receptor puntero permite modificar el objeto original.
func (c *Categoria) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)

	if nombre == "" {
		return errors.New("el nombre de la categoria no puede estar vacio")
	}

	tieneLetras := false

	for _, caracter := range nombre {
		if unicode.IsLetter(caracter) {
			tieneLetras = true
		}
	}

	if !tieneLetras {
		return errors.New("el nombre de la categoria debe contener letras")
	}

	c.nombre = nombre
	return nil
}

// SetDescripcion valida y modifica la descripcion.
func (c *Categoria) SetDescripcion(descripcion string) error {
	descripcion = strings.TrimSpace(descripcion)

	if descripcion == "" {
		return errors.New("la descripcion no puede estar vacia")
	}

	c.descripcion = descripcion
	return nil
}

// GestorCategorias administra las categorias del restaurante.
// El map permite buscar categorias directamente por ID.
// El slice conserva el orden en que fueron registradas.
type GestorCategorias struct {
	categorias map[int]*Categoria
	orden      []int
	siguiente  int
}

// NewGestorCategorias inicializa el gestor de categorias.
func NewGestorCategorias() *GestorCategorias {
	return &GestorCategorias{
		categorias: make(map[int]*Categoria),
		orden:      make([]int, 0),
		siguiente:  1,
	}
}

// CrearCategoria valida y almacena una nueva categoria.
func (g *GestorCategorias) CrearCategoria(nombre, descripcion string) error {
	categoria, err := NewCategoria(
		g.siguiente, nombre, descripcion,
	)

	if err != nil {
		return err
	}

	// Se evita registrar categorias con nombres duplicados,
	// independientemente del uso de mayusculas o minusculas.
	for _, existente := range g.categorias {
		if strings.EqualFold(existente.Nombre(), categoria.Nombre()) {
			return errors.New("la categoria ya existe")
		}
	}

	g.categorias[categoria.ID()] = categoria

	// El slice conserva el orden de registro porque
	// los maps de Go no garantizan un orden de recorrido.
	g.orden = append(g.orden, categoria.ID())

	g.siguiente++

	return nil
}

// ObtenerCategoria busca una categoria mediante su ID.
func (g *GestorCategorias) ObtenerCategoria(id int) (*Categoria, error) {
	categoria, existe := g.categorias[id]

	if !existe {
		return nil, fmt.Errorf(
			"categoria con ID %d no encontrada", id,
		)
	}

	// Se devuelve una copia para evitar cambios directos
	// que puedan generar nombres duplicados en el gestor.
	copia := *categoria
	return &copia, nil
}

// ActualizarCategoria valida y actualiza una categoria existente.
func (g *GestorCategorias) ActualizarCategoria(id int, nombre, descripcion string) error {
	categoria, existe := g.categorias[id]

	if !existe {
		return fmt.Errorf("categoria con ID %d no encontrada", id)
	}

	// Se valida una copia antes de modificar los datos originales.
	copia := *categoria

	if err := copia.SetNombre(nombre); err != nil {
		return err
	}

	if err := copia.SetDescripcion(descripcion); err != nil {
		return err
	}

	for otroID, existente := range g.categorias {
		if otroID != id &&
			strings.EqualFold(existente.Nombre(), copia.Nombre()) {
			return errors.New("la categoria ya existe")
		}
	}

	*categoria = copia

	return nil
}

// ListarCategorias devuelve las categorias en orden de registro.
func (g *GestorCategorias) ListarCategorias() ([]string, error) {
	if len(g.orden) == 0 {
		return nil, errors.New("no hay categorias registradas")
	}

	listado := make([]string, 0, len(g.orden))

	for _, id := range g.orden {
		categoria := g.categorias[id]

		datos := fmt.Sprintf(
			"ID: %d | Nombre: %s | Descripcion: %s",
			categoria.ID(),
			categoria.Nombre(),
			categoria.Descripcion(),
		)

		listado = append(listado, datos)
	}

	return listado, nil
}
