package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// verificarExito comprueba que una operacion sea exitosa.
func verificarExito(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}
}

// ejecutarSolicitud simula una solicitud HTTP con datos JSON.
// Esta funcion se reutilizara en las pruebas de los modulos.
func ejecutarSolicitud(
	t *testing.T,
	servidor http.Handler,
	metodo string,
	ruta string,
	datos any,
) *httptest.ResponseRecorder {
	t.Helper()

	var cuerpo bytes.Buffer

	if datos != nil {
		err := json.NewEncoder(&cuerpo).Encode(datos)

		verificarExito(t, err)
	}

	solicitud := httptest.NewRequest(
		metodo,
		ruta,
		&cuerpo,
	)

	solicitud.Header.Set(
		"Content-Type",
		"application/json",
	)

	respuesta := httptest.NewRecorder()

	servidor.ServeHTTP(
		respuesta,
		solicitud,
	)

	return respuesta
}

// ejecutarSolicitudCruda permite enviar contenido
// JSON incorrecto o incompleto para probar validaciones.
func ejecutarSolicitudCruda(
	t *testing.T,
	servidor http.Handler,
	metodo string,
	ruta string,
	cuerpo string,
) *httptest.ResponseRecorder {
	t.Helper()

	solicitud := httptest.NewRequest(
		metodo,
		ruta,
		strings.NewReader(cuerpo),
	)

	solicitud.Header.Set(
		"Content-Type",
		"application/json",
	)

	respuesta := httptest.NewRecorder()

	servidor.ServeHTTP(
		respuesta,
		solicitud,
	)

	return respuesta
}

// verificarEstado comprueba el codigo de estado HTTP.
func verificarEstado(
	t *testing.T,
	respuesta *httptest.ResponseRecorder,
	esperado int,
) {
	t.Helper()

	if respuesta.Code != esperado {
		t.Fatalf(
			"Estado esperado: %d. Obtenido: %d. Respuesta: %s",
			esperado,
			respuesta.Code,
			respuesta.Body.String(),
		)
	}
}

// verificarTipoJSON comprueba el tipo de contenido.
func verificarTipoJSON(
	t *testing.T,
	respuesta *httptest.ResponseRecorder,
) {
	t.Helper()

	tipo := respuesta.Header().Get("Content-Type")

	esperado := "application/json; charset=utf-8"

	if tipo != esperado {
		t.Errorf(
			"Content-Type esperado: %s. Obtenido: %s",
			esperado,
			tipo,
		)
	}
}

// decodificarRespuesta convierte la respuesta JSON
// en la estructura proporcionada por cada prueba.
func decodificarRespuesta(
	t *testing.T,
	respuesta *httptest.ResponseRecorder,
	destino any,
) {
	t.Helper()

	verificarTipoJSON(t, respuesta)

	err := json.Unmarshal(
		respuesta.Body.Bytes(),
		destino,
	)

	verificarExito(t, err)
}

// verificarRespuestaError comprueba el estado HTTP
// y el mensaje de error devuelto en formato JSON.
func verificarRespuestaError(
	t *testing.T,
	respuesta *httptest.ResponseRecorder,
	estado int,
	mensaje string,
) {
	t.Helper()

	verificarEstado(
		t,
		respuesta,
		estado,
	)

	var datos RespuestaError

	decodificarRespuesta(
		t,
		respuesta,
		&datos,
	)

	if datos.Error != mensaje {
		t.Errorf(
			"Error esperado: %s. Obtenido: %s",
			mensaje,
			datos.Error,
		)
	}
}

// TestNewServidor verifica la inicializacion
// de todos los gestores del sistema.
func TestNewServidor(t *testing.T) {
	servidor := NewServidor()

	if servidor == nil {
		t.Fatal("El servidor no debe ser nil")
	}

	if servidor.mux == nil {
		t.Error("El enrutador HTTP no fue inicializado")
	}

	if servidor.clientes == nil {
		t.Error("El gestor de clientes no fue inicializado")
	}

	if servidor.empleados == nil {
		t.Error("El gestor de empleados no fue inicializado")
	}

	if servidor.categorias == nil {
		t.Error("El gestor de categorias no fue inicializado")
	}

	if servidor.productos == nil {
		t.Error("El gestor de productos no fue inicializado")
	}

	if servidor.inventario == nil {
		t.Error("El gestor de inventario no fue inicializado")
	}

	if servidor.pedidos == nil {
		t.Error("El gestor de pedidos no fue inicializado")
	}

	if servidor.pagos == nil {
		t.Error("El gestor de pagos no fue inicializado")
	}

	if servidor.reportes == nil {
		t.Error("El gestor de reportes no fue inicializado")
	}
}

// TestServidorImplementaHandler comprueba que Servidor
// implemente correctamente la interfaz http.Handler.
func TestServidorImplementaHandler(t *testing.T) {
	var manejador http.Handler = NewServidor()

	if manejador == nil {
		t.Fatal("El manejador HTTP no debe ser nil")
	}

	respuesta := ejecutarSolicitud(
		t,
		manejador,
		http.MethodGet,
		"/salud",
		nil,
	)

	verificarEstado(
		t,
		respuesta,
		http.StatusOK,
	)

	verificarTipoJSON(t, respuesta)
}

// TestInicio verifica la informacion general de la API.
func TestInicio(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/",
		nil,
	)

	verificarEstado(
		t,
		respuesta,
		http.StatusOK,
	)

	var datos map[string]string

	decodificarRespuesta(
		t,
		respuesta,
		&datos,
	)

	esperado := map[string]string{
		"sistema": "RestauGest",
		"tipo":    "API REST",
		"version": "1.0",
		"estado":  "activo",
	}

	if len(datos) != len(esperado) {
		t.Error("Cantidad incorrecta de campos JSON")
	}

	for campo, valor := range esperado {
		if datos[campo] != valor {
			t.Errorf(
				"Campo %s: esperado %s, obtenido %s",
				campo,
				valor,
				datos[campo],
			)
		}
	}
}

// TestSalud verifica la disponibilidad del servidor.
func TestSalud(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/salud",
		nil,
	)

	verificarEstado(
		t,
		respuesta,
		http.StatusOK,
	)

	var datos map[string]string

	decodificarRespuesta(
		t,
		respuesta,
		&datos,
	)

	if datos["estado"] != "ok" {
		t.Error("El estado del servidor debe ser ok")
	}

	if datos["mensaje"] != "Servidor RestauGest funcionando correctamente" {
		t.Error("Mensaje de disponibilidad incorrecto")
	}

	if len(datos) != 2 {
		t.Error("Cantidad incorrecta de campos JSON")
	}
}

// TestRutaInexistente comprueba el comportamiento
// ante rutas que no estan registradas.
func TestRutaInexistente(t *testing.T) {
	servidor := NewServidor()

	rutas := []string{
		"/ruta-inexistente",
		"/desconocido",
		"/api/no-existe",
	}

	for _, ruta := range rutas {
		t.Run(ruta, func(t *testing.T) {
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
				http.StatusNotFound,
			)
		})
	}
}

// TestMetodoNoPermitido verifica el rechazo
// de metodos HTTP no registrados.
func TestMetodoNoPermitido(t *testing.T) {
	servidor := NewServidor()

	casos := []struct {
		nombre string
		metodo string
		ruta   string
	}{
		{
			"POST inicio",
			http.MethodPost,
			"/",
		},
		{
			"PUT salud",
			http.MethodPut,
			"/salud",
		},
		{
			"DELETE salud",
			http.MethodDelete,
			"/salud",
		},
		{
			"DELETE clientes",
			http.MethodDelete,
			"/clientes",
		},
		{
			"PUT categorias",
			http.MethodPut,
			"/categorias",
		},
		{
			"DELETE productos",
			http.MethodDelete,
			"/productos",
		},
		{
			"DELETE inventario",
			http.MethodDelete,
			"/inventario/1",
		},
		{
			"PUT pedidos",
			http.MethodPut,
			"/pedidos",
		},
		{
			"DELETE pagos",
			http.MethodDelete,
			"/pagos",
		},
		{
			"POST reportes",
			http.MethodPost,
			"/reportes/ventas",
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			respuesta := ejecutarSolicitud(
				t,
				servidor,
				caso.metodo,
				caso.ruta,
				nil,
			)

			verificarEstado(
				t,
				respuesta,
				http.StatusMethodNotAllowed,
			)

			if respuesta.Header().Get("Allow") == "" {
				t.Error("Debe indicarse el metodo permitido")
			}
		})
	}
}

// TestRutasRegistradas comprueba que todos los
// servicios esten configurados en el enrutador.
func TestRutasRegistradas(t *testing.T) {
	servidor := NewServidor()

	casos := []struct {
		metodo string
		ruta   string
		patron string
	}{
		{
			http.MethodGet,
			"/",
			"GET /{$}",
		},
		{
			http.MethodGet,
			"/salud",
			"GET /salud",
		},
		{
			http.MethodPost,
			"/clientes",
			"POST /clientes",
		},
		{
			http.MethodGet,
			"/clientes/1",
			"GET /clientes/{id}",
		},
		{
			http.MethodPost,
			"/empleados",
			"POST /empleados",
		},
		{
			http.MethodGet,
			"/empleados/1",
			"GET /empleados/{id}",
		},
		{
			http.MethodPost,
			"/categorias",
			"POST /categorias",
		},
		{
			http.MethodGet,
			"/categorias",
			"GET /categorias",
		},
		{
			http.MethodPost,
			"/productos",
			"POST /productos",
		},
		{
			http.MethodGet,
			"/productos",
			"GET /productos",
		},
		{
			http.MethodPost,
			"/inventario",
			"POST /inventario",
		},
		{
			http.MethodGet,
			"/inventario/1",
			"GET /inventario/{id}",
		},
		{
			http.MethodPut,
			"/inventario/1",
			"PUT /inventario/{id}",
		},
		{
			http.MethodPost,
			"/pedidos",
			"POST /pedidos",
		},
		{
			http.MethodGet,
			"/pedidos/1",
			"GET /pedidos/{id}",
		},
		{
			http.MethodPost,
			"/pagos",
			"POST /pagos",
		},
		{
			http.MethodGet,
			"/pagos/1",
			"GET /pagos/{id}",
		},
		{
			http.MethodGet,
			"/reportes/ventas",
			"GET /reportes/ventas",
		},
	}

	for _, caso := range casos {
		nombre := caso.metodo + " " + caso.ruta

		t.Run(nombre, func(t *testing.T) {
			solicitud := httptest.NewRequest(
				caso.metodo,
				caso.ruta,
				nil,
			)

			manejador, patron := servidor.mux.Handler(
				solicitud,
			)

			if manejador == nil {
				t.Fatal("No existe un manejador para la ruta")
			}

			if patron != caso.patron {
				t.Errorf(
					"Patron esperado: %s. Obtenido: %s",
					caso.patron,
					patron,
				)
			}
		})
	}
}

// TestServidoresIndependientes verifica que dos
// instancias no compartan sus gestores internos.
func TestServidoresIndependientes(t *testing.T) {
	servidor1 := NewServidor()
	servidor2 := NewServidor()

	if servidor1 == servidor2 {
		t.Error("Las instancias deben ser independientes")
	}

	if servidor1.mux == servidor2.mux {
		t.Error("Los enrutadores deben ser independientes")
	}

	if servidor1.clientes == servidor2.clientes {
		t.Error("Los gestores de clientes no deben compartirse")
	}

	if servidor1.empleados == servidor2.empleados {
		t.Error("Los gestores de empleados no deben compartirse")
	}

	if servidor1.categorias == servidor2.categorias {
		t.Error("Los gestores de categorias no deben compartirse")
	}

	if servidor1.productos == servidor2.productos {
		t.Error("Los gestores de productos no deben compartirse")
	}

	if servidor1.inventario == servidor2.inventario {
		t.Error("Los gestores de inventario no deben compartirse")
	}

	if servidor1.pedidos == servidor2.pedidos {
		t.Error("Los gestores de pedidos no deben compartirse")
	}

	if servidor1.pagos == servidor2.pagos {
		t.Error("Los gestores de pagos no deben compartirse")
	}

	if servidor1.reportes == servidor2.reportes {
		t.Error("Los gestores de reportes no deben compartirse")
	}
}

// TestResponderJSON verifica la serializacion
// correcta de una respuesta JSON.
func TestResponderJSON(t *testing.T) {
	respuesta := httptest.NewRecorder()

	datos := map[string]string{
		"estado":  "ok",
		"mensaje": "Operacion exitosa",
	}

	responderJSON(
		respuesta,
		http.StatusOK,
		datos,
	)

	verificarEstado(
		t,
		respuesta,
		http.StatusOK,
	)

	var obtenido map[string]string

	decodificarRespuesta(
		t,
		respuesta,
		&obtenido,
	)

	if obtenido["estado"] != "ok" {
		t.Error("Estado JSON incorrecto")
	}

	if obtenido["mensaje"] != "Operacion exitosa" {
		t.Error("Mensaje JSON incorrecto")
	}
}

// TestResponderJSONCreado comprueba una respuesta
// correspondiente a un recurso creado.
func TestResponderJSONCreado(t *testing.T) {
	respuesta := httptest.NewRecorder()

	datos := struct {
		ID     int    `json:"id"`
		Nombre string `json:"nombre"`
	}{
		ID:     1,
		Nombre: "Ana Perez",
	}

	responderJSON(
		respuesta,
		http.StatusCreated,
		datos,
	)

	verificarEstado(
		t,
		respuesta,
		http.StatusCreated,
	)

	var obtenido struct {
		ID     int    `json:"id"`
		Nombre string `json:"nombre"`
	}

	decodificarRespuesta(
		t,
		respuesta,
		&obtenido,
	)

	if obtenido.ID != 1 {
		t.Error("Identificador incorrecto")
	}

	if obtenido.Nombre != "Ana Perez" {
		t.Error("Nombre incorrecto")
	}
}

// TestResponderJSONNulo comprueba la serializacion
// de un valor nil.
func TestResponderJSONNulo(t *testing.T) {
	respuesta := httptest.NewRecorder()

	responderJSON(
		respuesta,
		http.StatusOK,
		nil,
	)

	verificarEstado(
		t,
		respuesta,
		http.StatusOK,
	)

	verificarTipoJSON(t, respuesta)

	if respuesta.Body.String() != "null" {
		t.Error("Se esperaba un valor JSON null")
	}
}

// TestResponderJSONErrorSerializacion verifica
// el manejo de datos que no pueden convertirse a JSON.
func TestResponderJSONErrorSerializacion(t *testing.T) {
	casos := []struct {
		nombre string
		datos  any
	}{
		{
			"Canal",
			make(chan int),
		},
		{
			"Funcion",
			func() {},
		},
		{
			"Numero complejo",
			complex(1, 2),
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			respuesta := httptest.NewRecorder()

			responderJSON(
				respuesta,
				http.StatusOK,
				caso.datos,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusInternalServerError,
				"Error al generar la respuesta JSON",
			)
		})
	}
}

// TestResponderError verifica la estructura JSON
// de los diferentes errores HTTP.
func TestResponderError(t *testing.T) {
	casos := []struct {
		nombre  string
		estado  int
		mensaje string
	}{
		{
			"Solicitud incorrecta",
			http.StatusBadRequest,
			"Datos invalidos",
		},
		{
			"Recurso inexistente",
			http.StatusNotFound,
			"Recurso no encontrado",
		},
		{
			"Conflicto",
			http.StatusConflict,
			"El recurso ya existe",
		},
		{
			"Error interno",
			http.StatusInternalServerError,
			"Error interno del servidor",
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			respuesta := httptest.NewRecorder()

			responderError(
				respuesta,
				caso.estado,
				caso.mensaje,
			)

			verificarRespuestaError(
				t,
				respuesta,
				caso.estado,
				caso.mensaje,
			)
		})
	}
}

// TestResponderErrorCaracteresEspeciales verifica
// la codificacion de caracteres especiales en JSON.
func TestResponderErrorCaracteresEspeciales(t *testing.T) {
	respuesta := httptest.NewRecorder()

	mensaje := "El campo \"nombre\" es inválido.\nRevise los datos."

	responderError(
		respuesta,
		http.StatusBadRequest,
		mensaje,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		mensaje,
	)
}

// TestServidorHTTPReal verifica el servidor mediante
// una conexion HTTP local administrada por httptest.
func TestServidorHTTPReal(t *testing.T) {
	servidor := httptest.NewServer(
		NewServidor(),
	)

	defer servidor.Close()

	respuesta, err := servidor.Client().Get(
		servidor.URL + "/salud",
	)

	verificarExito(t, err)

	defer respuesta.Body.Close()

	if respuesta.StatusCode != http.StatusOK {
		t.Errorf(
			"Estado HTTP incorrecto: %d",
			respuesta.StatusCode,
		)
	}

	tipo := respuesta.Header.Get("Content-Type")

	if tipo != "application/json; charset=utf-8" {
		t.Errorf(
			"Content-Type incorrecto: %s",
			tipo,
		)
	}

	var datos map[string]string

	err = json.NewDecoder(
		respuesta.Body,
	).Decode(&datos)

	verificarExito(t, err)

	if datos["estado"] != "ok" {
		t.Error("El servidor HTTP no esta disponible")
	}

	if datos["mensaje"] != "Servidor RestauGest funcionando correctamente" {
		t.Error("Mensaje incorrecto")
	}
}

// TestSolicitudesRepetidas verifica que los servicios
// generales mantengan respuestas consistentes.
func TestSolicitudesRepetidas(t *testing.T) {
	servidor := NewServidor()

	for i := 0; i < 10; i++ {
		respuesta := ejecutarSolicitud(
			t,
			servidor,
			http.MethodGet,
			"/salud",
			nil,
		)

		verificarEstado(
			t,
			respuesta,
			http.StatusOK,
		)

		var datos map[string]string

		decodificarRespuesta(
			t,
			respuesta,
			&datos,
		)

		if datos["estado"] != "ok" {
			t.Errorf(
				"Estado incorrecto en solicitud %d",
				i+1,
			)
		}
	}
}
