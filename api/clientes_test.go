package api

import (
	"fmt"
	"net/http"
	"testing"
)

// registrarClientePrueba registra un cliente mediante
// una solicitud HTTP y verifica la respuesta exitosa.
func registrarClientePrueba(
	t *testing.T,
	servidor *Servidor,
	nombre string,
	telefono string,
	correo string,
) {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/clientes",
		SolicitudCliente{
			Nombre:   nombre,
			Telefono: telefono,
			Correo:   correo,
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

	if datos["mensaje"] != "Cliente registrado correctamente" {
		t.Errorf(
			"Mensaje incorrecto: %s",
			datos["mensaje"],
		)
	}
}

// consultarClientePrueba consulta un cliente mediante
// HTTP y devuelve los datos de la respuesta JSON.
func consultarClientePrueba(
	t *testing.T,
	servidor *Servidor,
	id int,
) RespuestaCliente {
	t.Helper()

	ruta := fmt.Sprintf(
		"/clientes/%d",
		id,
	)

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		ruta,
		nil,
	)

	verificarEstado(
		t,
		respuesta,
		http.StatusOK,
	)

	var cliente RespuestaCliente

	decodificarRespuesta(
		t,
		respuesta,
		&cliente,
	)

	return cliente
}

// verificarDatosCliente comprueba todos los campos
// de la respuesta JSON de un cliente.
func verificarDatosCliente(
	t *testing.T,
	cliente RespuestaCliente,
	id int,
	nombre string,
	telefono string,
	correo string,
) {
	t.Helper()

	if cliente.ID != id {
		t.Errorf(
			"ID esperado: %d. Obtenido: %d",
			id,
			cliente.ID,
		)
	}

	if cliente.Nombre != nombre {
		t.Errorf(
			"Nombre esperado: %s. Obtenido: %s",
			nombre,
			cliente.Nombre,
		)
	}

	if cliente.Telefono != telefono {
		t.Errorf(
			"Telefono esperado: %s. Obtenido: %s",
			telefono,
			cliente.Telefono,
		)
	}

	if cliente.Correo != correo {
		t.Errorf(
			"Correo esperado: %s. Obtenido: %s",
			correo,
			cliente.Correo,
		)
	}
}

// TestHTTPRegistrarCliente verifica el registro
// exitoso de un cliente.
func TestHTTPRegistrarCliente(t *testing.T) {
	servidor := NewServidor()

	registrarClientePrueba(
		t,
		servidor,
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)
}

// TestHTTPConsultarCliente verifica la recuperacion
// de los datos registrados.
func TestHTTPConsultarCliente(t *testing.T) {
	servidor := NewServidor()

	registrarClientePrueba(
		t,
		servidor,
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	cliente := consultarClientePrueba(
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
}

// TestHTTPRegistrarClientesConsecutivos verifica
// la asignacion consecutiva de identificadores.
func TestHTTPRegistrarClientesConsecutivos(t *testing.T) {
	servidor := NewServidor()

	casos := []SolicitudCliente{
		{
			Nombre:   "Ana Perez",
			Telefono: "0991234567",
			Correo:   "ana@example.com",
		},
		{
			Nombre:   "Carlos Lopez",
			Telefono: "0987654321",
			Correo:   "carlos@example.com",
		},
		{
			Nombre:   "Maria Garcia",
			Telefono: "0971234567",
			Correo:   "maria@example.com",
		},
	}

	for _, caso := range casos {
		registrarClientePrueba(
			t,
			servidor,
			caso.Nombre,
			caso.Telefono,
			caso.Correo,
		)
	}

	for i, caso := range casos {
		cliente := consultarClientePrueba(
			t,
			servidor,
			i+1,
		)

		verificarDatosCliente(
			t,
			cliente,
			i+1,
			caso.Nombre,
			caso.Telefono,
			caso.Correo,
		)
	}
}

// TestHTTPRegistrarClienteNombreInvalido verifica
// el rechazo de nombres incorrectos.
func TestHTTPRegistrarClienteNombreInvalido(t *testing.T) {
	casos := []struct {
		nombre string
		valor  string
	}{
		{
			"Nombre vacio",
			"",
		},
		{
			"Solo espacios",
			"   ",
		},
		{
			"Solo numeros",
			"12345",
		},
		{
			"Nombre con numeros",
			"Ana123",
		},
		{
			"Caracteres especiales",
			"Ana@Perez",
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitud(
				t,
				servidor,
				http.MethodPost,
				"/clientes",
				SolicitudCliente{
					Nombre:   caso.valor,
					Telefono: "0991234567",
					Correo:   "ana@example.com",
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

// TestHTTPRegistrarClienteTelefonoInvalido verifica
// el rechazo de numeros telefonicos incorrectos.
func TestHTTPRegistrarClienteTelefonoInvalido(t *testing.T) {
	casos := []struct {
		nombre string
		valor  string
	}{
		{
			"Telefono vacio",
			"",
		},
		{
			"Telefono corto",
			"123",
		},
		{
			"Telefono demasiado largo",
			"1234567890123456",
		},
		{
			"Telefono con letras",
			"099ABC4567",
		},
		{
			"Telefono con simbolos",
			"099-123-4567",
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitud(
				t,
				servidor,
				http.MethodPost,
				"/clientes",
				SolicitudCliente{
					Nombre:   "Ana Perez",
					Telefono: caso.valor,
					Correo:   "ana@example.com",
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

// TestHTTPRegistrarClienteCorreoInvalido verifica
// el rechazo de correos electronicos incorrectos.
func TestHTTPRegistrarClienteCorreoInvalido(t *testing.T) {
	casos := []struct {
		nombre string
		valor  string
	}{
		{
			"Correo vacio",
			"",
		},
		{
			"Correo sin arroba",
			"anaexample.com",
		},
		{
			"Correo sin usuario",
			"@example.com",
		},
		{
			"Correo sin dominio",
			"ana@",
		},
		{
			"Correo invalido",
			"correo-invalido",
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitud(
				t,
				servidor,
				http.MethodPost,
				"/clientes",
				SolicitudCliente{
					Nombre:   "Ana Perez",
					Telefono: "0991234567",
					Correo:   caso.valor,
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

// TestHTTPRegistrarClienteJSONMalformado verifica
// el rechazo de contenido JSON sintacticamente invalido.
func TestHTTPRegistrarClienteJSONMalformado(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{
			"Objeto incompleto",
			`{"nombre":"Ana Perez"`,
		},
		{
			"Texto sin formato JSON",
			`datos incorrectos`,
		},
		{
			"Coma incorrecta",
			`{"nombre":"Ana Perez",}`,
		},
		{
			"Valor incompleto",
			`{"nombre":}`,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/clientes",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Los datos JSON del cliente no son validos",
			)
		})
	}
}

// TestHTTPRegistrarClienteCuerpoVacio verifica
// el rechazo de solicitudes sin contenido.
func TestHTTPRegistrarClienteCuerpoVacio(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPost,
		"/clientes",
		"",
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"Los datos JSON del cliente no son validos",
	)
}

// TestHTTPRegistrarClienteObjetoVacio verifica
// el rechazo de objetos sin campos obligatorios.
func TestHTTPRegistrarClienteObjetoVacio(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPost,
		"/clientes",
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

// TestHTTPRegistrarClienteJSONNulo verifica
// el rechazo de un valor JSON null.
func TestHTTPRegistrarClienteJSONNulo(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPost,
		"/clientes",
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

// TestHTTPRegistrarClienteCamposDesconocidos verifica
// el funcionamiento de DisallowUnknownFields.
func TestHTTPRegistrarClienteCamposDesconocidos(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/clientes",
		map[string]any{
			"nombre":    "Ana Perez",
			"telefono":  "0991234567",
			"correo":    "ana@example.com",
			"direccion": "Guayaquil",
		},
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"Los datos JSON del cliente no son validos",
	)
}

// TestHTTPRegistrarClienteTiposIncorrectos verifica
// el rechazo de tipos JSON incompatibles.
func TestHTTPRegistrarClienteTiposIncorrectos(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{
			"Nombre numerico",
			`{"nombre":123,"telefono":"0991234567","correo":"ana@example.com"}`,
		},
		{
			"Telefono numerico",
			`{"nombre":"Ana Perez","telefono":991234567,"correo":"ana@example.com"}`,
		},
		{
			"Correo booleano",
			`{"nombre":"Ana Perez","telefono":"0991234567","correo":true}`,
		},
		{
			"Nombre como arreglo",
			`{"nombre":["Ana"],"telefono":"0991234567","correo":"ana@example.com"}`,
		},
		{
			"Arreglo en lugar de objeto",
			`[]`,
		},
		{
			"Cadena en lugar de objeto",
			`"Ana Perez"`,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/clientes",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Los datos JSON del cliente no son validos",
			)
		})
	}
}

// TestHTTPRegistrarClienteCamposFaltantes verifica
// el rechazo de solicitudes incompletas.
func TestHTTPRegistrarClienteCamposFaltantes(t *testing.T) {
	casos := []struct {
		nombre string
		datos  map[string]string
	}{
		{
			"Sin nombre",
			map[string]string{
				"telefono": "0991234567",
				"correo":   "ana@example.com",
			},
		},
		{
			"Sin telefono",
			map[string]string{
				"nombre": "Ana Perez",
				"correo": "ana@example.com",
			},
		},
		{
			"Sin correo",
			map[string]string{
				"nombre":   "Ana Perez",
				"telefono": "0991234567",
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
				"/clientes",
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

// TestHTTPConsultarClienteInexistente verifica
// el codigo HTTP 404 para clientes no registrados.
func TestHTTPConsultarClienteInexistente(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/clientes/99",
		nil,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusNotFound,
		"cliente con ID 99 no encontrado",
	)
}

// TestHTTPConsultarClienteIDInvalido verifica
// el rechazo de identificadores incorrectos.
func TestHTTPConsultarClienteIDInvalido(t *testing.T) {
	servidor := NewServidor()

	casos := []struct {
		nombre string
		id     string
	}{
		{
			"Identificador alfabetico",
			"abc",
		},
		{
			"Identificador cero",
			"0",
		},
		{
			"Identificador negativo",
			"-1",
		},
		{
			"Identificador decimal",
			"1.5",
		},
		{
			"Identificador alfanumerico",
			"1abc",
		},
		{
			"Identificador fuera de rango",
			"999999999999999999999999999999",
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			respuesta := ejecutarSolicitud(
				t,
				servidor,
				http.MethodGet,
				"/clientes/"+caso.id,
				nil,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"El identificador del cliente no es valido",
			)
		})
	}
}

// TestHTTPConsultarClienteSinRegistros verifica
// la consulta cuando el gestor esta vacio.
func TestHTTPConsultarClienteSinRegistros(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/clientes/1",
		nil,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusNotFound,
		"cliente con ID 1 no encontrado",
	)
}

// TestHTTPClienteRespuestaJSON verifica los campos
// y la estructura de la respuesta del servicio GET.
func TestHTTPClienteRespuestaJSON(t *testing.T) {
	servidor := NewServidor()

	registrarClientePrueba(
		t,
		servidor,
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/clientes/1",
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

	if datos["nombre"] != "Ana Perez" {
		t.Error("Nombre JSON incorrecto")
	}

	if datos["telefono"] != "0991234567" {
		t.Error("Telefono JSON incorrecto")
	}

	if datos["correo"] != "ana@example.com" {
		t.Error("Correo JSON incorrecto")
	}
}

// TestHTTPClienteMensajeRegistro verifica la estructura
// JSON devuelta por una operacion POST exitosa.
func TestHTTPClienteMensajeRegistro(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/clientes",
		SolicitudCliente{
			Nombre:   "Ana Perez",
			Telefono: "0991234567",
			Correo:   "ana@example.com",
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

	if datos["mensaje"] != "Cliente registrado correctamente" {
		t.Error("Mensaje de registro incorrecto")
	}
}

// TestHTTPClienteCaracteresUnicode verifica
// el registro de nombres con caracteres Unicode.
func TestHTTPClienteCaracteresUnicode(t *testing.T) {
	servidor := NewServidor()

	registrarClientePrueba(
		t,
		servidor,
		"María José Pérez",
		"0991234567",
		"maria@example.com",
	)

	cliente := consultarClientePrueba(
		t,
		servidor,
		1,
	)

	verificarDatosCliente(
		t,
		cliente,
		1,
		"María José Pérez",
		"0991234567",
		"maria@example.com",
	)
}

// TestHTTPClienteNormalizacion verifica que los
// espacios externos del nombre sean eliminados.
func TestHTTPClienteNormalizacion(t *testing.T) {
	servidor := NewServidor()

	registrarClientePrueba(
		t,
		servidor,
		"  Ana Perez  ",
		"0991234567",
		"ana@example.com",
	)

	cliente := consultarClientePrueba(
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
}

// TestHTTPClienteIntegridad verifica que las solicitudes
// invalidas no modifiquen los registros existentes
// ni consuman identificadores.
func TestHTTPClienteIntegridad(t *testing.T) {
	servidor := NewServidor()

	registrarClientePrueba(
		t,
		servidor,
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	// Intento de registro con datos invalidos.
	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/clientes",
		SolicitudCliente{
			Nombre:   "12345",
			Telefono: "123",
			Correo:   "correo-invalido",
		},
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"el nombre contiene caracteres invalidos",
	)

	// Intento de registro con JSON incorrecto.
	respuesta = ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPost,
		"/clientes",
		`{"nombre":`,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"Los datos JSON del cliente no son validos",
	)

	// El identificador 2 todavia no debe existir.
	respuesta = ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/clientes/2",
		nil,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusNotFound,
		"cliente con ID 2 no encontrado",
	)

	// El cliente original debe conservar sus datos.
	cliente := consultarClientePrueba(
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

	// Un nuevo registro valido debe recibir el ID 2.
	registrarClientePrueba(
		t,
		servidor,
		"Carlos Lopez",
		"0987654321",
		"carlos@example.com",
	)

	cliente = consultarClientePrueba(
		t,
		servidor,
		2,
	)

	verificarDatosCliente(
		t,
		cliente,
		2,
		"Carlos Lopez",
		"0987654321",
		"carlos@example.com",
	)
}

// TestHTTPClientesServidoresIndependientes verifica
// que cada servidor mantenga sus propios registros.
func TestHTTPClientesServidoresIndependientes(t *testing.T) {
	servidor1 := NewServidor()
	servidor2 := NewServidor()

	registrarClientePrueba(
		t,
		servidor1,
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	respuesta := ejecutarSolicitud(
		t,
		servidor2,
		http.MethodGet,
		"/clientes/1",
		nil,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusNotFound,
		"cliente con ID 1 no encontrado",
	)

	registrarClientePrueba(
		t,
		servidor2,
		"Carlos Lopez",
		"0987654321",
		"carlos@example.com",
	)

	cliente1 := consultarClientePrueba(
		t,
		servidor1,
		1,
	)

	cliente2 := consultarClientePrueba(
		t,
		servidor2,
		1,
	)

	verificarDatosCliente(
		t,
		cliente1,
		1,
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	verificarDatosCliente(
		t,
		cliente2,
		1,
		"Carlos Lopez",
		"0987654321",
		"carlos@example.com",
	)
}

// TestHTTPClienteConsultasRepetidas verifica que
// las consultas no modifiquen los datos almacenados.
func TestHTTPClienteConsultasRepetidas(t *testing.T) {
	servidor := NewServidor()

	registrarClientePrueba(
		t,
		servidor,
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	for i := 0; i < 10; i++ {
		cliente := consultarClientePrueba(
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
	}
}
