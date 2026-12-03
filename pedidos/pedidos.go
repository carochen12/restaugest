
package pedidos

import (
	"errors"
	"fmt"
	"math"
	"time"

	"restaugest/clientes"
	"restaugest/inventario"
	"restaugest/productos"
)

// Pedido representa una solicitud de compra de un cliente.
// Sus campos no exportados protegen la informacion registrada.
type Pedido struct {
	id             int
	clienteID      int
	productoID     int
	cantidad       int
	precioUnitario float64
	total          float64
	fecha          time.Time
}

// NewPedido construye un pedido y valida sus datos.
func NewPedido(id, clienteID, productoID, cantidad int, precioUnitario float64) (*Pedido, error) {
	if id <= 0 {
		return nil, errors.New("el ID del pedido debe ser positivo")
	}

	if clienteID <= 0 {
		return nil, errors.New("el ID del cliente debe ser positivo")
	}

	if productoID <= 0 {
		return nil, errors.New("el ID del producto debe ser positivo")
	}

	if cantidad <= 0 {
		return nil, errors.New("la cantidad del pedido debe ser positiva")
	}

	if precioUnitario <= 0 || math.IsNaN(precioUnitario) || math.IsInf(precioUnitario, 0) {
		return nil, errors.New("el precio unitario debe ser positivo y finito")
	}

	total := math.Round(float64(cantidad)*precioUnitario*100) / 100

	if math.IsInf(total, 0) || math.IsNaN(total) {
		return nil, errors.New("el total del pedido no es valido")
	}

	return &Pedido{
		id:             id,
		clienteID:      clienteID,
		productoID:     productoID,
		cantidad:       cantidad,
		precioUnitario: precioUnitario,
		total:          total,
		fecha:          time.Now(),
	}, nil
}

// ID devuelve el identificador del pedido.
func (p Pedido) ID() int {
	return p.id
}

// ClienteID devuelve el identificador del cliente.
func (p Pedido) ClienteID() int {
	return p.clienteID
}

// ProductoID devuelve el identificador del producto.
func (p Pedido) ProductoID() int {
	return p.productoID
}

// Cantidad devuelve la cantidad solicitada.
func (p Pedido) Cantidad() int {
	return p.cantidad
}

// PrecioUnitario devuelve el precio registrado al crear el pedido.
func (p Pedido) PrecioUnitario() float64 {
	return p.precioUnitario
}

// Total devuelve el importe total del pedido.
func (p Pedido) Total() float64 {
	return p.total
}

// Fecha devuelve la fecha de creacion del pedido.
func (p Pedido) Fecha() time.Time {
	return p.fecha
}

// GestorPedidos administra los pedidos del restaurante.
// Comparte los gestores de clientes, productos e inventario
// para mantener la integridad de las operaciones.
type GestorPedidos struct {
	pedidos    map[int]*Pedido
	orden      []int
	siguiente  int
	clientes   *clientes.GestorClientes
	productos  *productos.GestorProductos
	inventario *inventario.GestorInventario
}

// NewGestorPedidos inicializa el gestor de pedidos.
func NewGestorPedidos(
	gestorClientes *clientes.GestorClientes,
	gestorProductos *productos.GestorProductos,
	gestorInventario *inventario.GestorInventario,
) *GestorPedidos {
	return &GestorPedidos{
		pedidos:    make(map[int]*Pedido),
		orden:      make([]int, 0),
		siguiente:  1,
		clientes:   gestorClientes,
		productos:  gestorProductos,
		inventario: gestorInventario,
	}
}

// CrearPedido valida, registra y descuenta el stock solicitado.
func (g *GestorPedidos) CrearPedido(clienteID, productoID, cantidad int) error {
	if g.clientes == nil || g.productos == nil || g.inventario == nil {
		return errors.New("los gestores necesarios no estan disponibles")
	}

	if cantidad <= 0 {
		return errors.New("la cantidad del pedido debe ser positiva")
	}

	// Se comprueba que el cliente exista.
	if _, err := g.clientes.ObtenerCliente(clienteID); err != nil {
		return err
	}

	// Se obtiene el precio actual del producto.
	producto, err := g.productos.ObtenerProducto(productoID)

	if err != nil {
		return err
	}

	// Se verifica la disponibilidad del inventario.
	stock, err := g.inventario.ConsultarStock(productoID)

	if err != nil {
		return err
	}

	if cantidad > stock {
		return errors.New("stock insuficiente para crear el pedido")
	}

	pedido, err := NewPedido(
		g.siguiente,
		clienteID,
		productoID,
		cantidad,
		producto.Precio(),
	)

	if err != nil {
		return err
	}

	// El inventario solo se modifica despues de validar
	// todos los datos del pedido.
	if err := g.inventario.DisminuirStock(productoID, cantidad); err != nil {
		return err
	}

	g.pedidos[pedido.ID()] = pedido
	g.orden = append(g.orden, pedido.ID())
	g.siguiente++

	return nil
}

// ObtenerPedido busca un pedido mediante su ID.
func (g *GestorPedidos) ObtenerPedido(id int) (*Pedido, error) {
	pedido, existe := g.pedidos[id]

	if !existe {
		return nil, fmt.Errorf("pedido con ID %d no encontrado", id)
	}

	// Se devuelve una copia para proteger el registro original.
	copia := *pedido

	return &copia, nil
}

// ConsultarPedido devuelve la informacion de un pedido.
func (g *GestorPedidos) ConsultarPedido(id int) (string, error) {
	pedido, err := g.ObtenerPedido(id)

	if err != nil {
		return "", err
	}

	cliente, err := g.clientes.ObtenerCliente(pedido.ClienteID())

	if err != nil {
		return "", err
	}

	producto, err := g.productos.ObtenerProducto(pedido.ProductoID())

	if err != nil {
		return "", err
	}

	datos := fmt.Sprintf(
		"ID: %d | Cliente: %s | Producto: %s | Cantidad: %d | Precio unitario: $%.2f | Total: $%.2f",
		pedido.ID(),
		cliente.Nombre(),
		producto.Nombre(),
		pedido.Cantidad(),
		pedido.PrecioUnitario(),
		pedido.Total(),
	)

	return datos, nil
}

// ListarPedidos devuelve los pedidos en orden de registro.
func (g *GestorPedidos) ListarPedidos() ([]string, error) {
	if len(g.orden) == 0 {
		return nil, errors.New("no hay pedidos registrados")
	}

	listado := make([]string, 0, len(g.orden))

	for _, id := range g.orden {
		datos, err := g.ConsultarPedido(id)

		if err != nil {
			return nil, err
		}

		listado = append(listado, datos)
	}

	return listado, nil
}
