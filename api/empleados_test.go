package api

import (
	"fmt"
	"net/http"
	"testing"
)

// registrarEmpleadoPrueba registra un empleado mediante HTTP
// y verifica la respuesta exitosa.
func registrarEmpleadoPrueba(
	t *testing.T,
	servidor *Servidor,
	nombre string,
	cargo string,
	salario float64,
) {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/empleados",
		SolicitudEmpleado{
			Nombre:  nombre,
			Cargo:   cargo,
			Salario: salario,
		},
	)

	verificarEstado(
		t,
		respuesta,
		http.StatusCreated,
	)

	var datos map[string]string

	decodificarRespuesta(
		t,
		respuesta,
		&datos,
	)

	if datos["mensaje"] != "Empleado registrado correctamente" {
		t.Errorf(
			"Mensaje incorrecto: %s",
			datos["mensaje"],
		)
	}
}

// consultarEmpleadoPrueba consulta un empleado mediante HTTP
// y devuelve los datos de la respuesta JSON.
func consultarEmpleadoPrueba(
	t *testing.T,
	servidor *Servidor,
	id int,
) RespuestaEmpleado {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		fmt.Sprintf("/empleados/%d", id),
		nil,
	)

	verificarEstado(
		t,
		respuesta,
		http.StatusOK,
	)

	var empleado RespuestaEmpleado

	decodificarRespuesta(
		t,
		respuesta,
		&empleado,
	)

	return empleado
}

// verificarDatosEmpleado comprueba todos los campos
// de la respuesta JSON.
func verificarDatosEmpleado(
	t *testing.T,
	empleado RespuestaEmpleado,
	id int,
	nombre string,
	cargo string,
	salario float64,
) {
	t.Helper()

	if empleado.ID != id {
		t.Errorf(
			"ID esperado: %d. Obtenido: %d",
			id,
			empleado.ID,
		)
	}

	if empleado.Nombre != nombre {
		t.Errorf(
			"Nombre esperado: %s. Obtenido: %s",
			nombre,
			empleado.Nombre,
		)
	}

	if empleado.Cargo != cargo {
		t.Errorf(
			"Cargo esperado: %s. Obtenido: %s",
			cargo,
			empleado.Cargo,
		)
	}

	if empleado.Salario != salario {
		t.Errorf(
			"Salario esperado: %.2f. Obtenido: %.2f",
			salario,
			empleado.Salario,
		)
	}
}

// TestHTTPRegistrarEmpleado verifica el registro exitoso.
func TestHTTPRegistrarEmpleado(t *testing.T) {
	servidor := NewServidor()

	registrarEmpleadoPrueba(
		t,
		servidor,
		"Juan Martinez",
		"Chef",
		850,
	)
}

// TestHTTPConsultarEmpleado verifica la consulta exitosa.
func TestHTTPConsultarEmpleado(t *testing.T) {
	servidor := NewServidor()

	registrarEmpleadoPrueba(
		t,
		servidor,
		"Juan Martinez",
		"Chef",
		850,
	)

	empleado := consultarEmpleadoPrueba(
		t,
		servidor,
		1,
	)

	verificarDatosEmpleado(
		t,
		empleado,
		1,
		"Juan Martinez",
		"Chef",
		850,
	)
}

// TestHTTPRegistrarEmpleadosConsecutivos verifica
// la asignacion consecutiva de identificadores.
func TestHTTPRegistrarEmpleadosConsecutivos(t *testing.T) {
	servidor := NewServidor()

	casos := []SolicitudEmpleado{
		{
			Nombre:  "Juan Martinez",
			Cargo:   "Chef",
			Salario: 850,
		},
		{
			Nombre:  "Laura Gomez",
			Cargo:   "Mesera",
			Salario: 550,
		},
		{
			Nombre:  "Pedro Garcia",
			Cargo:   "Cocinero",
			Salario: 650,
		},
	}

	for _, caso := range casos {
		registrarEmpleadoPrueba(
			t,
			servidor,
			caso.Nombre,
			caso.Cargo,
			caso.Salario,
		)
	}

	for i, caso := range casos {
		empleado := consultarEmpleadoPrueba(
			t,
			servidor,
			i+1,
		)

		verificarDatosEmpleado(
			t,
			empleado,
			i+1,
			caso.Nombre,
			caso.Cargo,
			caso.Salario,
		)
	}
}

// TestHTTPRegistrarEmpleadoNombreInvalido verifica
// el rechazo de nombres incorrectos.
func TestHTTPRegistrarEmpleadoNombreInvalido(t *testing.T) {
	casos := []struct {
		nombre string
		valor  string
	}{
		{"Nombre vacio", ""},
		{"Solo espacios", "   "},
		{"Solo numeros", "12345"},
		{"Nombre con numeros", "Juan123"},
		{"Caracteres especiales", "Juan@Martinez"},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitud(
				t,
				servidor,
				http.MethodPost,
				"/empleados",
				SolicitudEmpleado{
					Nombre:  caso.valor,
					Cargo:   "Chef",
					Salario: 850,
				},
			)

			verificarEstado(
				t,
				respuesta,
				http.StatusBadRequest,
			)

			var datos RespuestaError

			decodificarRespuesta(
				t,
				respuesta,
				&datos,
			)

			if datos.Error == "" {
				t.Error("Debe devolverse un mensaje de error")
			}
		})
	}
}

// TestHTTPRegistrarEmpleadoCargoInvalido verifica
// el rechazo de cargos incorrectos.
func TestHTTPRegistrarEmpleadoCargoInvalido(t *testing.T) {
	casos := []struct {
		nombre string
		valor  string
	}{
		{"Cargo vacio", ""},
		{"Solo espacios", "   "},
		{"Solo numeros", "12345"},
		{"Solo simbolos", "@#$%"},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitud(
				t,
				servidor,
				http.MethodPost,
				"/empleados",
				SolicitudEmpleado{
					Nombre:  "Juan Martinez",
					Cargo:   caso.valor,
					Salario: 850,
				},
			)

			verificarEstado(
				t,
				respuesta,
				http.StatusBadRequest,
			)

			var datos RespuestaError

			decodificarRespuesta(
				t,
				respuesta,
				&datos,
			)

			if datos.Error == "" {
				t.Error("Debe devolverse un mensaje de error")
			}
		})
	}
}

// TestHTTPRegistrarEmpleadoSalarioInvalido verifica
// el rechazo de salarios no positivos.
func TestHTTPRegistrarEmpleadoSalarioInvalido(t *testing.T) {
	casos := []struct {
		nombre string
		valor  float64
	}{
		{"Salario cero", 0},
		{"Salario negativo", -500},
		{"Salario decimal negativo", -0.01},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitud(
				t,
				servidor,
				http.MethodPost,
				"/empleados",
				SolicitudEmpleado{
					Nombre:  "Juan Martinez",
					Cargo:   "Chef",
					Salario: caso.valor,
				},
			)

			verificarEstado(
				t,
				respuesta,
				http.StatusBadRequest,
			)

			var datos RespuestaError

			decodificarRespuesta(
				t,
				respuesta,
				&datos,
			)

			if datos.Error == "" {
				t.Error("Debe devolverse un mensaje de error")
			}
		})
	}
}

// TestHTTPRegistrarEmpleadoSalarioDecimal verifica
// el almacenamiento de salarios con decimales.
func TestHTTPRegistrarEmpleadoSalarioDecimal(t *testing.T) {
	servidor := NewServidor()

	registrarEmpleadoPrueba(
		t,
		servidor,
		"Laura Gomez",
		"Mesera",
		550.75,
	)

	empleado := consultarEmpleadoPrueba(
		t,
		servidor,
		1,
	)

	verificarDatosEmpleado(
		t,
		empleado,
		1,
		"Laura Gomez",
		"Mesera",
		550.75,
	)
}

// TestHTTPRegistrarEmpleadoJSONMalformado verifica
// el rechazo de contenido JSON incorrecto.
func TestHTTPRegistrarEmpleadoJSONMalformado(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{
			"Objeto incompleto",
			`{"nombre":"Juan Martinez"`,
		},
		{
			"Texto sin formato JSON",
			`datos incorrectos`,
		},
		{
			"Coma incorrecta",
			`{"nombre":"Juan Martinez",}`,
		},
		{
			"Valor incompleto",
			`{"salario":}`,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/empleados",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Los datos JSON del empleado no son validos",
			)
		})
	}
}

// TestHTTPRegistrarEmpleadoCuerpoVacio verifica
// el rechazo de solicitudes sin contenido.
func TestHTTPRegistrarEmpleadoCuerpoVacio(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPost,
		"/empleados",
		"",
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"Los datos JSON del empleado no son validos",
	)
}

// TestHTTPRegistrarEmpleadoObjetoVacio verifica
// el rechazo de objetos sin campos obligatorios.
func TestHTTPRegistrarEmpleadoObjetoVacio(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPost,
		"/empleados",
		`{}`,
	)

	verificarEstado(
		t,
		respuesta,
		http.StatusBadRequest,
	)

	var datos RespuestaError

	decodificarRespuesta(
		t,
		respuesta,
		&datos,
	)

	if datos.Error == "" {
		t.Error("Debe devolverse un mensaje de error")
	}
}

// TestHTTPRegistrarEmpleadoJSONNulo verifica
// el rechazo de un valor JSON null.
func TestHTTPRegistrarEmpleadoJSONNulo(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPost,
		"/empleados",
		`null`,
	)

	verificarEstado(
		t,
		respuesta,
		http.StatusBadRequest,
	)

	var datos RespuestaError

	decodificarRespuesta(
		t,
		respuesta,
		&datos,
	)

	if datos.Error == "" {
		t.Error("Debe devolverse un mensaje de error")
	}
}

// TestHTTPRegistrarEmpleadoCamposDesconocidos verifica
// el funcionamiento de DisallowUnknownFields.
func TestHTTPRegistrarEmpleadoCamposDesconocidos(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/empleados",
		map[string]any{
			"nombre": "Juan Martinez",
			"cargo":  "Chef",
			"salario": 850,
			"edad":   30,
		},
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"Los datos JSON del empleado no son validos",
	)
}

// TestHTTPRegistrarEmpleadoTiposIncorrectos verifica
// el rechazo de tipos JSON incompatibles.
func TestHTTPRegistrarEmpleadoTiposIncorrectos(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{
			"Nombre numerico",
			`{"nombre":123,"cargo":"Chef","salario":850}`,
		},
		{
			"Cargo numerico",
			`{"nombre":"Juan Martinez","cargo":123,"salario":850}`,
		},
		{
			"Salario como cadena",
			`{"nombre":"Juan Martinez","cargo":"Chef","salario":"850"}`,
		},
		{
			"Salario booleano",
			`{"nombre":"Juan Martinez","cargo":"Chef","salario":true}`,
		},
		{
			"Salario como arreglo",
			`{"nombre":"Juan Martinez","cargo":"Chef","salario":[850]}`,
		},
		{
			"Arreglo en lugar de objeto",
			`[]`,
		},
		{
			"Cadena en lugar de objeto",
			`"Juan Martinez"`,
		},
		{
			"Salario fuera de rango",
			`{"nombre":"Juan Martinez","cargo":"Chef","salario":1e309}`,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/empleados",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Los datos JSON del empleado no son validos",
			)
		})
	}
}

// TestHTTPRegistrarEmpleadoCamposFaltantes verifica
// el rechazo de solicitudes incompletas.
func TestHTTPRegistrarEmpleadoCamposFaltantes(t *testing.T) {
	casos := []struct {
		nombre string
		datos  map[string]any
	}{
		{
			"Sin nombre",
			map[string]any{
				"cargo":   "Chef",
				"salario": 850,
			},
		},
		{
			"Sin cargo",
			map[string]any{
				"nombre":  "Juan Martinez",
				"salario": 850,
			},
		},
		{
			"Sin salario",
			map[string]any{
				"nombre": "Juan Martinez",
				"cargo":  "Chef",
			},
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitud(
				t,
				servidor,
				http.MethodPost,
				"/empleados",
				caso.datos,
			)

			verificarEstado(
				t,
				respuesta,
				http.StatusBadRequest,
			)

			var datos RespuestaError

			decodificarRespuesta(
				t,
				respuesta,
				&datos,
			)

			if datos.Error == "" {
				t.Error("Debe devolverse un mensaje de error")
			}
		})
	}
}

// TestHTTPConsultarEmpleadoInexistente verifica
// el codigo HTTP 404 para empleados no registrados.
func TestHTTPConsultarEmpleadoInexistente(t *testing.T) {
	servidor := NewServidor()

	registrarEmpleadoPrueba(
		t,
		servidor,
		"Juan Martinez",
		"Chef",
		850,
	)

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/empleados/99",
		nil,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusNotFound,
		"empleado con ID 99 no encontrado",
	)
}

// TestHTTPConsultarEmpleadoIDInvalido verifica
// el rechazo de identificadores incorrectos.
func TestHTTPConsultarEmpleadoIDInvalido(t *testing.T) {
	servidor := NewServidor()

	casos := []struct {
		nombre string
		id     string
	}{
		{"Identificador alfabetico", "abc"},
		{"Identificador cero", "0"},
		{"Identificador negativo", "-1"},
		{"Identificador decimal", "1.5"},
		{"Identificador alfanumerico", "1abc"},
		{"Identificador fuera de rango", "999999999999999999999999999999"},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			respuesta := ejecutarSolicitud(
				t,
				servidor,
				http.MethodGet,
				"/empleados/"+caso.id,
				nil,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"El identificador del empleado no es valido",
			)
		})
	}
}

// TestHTTPConsultarEmpleadoSinRegistros verifica
// la consulta cuando el gestor esta vacio.
func TestHTTPConsultarEmpleadoSinRegistros(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/empleados/1",
		nil,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusNotFound,
		"empleado con ID 1 no encontrado",
	)
}

// TestHTTPEmpleadoRespuestaJSON verifica
// la estructura de la respuesta GET.
func TestHTTPEmpleadoRespuestaJSON(t *testing.T) {
	servidor := NewServidor()

	registrarEmpleadoPrueba(
		t,
		servidor,
		"Juan Martinez",
		"Chef",
		850,
	)

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/empleados/1",
		nil,
	)

	verificarEstado(
		t,
		respuesta,
		http.StatusOK,
	)

	var datos map[string]any

	decodificarRespuesta(
		t,
		respuesta,
		&datos,
	)

	if len(datos) != 4 {
		t.Errorf(
			"Se esperaban 4 campos JSON. Obtenidos: %d",
			len(datos),
		)
	}

	if datos["id"] != float64(1) {
		t.Error("Identificador JSON incorrecto")
	}

	if datos["nombre"] != "Juan Martinez" {
		t.Error("Nombre JSON incorrecto")
	}

	if datos["cargo"] != "Chef" {
		t.Error("Cargo JSON incorrecto")
	}

	if datos["salario"] != float64(850) {
		t.Error("Salario JSON incorrecto")
	}
}

// TestHTTPEmpleadoMensajeRegistro verifica
// la estructura de la respuesta POST.
func TestHTTPEmpleadoMensajeRegistro(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/empleados",
		SolicitudEmpleado{
			Nombre:  "Juan Martinez",
			Cargo:   "Chef",
			Salario: 850,
		},
	)

	verificarEstado(
		t,
		respuesta,
		http.StatusCreated,
	)

	var datos map[string]string

	decodificarRespuesta(
		t,
		respuesta,
		&datos,
	)

	if len(datos) != 1 {
		t.Error("La respuesta debe contener un solo campo")
	}

	if datos["mensaje"] != "Empleado registrado correctamente" {
		t.Error("Mensaje de registro incorrecto")
	}
}

// TestHTTPEmpleadoCaracteresUnicode verifica
// el registro de nombres y cargos con caracteres Unicode.
func TestHTTPEmpleadoCaracteresUnicode(t *testing.T) {
	servidor := NewServidor()

	registrarEmpleadoPrueba(
		t,
		servidor,
		"María José Pérez",
		"Jefa de cocina",
		950,
	)

	empleado := consultarEmpleadoPrueba(
		t,
		servidor,
		1,
	)

	verificarDatosEmpleado(
		t,
		empleado,
		1,
		"María José Pérez",
		"Jefa de cocina",
		950,
	)
}

// TestHTTPEmpleadoNormalizacion verifica la eliminacion
// de espacios externos del nombre y cargo.
func TestHTTPEmpleadoNormalizacion(t *testing.T) {
	servidor := NewServidor()

	registrarEmpleadoPrueba(
		t,
		servidor,
		"  Juan Martinez  ",
		"  Chef  ",
		850,
	)

	empleado := consultarEmpleadoPrueba(
		t,
		servidor,
		1,
	)

	verificarDatosEmpleado(
		t,
		empleado,
		1,
		"Juan Martinez",
		"Chef",
		850,
	)
}

// TestHTTPEmpleadoIntegridad verifica que las solicitudes
// invalidas no modifiquen registros ni consuman IDs.
func TestHTTPEmpleadoIntegridad(t *testing.T) {
	servidor := NewServidor()

	registrarEmpleadoPrueba(
		t,
		servidor,
		"Juan Martinez",
		"Chef",
		850,
	)

	// Intento de registro con salario negativo.
	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/empleados",
		SolicitudEmpleado{
			Nombre:  "Pedro Garcia",
			Cargo:   "Cocinero",
			Salario: -500,
		},
	)

	verificarEstado(
		t,
		respuesta,
		http.StatusBadRequest,
	)

	var datos RespuestaError

	decodificarRespuesta(
		t,
		respuesta,
		&datos,
	)

	if datos.Error == "" {
		t.Error("Debe devolverse un mensaje de error")
	}

	// Intento de registro con cargo vacio.
	respuesta = ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/empleados",
		SolicitudEmpleado{
			Nombre:  "Pedro Garcia",
			Cargo:   "",
			Salario: 650,
		},
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"el cargo no puede estar vacio",
	)

	// Intento de registro con JSON incorrecto.
	respuesta = ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPost,
		"/empleados",
		`{"nombre":`,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"Los datos JSON del empleado no son validos",
	)

	// El identificador 2 todavia no debe existir.
	respuesta = ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/empleados/2",
		nil,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusNotFound,
		"empleado con ID 2 no encontrado",
	)

	// El empleado original debe conservar sus datos.
	empleado := consultarEmpleadoPrueba(
		t,
		servidor,
		1,
	)

	verificarDatosEmpleado(
		t,
		empleado,
		1,
		"Juan Martinez",
		"Chef",
		850,
	)

	// El siguiente registro valido debe recibir el ID 2.
	registrarEmpleadoPrueba(
		t,
		servidor,
		"Laura Gomez",
		"Mesera",
		550,
	)

	empleado = consultarEmpleadoPrueba(
		t,
		servidor,
		2,
	)

	verificarDatosEmpleado(
		t,
		empleado,
		2,
		"Laura Gomez",
		"Mesera",
		550,
	)
}

// TestHTTPEmpleadosServidoresIndependientes verifica
// que cada servidor mantenga sus propios empleados.
func TestHTTPEmpleadosServidoresIndependientes(t *testing.T) {
	servidor1 := NewServidor()
	servidor2 := NewServidor()

	registrarEmpleadoPrueba(
		t,
		servidor1,
		"Juan Martinez",
		"Chef",
		850,
	)

	respuesta := ejecutarSolicitud(
		t,
		servidor2,
		http.MethodGet,
		"/empleados/1",
		nil,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusNotFound,
		"empleado con ID 1 no encontrado",
	)

	registrarEmpleadoPrueba(
		t,
		servidor2,
		"Laura Gomez",
		"Mesera",
		550,
	)

	empleado1 := consultarEmpleadoPrueba(
		t,
		servidor1,
		1,
	)

	empleado2 := consultarEmpleadoPrueba(
		t,
		servidor2,
		1,
	)

	verificarDatosEmpleado(
		t,
		empleado1,
		1,
		"Juan Martinez",
		"Chef",
		850,
	)

	verificarDatosEmpleado(
		t,
		empleado2,
		1,
		"Laura Gomez",
		"Mesera",
		550,
	)
}

// TestHTTPEmpleadoConsultasRepetidas verifica
// que las consultas no modifiquen los datos.
func TestHTTPEmpleadoConsultasRepetidas(t *testing.T) {
	servidor := NewServidor()

	registrarEmpleadoPrueba(
		t,
		servidor,
		"Juan Martinez",
		"Chef",
		850,
	)

	for i := 0; i < 10; i++ {
		empleado := consultarEmpleadoPrueba(
			t,
			servidor,
			1,
		)

		verificarDatosEmpleado(
			t,
			empleado,
			1,
			"Juan Martinez",
			"Chef",
			850,
		)
	}
}

// TestHTTPEmpleadoClienteIndependientes verifica
// que clientes y empleados mantengan sus propios registros.
func TestHTTPEmpleadoClienteIndependientes(t *testing.T) {
	servidor := NewServidor()

	registrarClientePrueba(
		t,
		servidor,
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	registrarEmpleadoPrueba(
		t,
		servidor,
		"Juan Martinez",
		"Chef",
		850,
	)

	cliente := consultarClientePrueba(
		t,
		servidor,
		1,
	)

	empleado := consultarEmpleadoPrueba(
		t,
		servidor,
		1,
	)

	verificarDatosCliente(
		t,
		cliente,
		1,
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	verificarDatosEmpleado(
		t,
		empleado,
		1,
		"Juan Martinez",
		"Chef",
		850,
	)
}
