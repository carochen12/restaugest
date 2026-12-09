package clientes

import (
	"strings"
	"testing"
)

// TestNewClienteValido verifica la creacion de un cliente
// y el funcionamiento de sus metodos getters.
func TestNewClienteValido(t *testing.T) {
	cliente, err := NewCliente(
		1,
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if cliente.ID() != 1 {
		t.Errorf("ID esperado: 1, obtenido: %d", cliente.ID())
	}

	if cliente.Nombre() != "Ana Perez" {
		t.Errorf("Nombre incorrecto: %s", cliente.Nombre())
	}

	if cliente.Telefono() != "0991234567" {
		t.Errorf("Telefono incorrecto: %s", cliente.Telefono())
	}

	if cliente.Correo() != "ana@example.com" {
		t.Errorf("Correo incorrecto: %s", cliente.Correo())
	}
}

// TestNewClienteInvalido verifica diferentes datos incorrectos
// mediante pruebas basadas en tablas.
func TestNewClienteInvalido(t *testing.T) {
	casos := []struct {
		nombrePrueba string
		id           int
		nombre       string
		telefono     string
		correo       string
	}{
		{
			"ID cero",
			0, "Ana Perez", "0991234567", "ana@example.com",
		},
		{
			"ID negativo",
			-1, "Ana Perez", "0991234567", "ana@example.com",
		},
		{
			"Nombre vacio",
			1, "", "0991234567", "ana@example.com",
		},
		{
			"Nombre numerico",
			1, "12345", "0991234567", "ana@example.com",
		},
		{
			"Nombre sin letras",
			1, "---", "0991234567", "ana@example.com",
		},
		{
			"Telefono corto",
			1, "Ana Perez", "123", "ana@example.com",
		},
		{
			"Telefono demasiado largo",
			1, "Ana Perez", "1234567890123456", "ana@example.com",
		},
		{
			"Telefono con letras",
			1, "Ana Perez", "099ABC4567", "ana@example.com",
		},
		{
			"Correo invalido",
			1, "Ana Perez", "0991234567", "correo-invalido",
		},
		{
			"Correo vacio",
			1, "Ana Perez", "0991234567", "",
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombrePrueba, func(t *testing.T) {
			cliente, err := NewCliente(
				caso.id,
				caso.nombre,
				caso.telefono,
				caso.correo,
			)

			if err == nil {
				t.Error("Se esperaba un error de validacion")
			}

			if cliente != nil {
				t.Error("No se debe crear un cliente invalido")
			}
		})
	}
}

// TestClienteSettersValidos comprueba que los setters
// modifican correctamente los atributos encapsulados.
func TestClienteSettersValidos(t *testing.T) {
	cliente, err := NewCliente(
		1,
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	if err != nil {
		t.Fatalf("Error al crear cliente: %v", err)
	}

	if err := cliente.SetNombre("Ana Lopez"); err != nil {
		t.Fatalf("Error al modificar nombre: %v", err)
	}

	if err := cliente.SetTelefono("0987654321"); err != nil {
		t.Fatalf("Error al modificar telefono: %v", err)
	}

	if err := cliente.SetCorreo("ana.lopez@example.com"); err != nil {
		t.Fatalf("Error al modificar correo: %v", err)
	}

	if cliente.Nombre() != "Ana Lopez" {
		t.Error("El nombre no se actualizo correctamente")
	}

	if cliente.Telefono() != "0987654321" {
		t.Error("El telefono no se actualizo correctamente")
	}

	if cliente.Correo() != "ana.lopez@example.com" {
		t.Error("El correo no se actualizo correctamente")
	}
}

// TestClienteSettersInvalidos verifica que los datos
// originales se conservan cuando una modificacion falla.
func TestClienteSettersInvalidos(t *testing.T) {
	cliente, err := NewCliente(
		1,
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	if err != nil {
		t.Fatalf("Error al crear cliente: %v", err)
	}

	if err := cliente.SetNombre("12345"); err == nil {
		t.Error("Se esperaba un error en el nombre")
	}

	if err := cliente.SetTelefono("123"); err == nil {
		t.Error("Se esperaba un error en el telefono")
	}

	if err := cliente.SetCorreo("correo-invalido"); err == nil {
		t.Error("Se esperaba un error en el correo")
	}

	if cliente.Nombre() != "Ana Perez" {
		t.Error("El nombre original fue modificado")
	}

	if cliente.Telefono() != "0991234567" {
		t.Error("El telefono original fue modificado")
	}

	if cliente.Correo() != "ana@example.com" {
		t.Error("El correo original fue modificado")
	}
}

// TestClienteEliminarEspacios verifica la normalizacion
// de los datos ingresados por el usuario.
func TestClienteEliminarEspacios(t *testing.T) {
	cliente, err := NewCliente(
		1,
		"  Ana Perez  ",
		" 0991234567 ",
		" ana@example.com ",
	)

	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}

	if cliente.Nombre() != "Ana Perez" {
		t.Error("No se eliminaron los espacios del nombre")
	}

	if cliente.Telefono() != "0991234567" {
		t.Error("No se eliminaron los espacios del telefono")
	}

	if cliente.Correo() != "ana@example.com" {
		t.Error("No se eliminaron los espacios del correo")
	}
}

// TestRegistrarCliente verifica el almacenamiento
// y la asignacion consecutiva de identificadores.
func TestRegistrarCliente(t *testing.T) {
	gestor := NewGestorClientes()

	err := gestor.RegistrarCliente(
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	if err != nil {
		t.Fatalf("Error al registrar primer cliente: %v", err)
	}

	err = gestor.RegistrarCliente(
		"Carlos Lopez",
		"0987654321",
		"carlos@example.com",
	)

	if err != nil {
		t.Fatalf("Error al registrar segundo cliente: %v", err)
	}

	cliente1, err := gestor.ObtenerCliente(1)

	if err != nil {
		t.Fatalf("Error al obtener primer cliente: %v", err)
	}

	cliente2, err := gestor.ObtenerCliente(2)

	if err != nil {
		t.Fatalf("Error al obtener segundo cliente: %v", err)
	}

	if cliente1.ID() != 1 || cliente1.Nombre() != "Ana Perez" {
		t.Error("Los datos del primer cliente son incorrectos")
	}

	if cliente2.ID() != 2 || cliente2.Nombre() != "Carlos Lopez" {
		t.Error("Los datos del segundo cliente son incorrectos")
	}
}

// TestRegistrarClienteInvalido verifica que un registro
// fallido no almacena datos ni consume un identificador.
func TestRegistrarClienteInvalido(t *testing.T) {
	gestor := NewGestorClientes()

	err := gestor.RegistrarCliente(
		"12345",
		"123",
		"correo-invalido",
	)

	if err == nil {
		t.Error("Se esperaba un error de validacion")
	}

	if _, err := gestor.ObtenerCliente(1); err == nil {
		t.Error("El cliente invalido no debe estar registrado")
	}

	err = gestor.RegistrarCliente(
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	if err != nil {
		t.Fatalf("Error al registrar cliente valido: %v", err)
	}

	cliente, err := gestor.ObtenerCliente(1)

	if err != nil {
		t.Fatalf("El primer ID debe seguir disponible: %v", err)
	}

	if cliente.ID() != 1 {
		t.Error("El registro fallido consumio un identificador")
	}
}

// TestObtenerClienteInexistente verifica el manejo
// de identificadores que no estan registrados.
func TestObtenerClienteInexistente(t *testing.T) {
	gestor := NewGestorClientes()

	cliente, err := gestor.ObtenerCliente(99)

	if err == nil {
		t.Error("Se esperaba un error de cliente inexistente")
	}

	if cliente != nil {
		t.Error("No se debe devolver un cliente inexistente")
	}
}

// TestConsultarCliente verifica el formato de la
// informacion devuelta por el gestor de clientes.
func TestConsultarCliente(t *testing.T) {
	gestor := NewGestorClientes()

	err := gestor.RegistrarCliente(
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	if err != nil {
		t.Fatalf("Error al registrar cliente: %v", err)
	}

	resultado, err := gestor.ConsultarCliente(1)

	if err != nil {
		t.Fatalf("Error al consultar cliente: %v", err)
	}

	datosEsperados := []string{
		"ID: 1",
		"Nombre: Ana Perez",
		"Telefono: 0991234567",
		"Correo: ana@example.com",
	}

	for _, dato := range datosEsperados {
		if !strings.Contains(resultado, dato) {
			t.Errorf("No se encontro el dato esperado: %s", dato)
		}
	}
}

// TestConsultarClienteInexistente verifica que una
// consulta incorrecta devuelve un error.
func TestConsultarClienteInexistente(t *testing.T) {
	gestor := NewGestorClientes()

	resultado, err := gestor.ConsultarCliente(99)

	if err == nil {
		t.Error("Se esperaba un error de cliente inexistente")
	}

	if resultado != "" {
		t.Error("La consulta fallida debe devolver un texto vacio")
	}
}
