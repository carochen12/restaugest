
package inventario

import (
	"errors"
	"fmt"

	"restaugest/productos"
)

// Existencia representa el stock disponible de un producto.
// Sus campos no exportados protegen los datos del inventario.
type Existencia struct {
	productoID int
	cantidad   int
}

// NewExistencia construye una existencia y valida sus datos.
func NewExistencia(productoID, cantidad int) (*Existencia, error) {
	if productoID <= 0 {
		return nil, errors.New("el ID del producto debe ser positivo")
	}

	existencia := &Existencia{productoID: productoID}

	if err := existencia.SetCantidad(cantidad); err != nil {
		return nil, err
	}

	return existencia, nil
}

// ProductoID devuelve el identificador del producto.
func (e Existencia) ProductoID() int {
	return e.productoID
}

// Cantidad devuelve el stock disponible.
func (e Existencia) Cantidad() int {
	return e.cantidad
}

// SetCantidad valida y modifica la cantidad disponible.
// El receptor puntero permite modificar el objeto original.
func (e *Existencia) SetCantidad(cantidad int) error {
	if cantidad < 0 {
		return errors.New("el stock no puede ser negativo")
	}

	e.cantidad = cantidad
	return nil
}

// GestorInventario administra las existencias del restaurante.
// El map facilita la busqueda por ID del producto.
// El slice conserva el orden de registro.
type GestorInventario struct {
	existencias map[int]*Existencia
	orden       []int
	productos   *productos.GestorProductos
}

// NewGestorInventario inicializa el gestor de inventario.
func NewGestorInventario(gestorProductos *productos.GestorProductos) *GestorInventario {
	return &GestorInventario{
		existencias: make(map[int]*Existencia),
		orden:       make([]int, 0),
		productos:   gestorProductos,
	}
}

// RegistrarStock registra las existencias iniciales de un producto.
func (g *GestorInventario) RegistrarStock(productoID, cantidad int) error {
	if g.productos == nil {
		return errors.New("el gestor de productos no esta disponible")
	}

	// Se verifica que el producto exista antes de registrar su stock.
	if _, err := g.productos.ObtenerProducto(productoID); err != nil {
		return err
	}

	if _, existe := g.existencias[productoID]; existe {
		return errors.New("el producto ya tiene stock registrado")
	}

	existencia, err := NewExistencia(productoID, cantidad)

	if err != nil {
		return err
	}

	g.existencias[productoID] = existencia
	g.orden = append(g.orden, productoID)

	return nil
}

// ConsultarStock devuelve la cantidad disponible de un producto.
func (g *GestorInventario) ConsultarStock(productoID int) (int, error) {
	existencia, existe := g.existencias[productoID]

	if !existe {
		return 0, fmt.Errorf(
			"stock del producto con ID %d no encontrado",
			productoID,
		)
	}

	return existencia.Cantidad(), nil
}

// ActualizarStock reemplaza la cantidad disponible de un producto.
func (g *GestorInventario) ActualizarStock(productoID, cantidad int) error {
	existencia, existe := g.existencias[productoID]

	if !existe {
		return fmt.Errorf(
			"stock del producto con ID %d no encontrado",
			productoID,
		)
	}

	return existencia.SetCantidad(cantidad)
}

// AumentarStock registra una entrada de productos.
func (g *GestorInventario) AumentarStock(productoID, cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad de entrada debe ser positiva")
	}

	stock, err := g.ConsultarStock(productoID)

	if err != nil {
		return err
	}

	// Se evita superar el valor maximo permitido para un int.
	maxInt := int(^uint(0) >> 1)

	if cantidad > maxInt-stock {
		return errors.New("la cantidad supera el limite del inventario")
	}

	return g.ActualizarStock(productoID, stock+cantidad)
}

// DisminuirStock registra una salida de productos.
func (g *GestorInventario) DisminuirStock(productoID, cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad de salida debe ser positiva")
	}

	stock, err := g.ConsultarStock(productoID)

	if err != nil {
		return err
	}

	// Se verifica el stock antes de realizar la operacion
	// para evitar existencias negativas.
	if cantidad > stock {
		return errors.New("stock insuficiente")
	}

	return g.ActualizarStock(productoID, stock-cantidad)
}

// ListarInventario devuelve las existencias en orden de registro.
func (g *GestorInventario) ListarInventario() ([]string, error) {
	if len(g.orden) == 0 {
		return nil, errors.New("no hay existencias registradas")
	}

	if g.productos == nil {
		return nil, errors.New("el gestor de productos no esta disponible")
	}

	listado := make([]string, 0, len(g.orden))

	for _, id := range g.orden {
		existencia := g.existencias[id]

		producto, err := g.productos.ObtenerProducto(id)

		if err != nil {
			return nil, err
		}

		datos := fmt.Sprintf(
			"ID: %d | Producto: %s | Stock: %d unidades",
			existencia.ProductoID(),
			producto.Nombre(),
			existencia.Cantidad(),
		)

		listado = append(listado, datos)
	}

	return listado, nil
}
