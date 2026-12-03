
package clientes

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"unicode"
)

// Cliente representa a un cliente del restaurante.
// Los campos no exportados permiten controlar el acceso a los datos.
type Cliente struct {
	id       int
	nombre   string
	telefono string
	correo   string
}

// NewCliente construye un cliente y valida sus datos.
func NewCliente(id int, nombre, telefono, correo string) (*Cliente, error) {
	if id <= 0 {
		return nil, errors.New("el ID debe ser positivo")
	}

	cliente := &Cliente{id: id}

	if err := cliente.SetNombre(nombre); err != nil {
		return nil, err
	}

	if err := cliente.SetTelefono(telefono); err != nil {
		return nil, err
	}

	if err := cliente.SetCorreo(correo); err != nil {
		return nil, err
	}

	return cliente, nil
}

// Los getters utilizan receptores por valor porque
// consultan informacion sin modificar el objeto original.

// ID devuelve el identificador del cliente.
func (c Cliente) ID() int {
	return c.id
}

// Nombre devuelve el nombre del cliente.
func (c Cliente) Nombre() string {
	return c.nombre
}

// Telefono devuelve el telefono del cliente.
func (c Cliente) Telefono() string {
	return c.telefono
}

// Correo devuelve el correo electronico del cliente.
func (c Cliente) Correo() string {
	return c.correo
}

// SetNombre valida y modifica el nombre.
// Se utiliza un receptor puntero para modificar el objeto original.
func (c *Cliente) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)

	if nombre == "" {
		return errors.New("el nombre no puede estar vacio")
	}

	tieneLetras := false

	for _, caracter := range nombre {
		if unicode.IsLetter(caracter) {
			tieneLetras = true
		} else if !unicode.IsSpace(caracter) &&
			caracter != '-' && caracter != '\'' {
			return errors.New("el nombre contiene caracteres invalidos")
		}
	}

	if !tieneLetras {
		return errors.New("el nombre debe contener letras")
	}

	c.nombre = nombre
	return nil
}

// SetTelefono valida y modifica el numero telefonico.
func (c *Cliente) SetTelefono(telefono string) error {
	telefono = strings.TrimSpace(telefono)

	if len(telefono) < 7 || len(telefono) > 15 {
		return errors.New("el telefono debe tener entre 7 y 15 digitos")
	}

	for _, caracter := range telefono {
		if caracter < '0' || caracter > '9' {
			return errors.New("el telefono solo debe contener numeros")
		}
	}

	c.telefono = telefono
	return nil
}

// SetCorreo valida y modifica el correo electronico.
func (c *Cliente) SetCorreo(correo string) error {
	correo = strings.TrimSpace(correo)

	direccion, err := mail.ParseAddress(correo)

	if err != nil || direccion.Address != correo {
		return errors.New("el correo electronico no es valido")
	}

	c.correo = correo
	return nil
}

// GestorClientes administra los clientes registrados.
// Se utiliza un map porque cada cliente tiene un ID unico
// y permite realizar busquedas directas por identificador.
type GestorClientes struct {
	clientes  map[int]*Cliente
	siguiente int
}

// NewGestorClientes inicializa el gestor de clientes.
func NewGestorClientes() *GestorClientes {
	return &GestorClientes{
		clientes:  make(map[int]*Cliente),
		siguiente: 1,
	}
}

// RegistrarCliente valida y almacena un nuevo cliente.
func (g *GestorClientes) RegistrarCliente(nombre, telefono, correo string) error {
	cliente, err := NewCliente(
		g.siguiente, nombre, telefono, correo,
	)

	if err != nil {
		return err
	}

	// El ID aumenta solamente cuando el registro es exitoso.
	g.clientes[cliente.ID()] = cliente
	g.siguiente++

	return nil
}

// ObtenerCliente busca un cliente mediante su ID.
func (g *GestorClientes) ObtenerCliente(id int) (*Cliente, error) {
	cliente, existe := g.clientes[id]

	if !existe {
		return nil, fmt.Errorf(
			"cliente con ID %d no encontrado", id,
		)
	}

	return cliente, nil
}

// ConsultarCliente devuelve la informacion de un cliente.
func (g *GestorClientes) ConsultarCliente(id int) (string, error) {
	cliente, err := g.ObtenerCliente(id)

	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"ID: %d | Nombre: %s | Telefono: %s | Correo: %s",
		cliente.ID(),
		cliente.Nombre(),
		cliente.Telefono(),
		cliente.Correo(),
	), nil
}
