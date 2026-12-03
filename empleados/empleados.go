
package empleados

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode"
)

// Empleado representa a un trabajador del restaurante.
// Los campos no exportados garantizan la encapsulacion.
type Empleado struct {
	id      int
	nombre  string
	cargo   string
	salario float64
}

// NewEmpleado construye un empleado y valida sus datos.
func NewEmpleado(id int, nombre, cargo string, salario float64) (*Empleado, error) {
	if id <= 0 {
		return nil, errors.New("el ID debe ser positivo")
	}

	empleado := &Empleado{id: id}

	if err := empleado.SetNombre(nombre); err != nil {
		return nil, err
	}

	if err := empleado.SetCargo(cargo); err != nil {
		return nil, err
	}

	if err := empleado.SetSalario(salario); err != nil {
		return nil, err
	}

	return empleado, nil
}

// Los getters utilizan receptores por valor porque
// consultan datos sin modificar el objeto original.

// ID devuelve el identificador del empleado.
func (e Empleado) ID() int {
	return e.id
}

// Nombre devuelve el nombre del empleado.
func (e Empleado) Nombre() string {
	return e.nombre
}

// Cargo devuelve el cargo del empleado.
func (e Empleado) Cargo() string {
	return e.cargo
}

// Salario devuelve el salario del empleado.
func (e Empleado) Salario() float64 {
	return e.salario
}

// SetNombre valida y modifica el nombre del empleado.
// El receptor puntero permite modificar el objeto original.
func (e *Empleado) SetNombre(nombre string) error {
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

	e.nombre = nombre
	return nil
}

// SetCargo valida y modifica el cargo del empleado.
func (e *Empleado) SetCargo(cargo string) error {
	cargo = strings.TrimSpace(cargo)

	if cargo == "" {
		return errors.New("el cargo no puede estar vacio")
	}

	tieneLetras := false

	for _, caracter := range cargo {
		if unicode.IsLetter(caracter) {
			tieneLetras = true
			break
		}
	}

	if !tieneLetras {
		return errors.New("el cargo debe contener letras")
	}

	e.cargo = cargo
	return nil
}

// SetSalario valida y modifica el salario.
// Se rechazan valores negativos, cero y valores no finitos.
func (e *Empleado) SetSalario(salario float64) error {
	if salario <= 0 || math.IsNaN(salario) || math.IsInf(salario, 0) {
		return errors.New("el salario debe ser un numero positivo y finito")
	}

	e.salario = salario
	return nil
}

// GestorEmpleados administra los empleados registrados.
// Se utiliza un map porque cada empleado tiene un ID unico
// y permite realizar busquedas directas.
type GestorEmpleados struct {
	empleados map[int]*Empleado
	siguiente int
}

// NewGestorEmpleados inicializa el gestor de empleados.
func NewGestorEmpleados() *GestorEmpleados {
	return &GestorEmpleados{
		empleados: make(map[int]*Empleado),
		siguiente: 1,
	}
}

// RegistrarEmpleado valida y almacena un nuevo empleado.
func (g *GestorEmpleados) RegistrarEmpleado(nombre, cargo string, salario float64) error {
	empleado, err := NewEmpleado(
		g.siguiente, nombre, cargo, salario,
	)

	if err != nil {
		return err
	}

	// El identificador aumenta solamente si el registro es exitoso.
	g.empleados[empleado.ID()] = empleado
	g.siguiente++

	return nil
}

// ObtenerEmpleado busca un empleado mediante su ID.
func (g *GestorEmpleados) ObtenerEmpleado(id int) (*Empleado, error) {
	empleado, existe := g.empleados[id]

	if !existe {
		return nil, fmt.Errorf(
			"empleado con ID %d no encontrado", id,
		)
	}

	return empleado, nil
}

// ConsultarEmpleado devuelve la informacion de un empleado.
func (g *GestorEmpleados) ConsultarEmpleado(id int) (string, error) {
	empleado, err := g.ObtenerEmpleado(id)

	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"ID: %d | Nombre: %s | Cargo: %s | Salario: $%.2f",
		empleado.ID(),
		empleado.Nombre(),
		empleado.Cargo(),
		empleado.Salario(),
	), nil
}
