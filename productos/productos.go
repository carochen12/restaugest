
package productos

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode"

	"restaugest/categorias"
)

// Producto representa un producto del restaurante.
// Los campos no exportados permiten controlar sus modificaciones.
type Producto struct {
	id          int
	nombre      string
	precio      float64
	categoriaID int
}

// NewProducto construye un producto y valida sus datos.
func NewProducto(id int, nombre string, precio float64, categoriaID int) (*Producto, error) {
	if id <= 0 {
		return nil, errors.New("el ID debe ser positivo")
	}

	producto := &Producto{id: id}

	if err := producto.SetNombre(nombre); err != nil {
		return nil, err
	}

	if err := producto.SetPrecio(precio); err != nil {
		return nil, err
	}

	if err := producto.SetCategoriaID(categoriaID); err != nil {
		return nil, err
	}

	return producto, nil
}

// Los getters utilizan receptores por valor porque
// consultan informacion sin modificar el objeto original.

// ID devuelve el identificador del producto.
func (p Producto) ID() int {
	return p.id
}

// Nombre devuelve el nombre del producto.
func (p Producto) Nombre() string {
	return p.nombre
}

// Precio devuelve el precio del producto.
func (p Producto) Precio() float64 {
	return p.precio
}

// CategoriaID devuelve el identificador de la categoria.
func (p Producto) CategoriaID() int {
	return p.categoriaID
}

// SetNombre valida y modifica el nombre del producto.
// El receptor puntero permite modificar el objeto original.
func (p *Producto) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)

	if nombre == "" {
		return errors.New("el nombre del producto no puede estar vacio")
	}

	tieneLetras := false

	for _, caracter := range nombre {
		if unicode.IsLetter(caracter) {
			tieneLetras = true
		}
	}

	if !tieneLetras {
		return errors.New("el nombre del producto debe contener letras")
	}

	p.nombre = nombre
	return nil
}

// SetPrecio valida y modifica el precio del producto.
func (p *Producto) SetPrecio(precio float64) error {
	if precio <= 0 || math.IsNaN(precio) || math.IsInf(precio, 0) {
		return errors.New("el precio debe ser un numero positivo y finito")
	}

	p.precio = precio
	return nil
}

// SetCategoriaID valida y modifica el identificador de la categoria.
func (p *Producto) SetCategoriaID(categoriaID int) error {
	if categoriaID <= 0 {
		return errors.New("el ID de la categoria debe ser positivo")
	}

	p.categoriaID = categoriaID
	return nil
}

// GestorProductos administra los productos registrados.
// El map permite buscar productos por ID.
// El slice conserva el orden de registro.
// El gestor de categorias permite comprobar que las categorias existan.
type GestorProductos struct {
	productos  map[int]*Producto
	orden      []int
	siguiente  int
	categorias *categorias.GestorCategorias
}

// NewGestorProductos inicializa el gestor de productos.
func NewGestorProductos(gestorCategorias *categorias.GestorCategorias) *GestorProductos {
	return &GestorProductos{
		productos:  make(map[int]*Producto),
		orden:      make([]int, 0),
		siguiente:  1,
		categorias: gestorCategorias,
	}
}

// AgregarProducto valida y almacena un nuevo producto.
func (g *GestorProductos) AgregarProducto(nombre string, precio float64, categoriaID int) error {
	producto, err := NewProducto(
		g.siguiente, nombre, precio, categoriaID,
	)

	if err != nil {
		return err
	}

	// Se verifica la existencia de la categoria antes
	// de almacenar el producto.
	if g.categorias == nil {
		return errors.New("el gestor de categorias no esta disponible")
	}

	if _, err := g.categorias.ObtenerCategoria(categoriaID); err != nil {
		return err
	}

	// Se evita registrar productos con nombres duplicados.
	for _, existente := range g.productos {
		if strings.EqualFold(existente.Nombre(), producto.Nombre()) {
			return errors.New("el producto ya existe")
		}
	}

	g.productos[producto.ID()] = producto
	g.orden = append(g.orden, producto.ID())
	g.siguiente++

	return nil
}

// ObtenerProducto busca un producto mediante su ID.
func (g *GestorProductos) ObtenerProducto(id int) (*Producto, error) {
	producto, existe := g.productos[id]

	if !existe {
		return nil, fmt.Errorf(
			"producto con ID %d no encontrado", id,
		)
	}

	// Se devuelve una copia para proteger los datos
	// administrados por el gestor.
	copia := *producto
	return &copia, nil
}

// ActualizarProducto valida y modifica un producto existente.
func (g *GestorProductos) ActualizarProducto(id int, nombre string, precio float64, categoriaID int) error {
	producto, existe := g.productos[id]

	if !existe {
		return fmt.Errorf("producto con ID %d no encontrado", id)
	}

	// Se valida una copia antes de modificar el producto original.
	copia := *producto

	if err := copia.SetNombre(nombre); err != nil {
		return err
	}

	if err := copia.SetPrecio(precio); err != nil {
		return err
	}

	if err := copia.SetCategoriaID(categoriaID); err != nil {
		return err
	}

	if g.categorias == nil {
		return errors.New("el gestor de categorias no esta disponible")
	}

	if _, err := g.categorias.ObtenerCategoria(categoriaID); err != nil {
		return err
	}

	for otroID, existente := range g.productos {
		if otroID != id &&
			strings.EqualFold(existente.Nombre(), copia.Nombre()) {
			return errors.New("el producto ya existe")
		}
	}

	*producto = copia

	return nil
}

// ListarProductos devuelve los productos en orden de registro.
func (g *GestorProductos) ListarProductos() ([]string, error) {
	if len(g.orden) == 0 {
		return nil, errors.New("no hay productos registrados")
	}

	if g.categorias == nil {
		return nil, errors.New("el gestor de categorias no esta disponible")
	}

	listado := make([]string, 0, len(g.orden))

	for _, id := range g.orden {
		producto := g.productos[id]

		categoria, err := g.categorias.ObtenerCategoria(
			producto.CategoriaID(),
		)

		if err != nil {
			return nil, err
		}

		datos := fmt.Sprintf(
			"ID: %d | Nombre: %s | Precio: $%.2f | Categoria: %s",
			producto.ID(),
			producto.Nombre(),
			producto.Precio(),
			categoria.Nombre(),
		)

		listado = append(listado, datos)
	}

	return listado, nil
}
