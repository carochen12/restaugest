
package pagos

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"restaugest/pedidos"
)

// MetodoPago define el comportamiento comun de los
// diferentes metodos de pago del restaurante.
type MetodoPago interface {
	Nombre() string
	Procesar(monto float64) error
}

// PagoEfectivo implementa MetodoPago para pagos en efectivo.
type PagoEfectivo struct{}

// Nombre devuelve el nombre del metodo de pago.
func (p PagoEfectivo) Nombre() string {
	return "Efectivo"
}

// Procesar simula la recepcion de un pago en efectivo.
func (p PagoEfectivo) Procesar(monto float64) error {
	return validarMonto(monto)
}

// PagoTarjeta implementa MetodoPago para pagos con tarjeta.
type PagoTarjeta struct{}

// Nombre devuelve el nombre del metodo de pago.
func (p PagoTarjeta) Nombre() string {
	return "Tarjeta"
}

// Procesar simula la autorizacion de un pago con tarjeta.
func (p PagoTarjeta) Procesar(monto float64) error {
	return validarMonto(monto)
}

// PagoTransferencia implementa MetodoPago para transferencias.
type PagoTransferencia struct{}

// Nombre devuelve el nombre del metodo de pago.
func (p PagoTransferencia) Nombre() string {
	return "Transferencia"
}

// Procesar simula la validacion de una transferencia.
func (p PagoTransferencia) Procesar(monto float64) error {
	return validarMonto(monto)
}

// Estas declaraciones verifican durante la compilacion
// que los tres tipos implementan la interfaz MetodoPago.
var (
	_ MetodoPago = PagoEfectivo{}
	_ MetodoPago = PagoTarjeta{}
	_ MetodoPago = PagoTransferencia{}
)

// validarMonto evita valores negativos, infinitos o invalidos.
func validarMonto(monto float64) error {
	if monto <= 0 || math.IsNaN(monto) || math.IsInf(monto, 0) {
		return errors.New("el monto debe ser positivo y finito")
	}

	return nil
}

// seleccionarMetodo convierte el texto recibido en una
// implementacion concreta de la interfaz MetodoPago.
func seleccionarMetodo(metodo string) (MetodoPago, error) {
	switch strings.ToLower(strings.TrimSpace(metodo)) {
	case "efectivo":
		return PagoEfectivo{}, nil
	case "tarjeta":
		return PagoTarjeta{}, nil
	case "transferencia":
		return PagoTransferencia{}, nil
	default:
		return nil, errors.New("metodo de pago no valido")
	}
}

// Pago representa una transaccion registrada en el restaurante.
// Sus campos no exportados protegen los datos de la transaccion.
type Pago struct {
	id       int
	pedidoID int
	monto    float64
	metodo   string
	fecha    time.Time
}

// NewPago construye un pago y valida sus datos.
func NewPago(id, pedidoID int, monto float64, metodo string) (*Pago, error) {
	if id <= 0 {
		return nil, errors.New("el ID del pago debe ser positivo")
	}

	if pedidoID <= 0 {
		return nil, errors.New("el ID del pedido debe ser positivo")
	}

	if err := validarMonto(monto); err != nil {
		return nil, err
	}

	formaPago, err := seleccionarMetodo(metodo)

	if err != nil {
		return nil, err
	}

	return &Pago{
		id:       id,
		pedidoID: pedidoID,
		monto:    monto,
		metodo:   formaPago.Nombre(),
		fecha:    time.Now(),
	}, nil
}

// ID devuelve el identificador del pago.
func (p Pago) ID() int {
	return p.id
}

// PedidoID devuelve el identificador del pedido asociado.
func (p Pago) PedidoID() int {
	return p.pedidoID
}

// Monto devuelve el importe pagado.
func (p Pago) Monto() float64 {
	return p.monto
}

// Metodo devuelve el metodo utilizado.
func (p Pago) Metodo() string {
	return p.metodo
}

// Fecha devuelve la fecha de registro del pago.
func (p Pago) Fecha() time.Time {
	return p.fecha
}

// GestorPagos administra los pagos del restaurante.
// El map facilita la busqueda por ID del pago.
// El segundo map evita cobrar dos veces el mismo pedido.
// El slice conserva el orden de registro.
type GestorPagos struct {
	pagos          map[int]*Pago
	pagosPorPedido map[int]int
	orden          []int
	siguiente      int
	pedidos        *pedidos.GestorPedidos
}

// NewGestorPagos inicializa las estructuras de datos
// y comparte el gestor de pedidos existente.
func NewGestorPagos(gestorPedidos *pedidos.GestorPedidos) *GestorPagos {
	return &GestorPagos{
		pagos:          make(map[int]*Pago),
		pagosPorPedido: make(map[int]int),
		orden:          make([]int, 0),
		siguiente:      1,
		pedidos:        gestorPedidos,
	}
}

// RegistrarPago valida el pedido, el monto y el metodo.
// Utiliza la interfaz MetodoPago para procesar diferentes
// formas de pago mediante una misma operacion.
func (g *GestorPagos) RegistrarPago(pedidoID int, monto float64, metodo string) error {
	if g.pedidos == nil {
		return errors.New("el gestor de pedidos no esta disponible")
	}

	if err := validarMonto(monto); err != nil {
		return err
	}

	pedido, err := g.pedidos.ObtenerPedido(pedidoID)

	if err != nil {
		return err
	}

	// Se impide registrar dos pagos para un mismo pedido.
	if _, existe := g.pagosPorPedido[pedidoID]; existe {
		return errors.New("el pedido ya tiene un pago registrado")
	}

	// Se rechazan montos con fracciones inferiores a un centavo.
	montoRedondeado := math.Round(monto*100) / 100

	if math.Abs(monto-montoRedondeado) > 0.0000001 {
		return errors.New("el monto debe tener como maximo dos decimales")
	}

	// Se comparan los importes redondeados a centavos
	// para reducir problemas de precision de float64.
	if math.Round(monto*100) != math.Round(pedido.Total()*100) {
		return errors.New("el monto debe coincidir con el total del pedido")
	}

	formaPago, err := seleccionarMetodo(metodo)

	if err != nil {
		return err
	}

	pago, err := NewPago(
		g.siguiente,
		pedidoID,
		montoRedondeado,
		formaPago.Nombre(),
	)

	if err != nil {
		return err
	}

	// POLIMORFISMO:
	// La misma llamada funciona con efectivo, tarjeta
	// o transferencia sin cambiar la logica del gestor.
	if err := formaPago.Procesar(montoRedondeado); err != nil {
		return err
	}

	g.pagos[pago.ID()] = pago
	g.pagosPorPedido[pedidoID] = pago.ID()
	g.orden = append(g.orden, pago.ID())
	g.siguiente++

	return nil
}

// ObtenerPago busca un pago mediante su identificador.
func (g *GestorPagos) ObtenerPago(id int) (*Pago, error) {
	pago, existe := g.pagos[id]

	if !existe {
		return nil, fmt.Errorf("pago con ID %d no encontrado", id)
	}

	// Se devuelve una copia para proteger el registro original.
	copia := *pago

	return &copia, nil
}

// ConsultarPago devuelve la informacion de un pago.
func (g *GestorPagos) ConsultarPago(id int) (string, error) {
	pago, err := g.ObtenerPago(id)

	if err != nil {
		return "", err
	}

	datos := fmt.Sprintf(
		"ID: %d | Pedido: %d | Monto: $%.2f | Metodo: %s",
		pago.ID(),
		pago.PedidoID(),
		pago.Monto(),
		pago.Metodo(),
	)

	return datos, nil
}

// PedidoPagado comprueba si un pedido tiene un pago registrado.
func (g *GestorPagos) PedidoPagado(pedidoID int) bool {
	_, existe := g.pagosPorPedido[pedidoID]

	return existe
}

// ListarPagos devuelve los pagos en orden de registro.
func (g *GestorPagos) ListarPagos() ([]string, error) {
	if len(g.orden) == 0 {
		return nil, errors.New("no hay pagos registrados")
	}

	listado := make([]string, 0, len(g.orden))

	for _, id := range g.orden {
		datos, err := g.ConsultarPago(id)

		if err != nil {
			return nil, err
		}

		listado = append(listado, datos)
	}

	return listado, nil
}

// ObtenerPagos devuelve una copia de los pagos registrados.
// Permite que reportes consulte los datos sin modificarlos.
func (g *GestorPagos) ObtenerPagos() []Pago {
	listado := make([]Pago, 0, len(g.orden))

	for _, id := range g.orden {
		listado = append(listado, *g.pagos[id])
	}

	return listado
}

// TotalRecaudado calcula la suma de los pagos registrados.
func (g *GestorPagos) TotalRecaudado() float64 {
	total := 0.0

	for _, id := range g.orden {
		total += g.pagos[id].Monto()
	}

	return math.Round(total*100) / 100
}
