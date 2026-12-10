package api

import (
	"fmt"
	"net/http"
	"testing"
)

// prepararProductosInventario registra las categorias
// y productos necesarios para las pruebas.
func prepararProductosInventario(
	t *testing.T,
	servidor *Servidor,
) {
	t.Helper()

	prepararCategoriasProductos(t, servidor)

	agregarProductoPrueba(
		t, servidor, "Ensalada Cesar", 5.50, 1,
	)

	agregarProductoPrueba(
		t, servidor, "Pollo a la plancha", 10.50, 2,
	)

	agregarProductoPrueba(
		t, servidor, "Jugo de naranja", 3.00, 3,
	)

	agregarProductoPrueba(
		t, servidor, "Tiramisu", 4.50, 4,
	)
}

// registrarStockPrueba registra existencias mediante HTTP.
func registrarStockPrueba(
	t *testing.T,
	servidor *Servidor,
	productoID int,
	cantidad int,
) {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/inventario",
		SolicitudInventario{
			ProductoID: productoID,
			Cantidad:   &cantidad,
		},
	)

	verificarEstado(t, respuesta, http.StatusCreated)

	var datos map[string]string

	decodificarRespuesta(t, respuesta, &datos)

	if datos["mensaje"] != "Stock registrado correctamente" {
		t.Errorf("Mensaje incorrecto: %s", datos["mensaje"])
	}
}

// consultarStockPrueba consulta existencias mediante HTTP.
func consultarStockPrueba(
	t *testing.T,
	servidor *Servidor,
	productoID int,
) RespuestaInventario {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		fmt.Sprintf("/inventario/%d", productoID),
		nil,
	)

	verificarEstado(t, respuesta, http.StatusOK)

	var datos RespuestaInventario

	decodificarRespuesta(t, respuesta, &datos)

	return datos
}

// actualizarStockPrueba actualiza existencias mediante HTTP.
func actualizarStockPrueba(
	t *testing.T,
	servidor *Servidor,
	productoID int,
	cantidad int,
) RespuestaInventario {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPut,
		fmt.Sprintf("/inventario/%d", productoID),
		SolicitudActualizarStock{
			Cantidad: &cantidad,
		},
	)

	verificarEstado(t, respuesta, http.StatusOK)

	var datos RespuestaInventario

	decodificarRespuesta(t, respuesta, &datos)

	return datos
}

// verificarDatosInventario comprueba los datos devueltos.
func verificarDatosInventario(
	t *testing.T,
	datos RespuestaInventario,
	productoID int,
	cantidad int,
) {
	t.Helper()

	if datos.ProductoID != productoID {
		t.Errorf(
			"Producto esperado: %d. Obtenido: %d",
			productoID,
			datos.ProductoID,
		)
	}

	if datos.Cantidad != cantidad {
		t.Errorf(
			"Cantidad esperada: %d. Obtenida: %d",
			cantidad,
			datos.Cantidad,
		)
	}
}

// verificarErrorInventario comprueba errores JSON.
func verificarErrorInventario(
	t *testing.T,
	servidor *Servidor,
	metodo string,
	ruta string,
	solicitud any,
	estado int,
) {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		metodo,
		ruta,
		solicitud,
	)

	verificarEstado(t, respuesta, estado)

	var datos RespuestaError

	decodificarRespuesta(t, respuesta, &datos)

	if datos.Error == "" {
		t.Error("Debe devolverse un mensaje de error")
	}
}

// TestHTTPRegistrarStock verifica el registro exitoso.
func TestHTTPRegistrarStock(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	registrarStockPrueba(t, servidor, 1, 20)

	datos := consultarStockPrueba(t, servidor, 1)

	verificarDatosInventario(t, datos, 1, 20)
}

// TestHTTPRegistrarStockCero verifica que cero sea valido.
func TestHTTPRegistrarStockCero(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	registrarStockPrueba(t, servidor, 1, 0)

	datos := consultarStockPrueba(t, servidor, 1)

	verificarDatosInventario(t, datos, 1, 0)
}

// TestHTTPRegistrarStockMultiple verifica varias existencias.
func TestHTTPRegistrarStockMultiple(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	cantidades := []int{20, 30, 50, 15}

	for i, cantidad := range cantidades {
		registrarStockPrueba(
			t, servidor, i+1, cantidad,
		)
	}

	for i, cantidad := range cantidades {
		datos := consultarStockPrueba(
			t, servidor, i+1,
		)

		verificarDatosInventario(
			t, datos, i+1, cantidad,
		)
	}
}

// TestHTTPRegistrarStockNegativo verifica cantidades invalidas.
func TestHTTPRegistrarStockNegativo(t *testing.T) {
	for _, cantidad := range []int{-1, -10, -100} {
		t.Run(fmt.Sprintf("Cantidad_%d", cantidad), func(t *testing.T) {
			servidor := NewServidor()

			prepararProductosInventario(t, servidor)

			verificarErrorInventario(
				t,
				servidor,
				http.MethodPost,
				"/inventario",
				SolicitudInventario{
					ProductoID: 1,
					Cantidad:   &cantidad,
				},
				http.StatusBadRequest,
			)
		})
	}
}

// TestHTTPRegistrarStockProductoInexistente verifica
// que no se registren existencias de productos inexistentes.
func TestHTTPRegistrarStockProductoInexistente(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	cantidad := 20

	verificarErrorInventario(
		t,
		servidor,
		http.MethodPost,
		"/inventario",
		SolicitudInventario{
			ProductoID: 99,
			Cantidad:   &cantidad,
		},
		http.StatusBadRequest,
	)
}

// TestHTTPRegistrarStockSinProductos verifica la dependencia
// entre inventario y productos.
func TestHTTPRegistrarStockSinProductos(t *testing.T) {
	servidor := NewServidor()

	cantidad := 20

	verificarErrorInventario(
		t,
		servidor,
		http.MethodPost,
		"/inventario",
		SolicitudInventario{
			ProductoID: 1,
			Cantidad:   &cantidad,
		},
		http.StatusBadRequest,
	)

	prepararProductosInventario(t, servidor)

	registrarStockPrueba(t, servidor, 1, 20)

	datos := consultarStockPrueba(t, servidor, 1)

	verificarDatosInventario(t, datos, 1, 20)
}

// TestHTTPRegistrarStockDuplicado verifica el rechazo
// de existencias previamente registradas.
func TestHTTPRegistrarStockDuplicado(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	registrarStockPrueba(t, servidor, 1, 20)

	cantidad := 50

	verificarErrorInventario(
		t,
		servidor,
		http.MethodPost,
		"/inventario",
		SolicitudInventario{
			ProductoID: 1,
			Cantidad:   &cantidad,
		},
		http.StatusBadRequest,
	)

	datos := consultarStockPrueba(t, servidor, 1)

	verificarDatosInventario(t, datos, 1, 20)
}

// TestHTTPRegistrarStockDatosInvalidos verifica
// identificadores y cantidades obligatorias.
func TestHTTPRegistrarStockDatosInvalidos(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{"Producto cero", `{"producto_id":0,"cantidad":20}`},
		{"Producto negativo", `{"producto_id":-1,"cantidad":20}`},
		{"Producto faltante", `{"cantidad":20}`},
		{"Producto nulo", `{"producto_id":null,"cantidad":20}`},
		{"Cantidad faltante", `{"producto_id":1}`},
		{"Cantidad nula", `{"producto_id":1,"cantidad":null}`},
		{"Objeto vacio", `{}`},
		{"JSON nulo", `null`},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			prepararProductosInventario(t, servidor)

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/inventario",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Debe proporcionar un producto y una cantidad valida",
			)
		})
	}
}

// TestHTTPRegistrarStockJSONMalformado verifica
// solicitudes JSON incorrectas.
func TestHTTPRegistrarStockJSONMalformado(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{"Objeto incompleto", `{"producto_id":1`},
		{"Texto incorrecto", `datos incorrectos`},
		{"Coma incorrecta", `{"producto_id":1,}`},
		{"Valor incompleto", `{"cantidad":}`},
		{"Cuerpo vacio", ""},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/inventario",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Los datos JSON del inventario no son validos",
			)
		})
	}
}

// TestHTTPRegistrarStockCamposDesconocidos verifica
// el rechazo de campos JSON adicionales.
func TestHTTPRegistrarStockCamposDesconocidos(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPost,
		"/inventario",
		`{"producto_id":1,"cantidad":20,"estado":"activo"}`,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"Los datos JSON del inventario no son validos",
	)
}

// TestHTTPRegistrarStockTiposIncorrectos verifica
// tipos incompatibles y valores fuera de rango.
func TestHTTPRegistrarStockTiposIncorrectos(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{"Producto cadena", `{"producto_id":"1","cantidad":20}`},
		{"Producto decimal", `{"producto_id":1.5,"cantidad":20}`},
		{"Producto booleano", `{"producto_id":true,"cantidad":20}`},
		{"Cantidad cadena", `{"producto_id":1,"cantidad":"20"}`},
		{"Cantidad decimal", `{"producto_id":1,"cantidad":20.5}`},
		{"Cantidad booleana", `{"producto_id":1,"cantidad":true}`},
		{"Cantidad arreglo", `{"producto_id":1,"cantidad":[20]}`},
		{"Cantidad objeto", `{"producto_id":1,"cantidad":{}}`},
		{"Producto fuera de rango", `{"producto_id":999999999999999999999999,"cantidad":20}`},
		{"Cantidad fuera de rango", `{"producto_id":1,"cantidad":999999999999999999999999}`},
		{"Arreglo JSON", `[]`},
		{"Cadena JSON", `"inventario"`},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/inventario",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Los datos JSON del inventario no son validos",
			)
		})
	}
}

// TestHTTPConsultarStock verifica la consulta exitosa.
func TestHTTPConsultarStock(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	registrarStockPrueba(t, servidor, 2, 30)

	datos := consultarStockPrueba(t, servidor, 2)

	verificarDatosInventario(t, datos, 2, 30)
}

// TestHTTPConsultarStockInexistente verifica HTTP 404.
func TestHTTPConsultarStockInexistente(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/inventario/99",
		nil,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusNotFound,
		"stock del producto con ID 99 no encontrado",
	)
}

// TestHTTPConsultarStockSinRegistro verifica un producto
// existente que todavia no tiene stock.
func TestHTTPConsultarStockSinRegistro(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	verificarErrorInventario(
		t,
		servidor,
		http.MethodGet,
		"/inventario/1",
		nil,
		http.StatusNotFound,
	)
}

// TestHTTPConsultarStockIDInvalido verifica
// identificadores incorrectos en la URL.
func TestHTTPConsultarStockIDInvalido(t *testing.T) {
	identificadores := []string{
		"abc",
		"0",
		"-1",
		"1.5",
		"1abc",
		"999999999999999999999999",
	}

	for _, id := range identificadores {
		t.Run(id, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitud(
				t,
				servidor,
				http.MethodGet,
				"/inventario/"+id,
				nil,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"El identificador del producto no es valido",
			)
		})
	}
}

// TestHTTPActualizarStock verifica la actualizacion exitosa.
func TestHTTPActualizarStock(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	registrarStockPrueba(t, servidor, 2, 30)

	datos := actualizarStockPrueba(t, servidor, 2, 45)

	verificarDatosInventario(t, datos, 2, 45)

	consulta := consultarStockPrueba(t, servidor, 2)

	verificarDatosInventario(t, consulta, 2, 45)
}

// TestHTTPActualizarStockCero verifica que se pueda
// dejar un producto sin existencias.
func TestHTTPActualizarStockCero(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	registrarStockPrueba(t, servidor, 1, 20)

	datos := actualizarStockPrueba(t, servidor, 1, 0)

	verificarDatosInventario(t, datos, 1, 0)

	consulta := consultarStockPrueba(t, servidor, 1)

	verificarDatosInventario(t, consulta, 1, 0)
}

// TestHTTPActualizarStockRepetido verifica actualizaciones
// consecutivas de una misma existencia.
func TestHTTPActualizarStockRepetido(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	registrarStockPrueba(t, servidor, 1, 20)

	for _, cantidad := range []int{45, 10, 0, 100, 100} {
		datos := actualizarStockPrueba(
			t, servidor, 1, cantidad,
		)

		verificarDatosInventario(t, datos, 1, cantidad)

		consulta := consultarStockPrueba(t, servidor, 1)

		verificarDatosInventario(t, consulta, 1, cantidad)
	}
}

// TestHTTPActualizarStockCantidadInvalida verifica
// cantidades negativas, faltantes o nulas.
func TestHTTPActualizarStockCantidadInvalida(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{"Cantidad negativa", `{"cantidad":-10}`},
		{"Cantidad menos uno", `{"cantidad":-1}`},
		{"Cantidad faltante", `{}`},
		{"Cantidad nula", `{"cantidad":null}`},
		{"JSON nulo", `null`},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			prepararProductosInventario(t, servidor)

			registrarStockPrueba(t, servidor, 1, 20)

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPut,
				"/inventario/1",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Debe proporcionar una cantidad no negativa",
			)

			datos := consultarStockPrueba(t, servidor, 1)

			verificarDatosInventario(t, datos, 1, 20)
		})
	}
}

// TestHTTPActualizarStockInexistente verifica HTTP 404.
func TestHTTPActualizarStockInexistente(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	cantidad := 30

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPut,
		"/inventario/99",
		SolicitudActualizarStock{
			Cantidad: &cantidad,
		},
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusNotFound,
		"stock del producto con ID 99 no encontrado",
	)
}

// TestHTTPActualizarStockSinRegistro verifica que PUT
// no cree automaticamente una existencia.
func TestHTTPActualizarStockSinRegistro(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	cantidad := 30

	verificarErrorInventario(
		t,
		servidor,
		http.MethodPut,
		"/inventario/1",
		SolicitudActualizarStock{
			Cantidad: &cantidad,
		},
		http.StatusNotFound,
	)

	registrarStockPrueba(t, servidor, 1, 20)

	datos := consultarStockPrueba(t, servidor, 1)

	verificarDatosInventario(t, datos, 1, 20)
}

// TestHTTPActualizarStockIDInvalido verifica
// identificadores incorrectos en PUT.
func TestHTTPActualizarStockIDInvalido(t *testing.T) {
	identificadores := []string{
		"abc",
		"0",
		"-1",
		"1.5",
		"1abc",
		"999999999999999999999999",
	}

	for _, id := range identificadores {
		t.Run(id, func(t *testing.T) {
			servidor := NewServidor()

			cantidad := 20

			respuesta := ejecutarSolicitud(
				t,
				servidor,
				http.MethodPut,
				"/inventario/"+id,
				SolicitudActualizarStock{
					Cantidad: &cantidad,
				},
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"El identificador del producto no es valido",
			)
		})
	}
}

// TestHTTPActualizarStockJSONMalformado verifica
// solicitudes PUT con JSON incorrecto.
func TestHTTPActualizarStockJSONMalformado(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{"Objeto incompleto", `{"cantidad":20`},
		{"Texto incorrecto", `datos incorrectos`},
		{"Coma incorrecta", `{"cantidad":20,}`},
		{"Valor incompleto", `{"cantidad":}`},
		{"Cuerpo vacio", ""},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPut,
				"/inventario/1",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Los datos JSON del inventario no son validos",
			)
		})
	}
}

// TestHTTPActualizarStockCamposDesconocidos verifica
// el rechazo de campos adicionales en PUT.
func TestHTTPActualizarStockCamposDesconocidos(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPut,
		"/inventario/1",
		`{"cantidad":20,"producto_id":2}`,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"Los datos JSON del inventario no son validos",
	)
}

// TestHTTPActualizarStockTiposIncorrectos verifica
// tipos incompatibles en PUT.
func TestHTTPActualizarStockTiposIncorrectos(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{"Cantidad cadena", `{"cantidad":"20"}`},
		{"Cantidad decimal", `{"cantidad":20.5}`},
		{"Cantidad booleana", `{"cantidad":true}`},
		{"Cantidad arreglo", `{"cantidad":[20]}`},
		{"Cantidad objeto", `{"cantidad":{}}`},
		{"Cantidad fuera de rango", `{"cantidad":999999999999999999999999}`},
		{"Arreglo JSON", `[]`},
		{"Cadena JSON", `"inventario"`},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPut,
				"/inventario/1",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Los datos JSON del inventario no son validos",
			)
		})
	}
}

// TestHTTPInventarioMensajeRegistro verifica
// la estructura de la respuesta POST.
func TestHTTPInventarioMensajeRegistro(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	cantidad := 20

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/inventario",
		SolicitudInventario{
			ProductoID: 1,
			Cantidad:   &cantidad,
		},
	)

	verificarEstado(t, respuesta, http.StatusCreated)

	var datos map[string]string

	decodificarRespuesta(t, respuesta, &datos)

	if len(datos) != 1 {
		t.Error("La respuesta debe contener un solo campo")
	}

	if datos["mensaje"] != "Stock registrado correctamente" {
		t.Error("Mensaje de registro incorrecto")
	}
}

// TestHTTPInventarioRespuestaJSON verifica
// la estructura de las respuestas GET y PUT.
func TestHTTPInventarioRespuestaJSON(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	registrarStockPrueba(t, servidor, 1, 20)

	cantidad := 45

	casos := []struct {
		metodo    string
		solicitud any
		esperado  int
	}{
		{http.MethodGet, nil, 20},
		{
			http.MethodPut,
			SolicitudActualizarStock{Cantidad: &cantidad},
			45,
		},
	}

	for _, caso := range casos {
		t.Run(caso.metodo, func(t *testing.T) {
			respuesta := ejecutarSolicitud(
				t,
				servidor,
				caso.metodo,
				"/inventario/1",
				caso.solicitud,
			)

			verificarEstado(t, respuesta, http.StatusOK)

			var datos map[string]any

			decodificarRespuesta(t, respuesta, &datos)

			if len(datos) != 2 {
				t.Errorf(
					"Se esperaban 2 campos. Obtenidos: %d",
					len(datos),
				)
			}

			if datos["producto_id"] != float64(1) {
				t.Error("Identificador JSON incorrecto")
			}

			if datos["cantidad"] != float64(caso.esperado) {
				t.Error("Cantidad JSON incorrecta")
			}
		})
	}
}

// TestHTTPInventarioIntegridad verifica que las solicitudes
// invalidas no alteren las existencias.
func TestHTTPInventarioIntegridad(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	registrarStockPrueba(t, servidor, 1, 20)
	registrarStockPrueba(t, servidor, 2, 30)

	negativa := -10
	duplicada := 100

	verificarErrorInventario(
		t,
		servidor,
		http.MethodPost,
		"/inventario",
		SolicitudInventario{
			ProductoID: 1,
			Cantidad:   &duplicada,
		},
		http.StatusBadRequest,
	)

	verificarErrorInventario(
		t,
		servidor,
		http.MethodPut,
		"/inventario/1",
		SolicitudActualizarStock{
			Cantidad: &negativa,
		},
		http.StatusBadRequest,
	)

	verificarErrorInventario(
		t,
		servidor,
		http.MethodPost,
		"/inventario",
		SolicitudInventario{
			ProductoID: 3,
			Cantidad:   &negativa,
		},
		http.StatusBadRequest,
	)

	respuesta := ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPut,
		"/inventario/2",
		`{"cantidad":`,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"Los datos JSON del inventario no son validos",
	)

	datos1 := consultarStockPrueba(t, servidor, 1)
	datos2 := consultarStockPrueba(t, servidor, 2)

	verificarDatosInventario(t, datos1, 1, 20)
	verificarDatosInventario(t, datos2, 2, 30)

	registrarStockPrueba(t, servidor, 3, 50)

	datos3 := consultarStockPrueba(t, servidor, 3)

	verificarDatosInventario(t, datos3, 3, 50)
}

// TestHTTPInventarioExistenciasIndependientes verifica
// que actualizar un producto no modifique los demas.
func TestHTTPInventarioExistenciasIndependientes(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	cantidades := []int{20, 30, 50, 15}

	for i, cantidad := range cantidades {
		registrarStockPrueba(
			t, servidor, i+1, cantidad,
		)
	}

	actualizarStockPrueba(t, servidor, 2, 45)

	esperados := []int{20, 45, 50, 15}

	total := 0

	for i, cantidad := range esperados {
		datos := consultarStockPrueba(
			t, servidor, i+1,
		)

		verificarDatosInventario(
			t, datos, i+1, cantidad,
		)

		total += datos.Cantidad
	}

	if total != 130 {
		t.Errorf("Stock total esperado: 130. Obtenido: %d", total)
	}
}

// TestHTTPInventarioServidoresIndependientes verifica
// el aislamiento de datos entre servidores.
func TestHTTPInventarioServidoresIndependientes(t *testing.T) {
	servidor1 := NewServidor()
	servidor2 := NewServidor()

	prepararProductosInventario(t, servidor1)
	prepararProductosInventario(t, servidor2)

	registrarStockPrueba(t, servidor1, 1, 20)

	verificarErrorInventario(
		t,
		servidor2,
		http.MethodGet,
		"/inventario/1",
		nil,
		http.StatusNotFound,
	)

	registrarStockPrueba(t, servidor2, 1, 50)

	actualizarStockPrueba(t, servidor1, 1, 30)

	datos1 := consultarStockPrueba(t, servidor1, 1)
	datos2 := consultarStockPrueba(t, servidor2, 1)

	verificarDatosInventario(t, datos1, 1, 30)
	verificarDatosInventario(t, datos2, 1, 50)
}

// TestHTTPInventarioConsultasRepetidas verifica
// que las consultas no alteren las existencias.
func TestHTTPInventarioConsultasRepetidas(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	registrarStockPrueba(t, servidor, 1, 20)

	for i := 0; i < 10; i++ {
		datos := consultarStockPrueba(t, servidor, 1)

		verificarDatosInventario(t, datos, 1, 20)
	}
}

// TestHTTPInventarioCantidadMaxima verifica
// el mayor valor representable mediante int.
func TestHTTPInventarioCantidadMaxima(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	maxInt := int(^uint(0) >> 1)

	registrarStockPrueba(t, servidor, 1, maxInt)

	datos := consultarStockPrueba(t, servidor, 1)

	verificarDatosInventario(t, datos, 1, maxInt)

	registrarStockPrueba(t, servidor, 2, 0)

	datos = actualizarStockPrueba(
		t, servidor, 2, maxInt,
	)

	verificarDatosInventario(t, datos, 2, maxInt)

	datos = consultarStockPrueba(t, servidor, 2)

	verificarDatosInventario(t, datos, 2, maxInt)
}

// TestHTTPInventarioRelacionProductos verifica
// que las operaciones de inventario no alteren los productos.
func TestHTTPInventarioRelacionProductos(t *testing.T) {
	servidor := NewServidor()

	prepararProductosInventario(t, servidor)

	antes := listarProductosPrueba(t, servidor)

	registrarStockPrueba(t, servidor, 1, 20)
	registrarStockPrueba(t, servidor, 2, 30)
	registrarStockPrueba(t, servidor, 3, 50)
	registrarStockPrueba(t, servidor, 4, 15)

	actualizarStockPrueba(t, servidor, 2, 45)

	despues := listarProductosPrueba(t, servidor)

	verificarListadoProductos(
		t,
		despues,
		antes.Productos,
	)

	verificarListadoProductos(
		t,
		despues,
		[]string{
			"ID: 1 | Nombre: Ensalada Cesar | Precio: $5.50 | Categoria: Entradas",
			"ID: 2 | Nombre: Pollo a la plancha | Precio: $10.50 | Categoria: Platos fuertes",
			"ID: 3 | Nombre: Jugo de naranja | Precio: $3.00 | Categoria: Bebidas",
			"ID: 4 | Nombre: Tiramisu | Precio: $4.50 | Categoria: Postres",
		},
	)
}

// TestHTTPInventarioModulosIndependientes verifica
// la integridad de clientes, empleados e inventario.
func TestHTTPInventarioModulosIndependientes(t *testing.T) {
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

	prepararProductosInventario(t, servidor)

	registrarStockPrueba(t, servidor, 1, 20)

	actualizarStockPrueba(t, servidor, 1, 45)

	cliente := consultarClientePrueba(t, servidor, 1)

	verificarDatosCliente(
		t,
		cliente,
		1,
		"Ana Perez",
		"0991234567",
		"ana@example.com",
	)

	empleado := consultarEmpleadoPrueba(t, servidor, 1)

	verificarDatosEmpleado(
		t,
		empleado,
		1,
		"Juan Martinez",
		"Chef",
		850,
	)

	datos := consultarStockPrueba(t, servidor, 1)

	verificarDatosInventario(t, datos, 1, 45)
}
