
package empleados

import (
	"math"
	"strings"
	"testing"
)

// TestNewEmpleadoValido verifica el constructor
// y el funcionamiento de los getters.
func TestNewEmpleadoValido(t *testing.T) {
	empleado, err := NewEmpleado(
		1,
		"Juan Martinez",
		"Chef",
		850,
	)

	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}

	if empleado.ID() != 1 {
		t.Errorf("ID incorrecto: %d", empleado.ID())
	}

	if empleado.Nombre() != "Juan Martinez" {
		t.Errorf("Nombre incorrecto: %s", empleado.Nombre())
	}

	if empleado.Cargo() != "Chef" {
		t.Errorf("Cargo incorrecto: %s", empleado.Cargo())
	}

	if empleado.Salario() != 850 {
		t.Errorf("Salario incorrecto: %.2f", empleado.Salario())
	}
}

// TestNewEmpleadoInvalido verifica diferentes escenarios
// de validacion mediante pruebas basadas en tablas.
func TestNewEmpleadoInvalido(t *testing.T) {
	casos := []struct {
		nombrePrueba string
		id           int
		nombre       string
		cargo        string
		salario      float64
	}{
		{
			"ID cero",
			0, "Juan Martinez", "Chef", 850,
		},
		{
			"ID negativo",
			-1, "Juan Martinez", "Chef", 850,
		},
		{
			"Nombre vacio",
			1, "", "Chef", 850,
		},
		{
			"Nombre numerico",
			1, "12345", "Chef", 850,
		},
		{
			"Nombre sin letras",
			1, "---", "Chef", 850,
		},
		{
			"Cargo vacio",
			1, "Juan Martinez", "", 850,
		},
		{
			"Cargo numerico",
			1, "Juan Martinez", "12345", 850,
		},
		{
			"Cargo sin letras",
			1, "Juan Martinez", "---", 850,
		},
		{
			"Salario negativo",
			1, "Juan Martinez", "Chef", -850,
		},
		{
			"Salario cero",
			1, "Juan Martinez", "Chef", 0,
		},
		{
			"Salario NaN",
			1, "Juan Martinez", "Chef", math.NaN(),
		},
		{
			"Salario infinito positivo",
			1, "Juan Martinez", "Chef", math.Inf(1),
		},
		{
			"Salario infinito negativo",
			1, "Juan Martinez", "Chef", math.Inf(-1),
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombrePrueba, func(t *testing.T) {
			empleado, err := NewEmpleado(
				caso.id,
				caso.nombre,
				caso.cargo,
				caso.salario,
			)

			if err == nil {
				t.Error("Se esperaba un error de validacion")
			}

			if empleado != nil {
				t.Error("No se debe crear un empleado invalido")
			}
		})
	}
}

// TestEmpleadoSettersValidos verifica la modificacion
// de los atributos encapsulados.
func TestEmpleadoSettersValidos(t *testing.T) {
	empleado, err := NewEmpleado(
		1,
		"Juan Martinez",
		"Chef",
		850,
	)

	if err != nil {
		t.Fatalf("Error al crear empleado: %v", err)
	}

	if err := empleado.SetNombre("Juan Lopez"); err != nil {
		t.Fatalf("Error al modificar nombre: %v", err)
	}

	if err := empleado.SetCargo("Chef Ejecutivo"); err != nil {
		t.Fatalf("Error al modificar cargo: %v", err)
	}

	if err := empleado.SetSalario(1200); err != nil {
		t.Fatalf("Error al modificar salario: %v", err)
	}

	if empleado.Nombre() != "Juan Lopez" {
		t.Error("El nombre no se actualizo correctamente")
	}

	if empleado.Cargo() != "Chef Ejecutivo" {
		t.Error("El cargo no se actualizo correctamente")
	}

	if empleado.Salario() != 1200 {
		t.Error("El salario no se actualizo correctamente")
	}

	if empleado.ID() != 1 {
		t.Error("El identificador original fue modificado")
	}
}

// TestEmpleadoSettersInvalidos verifica que los datos
// originales se conservan cuando una modificacion falla.
func TestEmpleadoSettersInvalidos(t *testing.T) {
	empleado, err := NewEmpleado(
		1,
		"Juan Martinez",
		"Chef",
		850,
	)

	if err != nil {
		t.Fatalf("Error al crear empleado: %v", err)
	}

	if err := empleado.SetNombre("12345"); err == nil {
		t.Error("Se esperaba un error en el nombre")
	}

	if err := empleado.SetCargo(""); err == nil {
		t.Error("Se esperaba un error en el cargo")
	}

	if err := empleado.SetSalario(-500); err == nil {
		t.Error("Se esperaba un error en el salario")
	}

	if empleado.Nombre() != "Juan Martinez" {
		t.Error("El nombre original fue modificado")
	}

	if empleado.Cargo() != "Chef" {
		t.Error("El cargo original fue modificado")
	}

	if empleado.Salario() != 850 {
		t.Error("El salario original fue modificado")
	}
}

// TestEmpleadoEliminarEspacios verifica la normalizacion
// del nombre y cargo ingresados.
func TestEmpleadoEliminarEspacios(t *testing.T) {
	empleado, err := NewEmpleado(
		1,
		"  Juan Martinez  ",
		"  Chef  ",
		850,
	)

	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}

	if empleado.Nombre() != "Juan Martinez" {
		t.Error("No se eliminaron los espacios del nombre")
	}

	if empleado.Cargo() != "Chef" {
		t.Error("No se eliminaron los espacios del cargo")
	}
}

// TestEmpleadoSalariosInvalidos verifica el rechazo
// de salarios negativos, cero y valores no finitos.
func TestEmpleadoSalariosInvalidos(t *testing.T) {
	empleado, err := NewEmpleado(
		1,
		"Juan Martinez",
		"Chef",
		850,
	)

	if err != nil {
		t.Fatalf("Error al crear empleado: %v", err)
	}

	casos := []struct {
		nombre  string
		salario float64
	}{
		{"Negativo", -500},
		{"Cero", 0},
		{"NaN", math.NaN()},
		{"Infinito positivo", math.Inf(1)},
		{"Infinito negativo", math.Inf(-1)},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			if err := empleado.SetSalario(caso.salario); err == nil {
				t.Error("Se esperaba un error de salario invalido")
			}

			if empleado.Salario() != 850 {
				t.Error("El salario original debe conservarse")
			}
		})
	}
}

// TestEmpleadoSalarioDecimal comprueba que el sistema
// admite salarios positivos con valores decimales.
func TestEmpleadoSalarioDecimal(t *testing.T) {
	empleado, err := NewEmpleado(
		1,
		"Laura Gomez",
		"Mesera",
		550.50,
	)

	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}

	if empleado.Salario() != 550.50 {
		t.Errorf("Salario incorrecto: %.2f", empleado.Salario())
	}
}

// TestRegistrarEmpleado verifica el almacenamiento
// y la asignacion consecutiva de identificadores.
func TestRegistrarEmpleado(t *testing.T) {
	gestor := NewGestorEmpleados()

	err := gestor.RegistrarEmpleado(
		"Juan Martinez",
		"Chef",
		850,
	)

	if err != nil {
		t.Fatalf("Error al registrar primer empleado: %v", err)
	}

	err = gestor.RegistrarEmpleado(
		"Laura Gomez",
		"Mesera",
		550,
	)

	if err != nil {
		t.Fatalf("Error al registrar segundo empleado: %v", err)
	}

	empleado1, err := gestor.ObtenerEmpleado(1)

	if err != nil {
		t.Fatalf("Error al obtener primer empleado: %v", err)
	}

	empleado2, err := gestor.ObtenerEmpleado(2)

	if err != nil {
		t.Fatalf("Error al obtener segundo empleado: %v", err)
	}

	if empleado1.ID() != 1 ||
		empleado1.Nombre() != "Juan Martinez" ||
		empleado1.Cargo() != "Chef" ||
		empleado1.Salario() != 850 {
		t.Error("Los datos del primer empleado son incorrectos")
	}

	if empleado2.ID() != 2 ||
		empleado2.Nombre() != "Laura Gomez" ||
		empleado2.Cargo() != "Mesera" ||
		empleado2.Salario() != 550 {
		t.Error("Los datos del segundo empleado son incorrectos")
	}
}

// TestRegistrarEmpleadoInvalido verifica que un registro
// fallido no almacena datos ni consume un identificador.
func TestRegistrarEmpleadoInvalido(t *testing.T) {
	gestor := NewGestorEmpleados()

	err := gestor.RegistrarEmpleado(
		"Pedro Garcia",
		"Cocinero",
		-500,
	)

	if err == nil {
		t.Error("Se esperaba un error de validacion")
	}

	if _, err := gestor.ObtenerEmpleado(1); err == nil {
		t.Error("El empleado invalido no debe estar registrado")
	}

	err = gestor.RegistrarEmpleado(
		"Juan Martinez",
		"Chef",
		850,
	)

	if err != nil {
		t.Fatalf("Error al registrar empleado valido: %v", err)
	}

	empleado, err := gestor.ObtenerEmpleado(1)

	if err != nil {
		t.Fatalf("El primer ID debe seguir disponible: %v", err)
	}

	if empleado.ID() != 1 {
		t.Error("El registro fallido consumio un identificador")
	}
}

// TestObtenerEmpleadoInexistente verifica el manejo
// de identificadores que no estan registrados.
func TestObtenerEmpleadoInexistente(t *testing.T) {
	gestor := NewGestorEmpleados()

	empleado, err := gestor.ObtenerEmpleado(99)

	if err == nil {
		t.Error("Se esperaba un error de empleado inexistente")
	}

	if empleado != nil {
		t.Error("No se debe devolver un empleado inexistente")
	}
}

// TestConsultarEmpleado verifica el formato de la
// informacion devuelta por el gestor.
func TestConsultarEmpleado(t *testing.T) {
	gestor := NewGestorEmpleados()

	err := gestor.RegistrarEmpleado(
		"Juan Martinez",
		"Chef",
		850,
	)

	if err != nil {
		t.Fatalf("Error al registrar empleado: %v", err)
	}

	resultado, err := gestor.ConsultarEmpleado(1)

	if err != nil {
		t.Fatalf("Error al consultar empleado: %v", err)
	}

	datosEsperados := []string{
		"ID: 1",
		"Nombre: Juan Martinez",
		"Cargo: Chef",
		"Salario: $850.00",
	}

	for _, dato := range datosEsperados {
		if !strings.Contains(resultado, dato) {
			t.Errorf("No se encontro el dato esperado: %s", dato)
		}
	}
}

// TestConsultarEmpleadoInexistente verifica que una
// consulta incorrecta devuelve un error.
func TestConsultarEmpleadoInexistente(t *testing.T) {
	gestor := NewGestorEmpleados()

	resultado, err := gestor.ConsultarEmpleado(99)

	if err == nil {
		t.Error("Se esperaba un error de empleado inexistente")
	}

	if resultado != "" {
		t.Error("La consulta fallida debe devolver un texto vacio")
	}
}
