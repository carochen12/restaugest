
package clientes

import (
	"errors"
	"fmt"
	"strings"
)

// Cliente representa a una persona registrada en el restaurante.
// Sus campos son privados para proteger la información.
type Cliente struct {
	id       int
	nombre   string
	telefono string
	correo   string
}

// NewCliente crea un cliente y valida sus datos.
func NewCliente(id int, nombre, telefono, correo string) (*Cliente, error) {
	nombre = strings.TrimSpace(nombre)
	telefono = strings.TrimSpace(telefono)
	correo = strings.TrimSpace(correo)

	if id <= 0 {
		return nil, errors.New("el ID debe ser positivo")
	}
	if nombre == "" {
		return nil, errors.New("el nombre no puede estar vacio")
	}
	if telefono == "" {
		return nil, errors.New("el telefono no puede estar vacio")
	}
	if !strings.Contains(correo, "@") {
		return nil, errors.New("el correo no es valido")
	}

	return &Cliente{
		id:       id,
		nombre:   nombre,
		telefono: telefono,
		correo:   correo,
	}, nil
}

// ID devuelve el identificador del cliente.
func (c *Cliente) ID() int {
	return c.id
}

// Nombre devuelve el nombre del cliente.
func (c *Cliente) Nombre() string {
	return c.nombre
}

// Telefono devuelve el telefono del cliente.
func (c *Cliente) Telefono() string {
	return c.telefono
}

// Correo devuelve el correo del cliente.
func (c *Cliente) Correo() string {
	return c.correo
}

// SetNombre modifica el nombre si es valido.
// Se utiliza un receptor puntero porque modifica el cliente.
func (c *Cliente) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return errors.New("el nombre no puede estar vacio")
	}
	c.nombre = nombre
	return nil
}

// SetTelefono modifica el telefono del cliente.
func (c *Cliente) SetTelefono(telefono string) error {
	telefono = strings.TrimSpace(telefono)
	if telefono == "" {
		return errors.New("el telefono no puede estar vacio")
	}
	c.telefono = telefono
	return nil
}

// SetCorreo modifica el correo si tiene un formato basico valido.
func (c *Cliente) SetCorreo(correo string) error {
	correo = strings.TrimSpace(correo)
	if !strings.Contains(correo, "@") {
		return errors.New("el correo no es valido")
	}
	c.correo = correo
	return nil
}

// GestorClientes administra los clientes mediante un map.
// El ID es la clave para realizar busquedas directas.
type GestorClientes struct {
	clientes  map[int]*Cliente
	siguiente int
}

// NewGestorClientes inicializa el almacenamiento de clientes.
func NewGestorClientes() *GestorClientes {
	return &GestorClientes{
		clientes:  make(map[int]*Cliente),
		siguiente: 1,
	}
}

// RegistrarCliente registra un cliente y devuelve su ID.
// Conserva el nombre y parametros definidos en el AA1.
func (g *GestorClientes) RegistrarCliente(nombre string, telefono string, correo string) error {
	cliente, err := NewCliente(g.siguiente, nombre, telefono, correo)
	if err != nil {
		return err
	}

	g.clientes[cliente.ID()] = cliente
	g.siguiente++
	return nil
}

// ConsultarCliente busca un cliente por su identificador.
func (g *GestorClientes) ConsultarCliente(id int) (string, error) {
	cliente, existe := g.clientes[id]
	if !existe {
		return "", fmt.Errorf("cliente con ID %d no encontrado", id)
	}

	return fmt.Sprintf(
		"ID: %d | Nombre: %s | Telefono: %s | Correo: %s",
		cliente.ID(),
		cliente.Nombre(),
		cliente.Telefono(),
		cliente.Correo(),
	), nil
}

// ObtenerCliente devuelve el cliente para utilizar sus metodos.
func (g *GestorClientes) ObtenerCliente(id int) (*Cliente, error) {
	cliente, existe := g.clientes[id]
	if !existe {
		return nil, fmt.Errorf("cliente con ID %d no encontrado", id)
	}
	return cliente, nil
}
