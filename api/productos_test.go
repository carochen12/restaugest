package api

import (
	"fmt"
	"net/http"
	"testing"
)

// prepararCategoriasProductos registra las categorias
// necesarias para las pruebas HTTP de productos.
func prepararCategoriasProductos(
	t *testing.T,
	servidor *Servidor,
) {
	t.Helper()

	crearCategoriaPrueba(
		t, servidor,
		"Entradas",
		"Entradas del restaurante",
	)

	crearCategoriaPrueba(
		t, servidor,
		"Platos fuertes",
		"Platos principales",
	)

	crearCategoriaPrueba(
		t, servidor,
		"Bebidas",
		"Bebidas del restaurante",
	)

	crearCategoriaPrueba(
		t, servidor,
		"Postres",
		"Postres del restaurante",
	)
}

// agregarProductoPrueba registra un producto mediante HTTP.
func agregarProductoPrueba(
	t *testing.T,
	servidor *Servidor,
	nombre string,
	precio float64,
	categoriaID int,
) {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/productos",
		SolicitudProducto{
			Nombre:      nombre,
			Precio:      precio,
			CategoriaID: categoriaID,
		},
	)

	verificarEstado(t, respuesta, http.StatusCreated)

	var datos map[string]string

	decodificarRespuesta(t, respuesta, &datos)

	if datos["mensaje"] != "Producto agregado correctamente" {
		t.Errorf("Mensaje incorrecto: %s", datos["mensaje"])
	}
}

// listarProductosPrueba recupera los productos mediante HTTP.
func listarProductosPrueba(
	t *testing.T,
	servidor *Servidor,
) RespuestaProductos {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/productos",
		nil,
	)

	verificarEstado(t, respuesta, http.StatusOK)

	var datos RespuestaProductos

	decodificarRespuesta(t, respuesta, &datos)

	return datos
}

// verificarListadoProductos comprueba la cantidad,
// el contenido y el orden de los productos.
func verificarListadoProductos(
	t *testing.T,
	datos RespuestaProductos,
	esperados []string,
) {
	t.Helper()

	if datos.Cantidad != len(esperados) {
		t.Errorf(
			"Cantidad esperada: %d. Obtenida: %d",
			len(esperados),
			datos.Cantidad,
		)
	}

	if len(datos.Productos) != len(esperados) {
		t.Fatalf(
			"Longitud esperada: %d. Obtenida: %d",
			len(esperados),
			len(datos.Productos),
		)
	}

	for i, esperado := range esperados {
		if datos.Productos[i] != esperado {
			t.Errorf(
				"Producto %d esperado: %s. Obtenido: %s",
				i+1,
				esperado,
				datos.Productos[i],
			)
		}
	}
}

// verificarErrorProducto comprueba las respuestas
// correspondientes a solicitudes invalidas.
func verificarErrorProducto(
	t *testing.T,
	servidor *Servidor,
	solicitud any,
) {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/productos",
		solicitud,
	)

	verificarEstado(t, respuesta, http.StatusBadRequest)

	var datos RespuestaError

	decodificarRespuesta(t, respuesta, &datos)

	if datos.Error == "" {
		t.Error("Debe devolverse un mensaje de error")
	}
}

// TestHTTPAgregarProducto verifica el registro exitoso.
func TestHTTPAgregarProducto(t *testing.T) {
	servidor := NewServidor()

	prepararCategoriasProductos(t, servidor)

	agregarProductoPrueba(
		t, servidor,
		"Ensalada Cesar",
		5.50,
		1,
	)
}

// TestHTTPListarProductos verifica el listado exitoso.
func TestHTTPListarProductos(t *testing.T) {
	servidor := NewServidor()

	prepararCategoriasProductos(t, servidor)

	agregarProductoPrueba(
		t, servidor,
		"Ensalada Cesar",
		5.50,
		1,
	)

	datos := listarProductosPrueba(t, servidor)

	verificarListadoProductos(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Ensalada Cesar | Precio: $5.50 | Categoria: Entradas",
		},
	)
}

// TestHTTPAgregarProductosConsecutivos verifica
// el registro de multiples productos.
func TestHTTPAgregarProductosConsecutivos(t *testing.T) {
	servidor := NewServidor()

	prepararCategoriasProductos(t, servidor)

	casos := []struct {
		nombre      string
		precio      float64
		categoriaID int
		categoria   string
	}{
		{"Ensalada Cesar", 5.50, 1, "Entradas"},
		{"Pollo a la plancha", 10.50, 2, "Platos fuertes"},
		{"Jugo de naranja", 3.00, 3, "Bebidas"},
		{"Tiramisu", 4.50, 4, "Postres"},
	}

	esperados := make([]string, 0, len(casos))

	for i, caso := range casos {
		agregarProductoPrueba(
			t,
			servidor,
			caso.nombre,
			caso.precio,
			caso.categoriaID,
		)

		esperados = append(
			esperados,
			fmt.Sprintf(
				"ID: %d | Nombre: %s | Precio: $%.2f | Categoria: %s",
				i+1,
				caso.nombre,
				caso.precio,
				caso.categoria,
			),
		)
	}

	datos := listarProductosPrueba(t, servidor)

	verificarListadoProductos(t, datos, esperados)
}

// TestHTTPAgregarProductoNombreInvalido verifica
// el rechazo de nombres incorrectos.
func TestHTTPAgregarProductoNombreInvalido(t *testing.T) {
	casos := []struct {
		nombre string
		valor  string
	}{
		{"Nombre vacio", ""},
		{"Solo espacios", "   "},
		{"Solo numeros", "12345"},
		{"Solo simbolos", "@#$%"},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			prepararCategoriasProductos(t, servidor)

			verificarErrorProducto(
				t,
				servidor,
				SolicitudProducto{
					Nombre:      caso.valor,
					Precio:      5.50,
					CategoriaID: 1,
				},
			)
		})
	}
}

// TestHTTPAgregarProductoPrecioInvalido verifica
// el rechazo de precios no positivos.
func TestHTTPAgregarProductoPrecioInvalido(t *testing.T) {
	casos := []struct {
		nombre string
		precio float64
	}{
		{"Precio cero", 0},
		{"Precio negativo", -5},
		{"Precio decimal negativo", -0.50},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			prepararCategoriasProductos(t, servidor)

			verificarErrorProducto(
				t,
				servidor,
				SolicitudProducto{
					Nombre:      "Ensalada Cesar",
					Precio:      caso.precio,
					CategoriaID: 1,
				},
			)
		})
	}
}

// TestHTTPAgregarProductoPrecioDecimal verifica
// el registro de precios decimales positivos.
func TestHTTPAgregarProductoPrecioDecimal(t *testing.T) {
	servidor := NewServidor()

	prepararCategoriasProductos(t, servidor)

	agregarProductoPrueba(
		t, servidor,
		"Ensalada Cesar",
		5.75,
		1,
	)

	agregarProductoPrueba(
		t, servidor,
		"Salsa especial",
		0.25,
		1,
	)

	datos := listarProductosPrueba(t, servidor)

	verificarListadoProductos(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Ensalada Cesar | Precio: $5.75 | Categoria: Entradas",
			"ID: 2 | Nombre: Salsa especial | Precio: $0.25 | Categoria: Entradas",
		},
	)
}

// TestHTTPAgregarProductoCategoriaInvalida verifica
// el rechazo de identificadores de categoria incorrectos.
func TestHTTPAgregarProductoCategoriaInvalida(t *testing.T) {
	casos := []struct {
		nombre string
		id     int
	}{
		{"Categoria inexistente", 99},
		{"Categoria cero", 0},
		{"Categoria negativa", -1},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			prepararCategoriasProductos(t, servidor)

			verificarErrorProducto(
				t,
				servidor,
				SolicitudProducto{
					Nombre:      "Ensalada Cesar",
					Precio:      5.50,
					CategoriaID: caso.id,
				},
			)
		})
	}
}

// TestHTTPAgregarProductoSinCategorias verifica
// la dependencia entre productos y categorias.
func TestHTTPAgregarProductoSinCategorias(t *testing.T) {
	servidor := NewServidor()

	verificarErrorProducto(
		t,
		servidor,
		SolicitudProducto{
			Nombre:      "Ensalada Cesar",
			Precio:      5.50,
			CategoriaID: 1,
		},
	)

	crearCategoriaPrueba(
		t, servidor,
		"Entradas",
		"Entradas del restaurante",
	)

	agregarProductoPrueba(
		t, servidor,
		"Ensalada Cesar",
		5.50,
		1,
	)

	datos := listarProductosPrueba(t, servidor)

	verificarListadoProductos(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Ensalada Cesar | Precio: $5.50 | Categoria: Entradas",
		},
	)
}

// TestHTTPAgregarProductoDuplicado verifica
// el rechazo de productos repetidos.
func TestHTTPAgregarProductoDuplicado(t *testing.T) {
	servidor := NewServidor()

	prepararCategoriasProductos(t, servidor)

	agregarProductoPrueba(
		t, servidor,
		"Ensalada Cesar",
		5.50,
		1,
	)

	verificarErrorProducto(
		t,
		servidor,
		SolicitudProducto{
			Nombre:      "Ensalada Cesar",
			Precio:      8.50,
			CategoriaID: 1,
		},
	)

	datos := listarProductosPrueba(t, servidor)

	verificarListadoProductos(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Ensalada Cesar | Precio: $5.50 | Categoria: Entradas",
		},
	)
}

// TestHTTPAgregarProductoDuplicadoMayusculas verifica
// duplicados sin distinguir mayusculas y minusculas.
func TestHTTPAgregarProductoDuplicadoMayusculas(t *testing.T) {
	casos := []struct {
		nombre string
		valor  string
	}{
		{"Mayusculas", "ENSALADA CESAR"},
		{"Minusculas", "ensalada cesar"},
		{"Combinacion", "EnSaLaDa CeSaR"},
		{"Espacios externos", "  Ensalada Cesar  "},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			prepararCategoriasProductos(t, servidor)

			agregarProductoPrueba(
				t, servidor,
				"Ensalada Cesar",
				5.50,
				1,
			)

			verificarErrorProducto(
				t,
				servidor,
				SolicitudProducto{
					Nombre:      caso.valor,
					Precio:      8.50,
					CategoriaID: 1,
				},
			)

			datos := listarProductosPrueba(t, servidor)

			verificarListadoProductos(
				t,
				datos,
				[]string{
					"ID: 1 | Nombre: Ensalada Cesar | Precio: $5.50 | Categoria: Entradas",
				},
			)
		})
	}
}

// TestHTTPAgregarProductoJSONMalformado verifica
// el rechazo de solicitudes JSON incorrectas.
func TestHTTPAgregarProductoJSONMalformado(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{
			"Objeto incompleto",
			`{"nombre":"Ensalada Cesar"`,
		},
		{
			"Texto sin formato JSON",
			`datos incorrectos`,
		},
		{
			"Coma incorrecta",
			`{"nombre":"Ensalada Cesar",}`,
		},
		{
			"Valor incompleto",
			`{"precio":}`,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/productos",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Los datos JSON del producto no son validos",
			)
		})
	}
}

// TestHTTPAgregarProductoCuerpoVacio verifica
// el rechazo de solicitudes sin contenido.
func TestHTTPAgregarProductoCuerpoVacio(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPost,
		"/productos",
		"",
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"Los datos JSON del producto no son validos",
	)
}

// TestHTTPAgregarProductoObjetoVacio verifica
// el rechazo de objetos sin campos obligatorios.
func TestHTTPAgregarProductoObjetoVacio(t *testing.T) {
	servidor := NewServidor()

	prepararCategoriasProductos(t, servidor)

	verificarErrorProducto(
		t,
		servidor,
		map[string]any{},
	)
}

// TestHTTPAgregarProductoJSONNulo verifica
// el rechazo de un valor JSON null.
func TestHTTPAgregarProductoJSONNulo(t *testing.T) {
	servidor := NewServidor()

	prepararCategoriasProductos(t, servidor)

	respuesta := ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPost,
		"/productos",
		`null`,
	)

	verificarEstado(t, respuesta, http.StatusBadRequest)

	var datos RespuestaError

	decodificarRespuesta(t, respuesta, &datos)

	if datos.Error == "" {
		t.Error("Debe devolverse un mensaje de error")
	}
}

// TestHTTPAgregarProductoCamposDesconocidos verifica
// el funcionamiento de DisallowUnknownFields.
func TestHTTPAgregarProductoCamposDesconocidos(t *testing.T) {
	servidor := NewServidor()

	prepararCategoriasProductos(t, servidor)

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/productos",
		map[string]any{
			"nombre":       "Ensalada Cesar",
			"precio":       5.50,
			"categoria_id": 1,
			"estado":       "activo",
		},
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"Los datos JSON del producto no son validos",
	)
}

// TestHTTPAgregarProductoTiposIncorrectos verifica
// el rechazo de tipos JSON incompatibles.
func TestHTTPAgregarProductoTiposIncorrectos(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{
			"Nombre numerico",
			`{"nombre":123,"precio":5.50,"categoria_id":1}`,
		},
		{
			"Nombre booleano",
			`{"nombre":true,"precio":5.50,"categoria_id":1}`,
		},
		{
			"Precio como cadena",
			`{"nombre":"Ensalada","precio":"5.50","categoria_id":1}`,
		},
		{
			"Precio booleano",
			`{"nombre":"Ensalada","precio":true,"categoria_id":1}`,
		},
		{
			"Precio como arreglo",
			`{"nombre":"Ensalada","precio":[5.50],"categoria_id":1}`,
		},
		{
			"Categoria como cadena",
			`{"nombre":"Ensalada","precio":5.50,"categoria_id":"1"}`,
		},
		{
			"Categoria decimal",
			`{"nombre":"Ensalada","precio":5.50,"categoria_id":1.5}`,
		},
		{
			"Categoria booleana",
			`{"nombre":"Ensalada","precio":5.50,"categoria_id":true}`,
		},
		{
			"Arreglo en lugar de objeto",
			`[]`,
		},
		{
			"Cadena en lugar de objeto",
			`"Ensalada"`,
		},
		{
			"Precio fuera de rango",
			`{"nombre":"Ensalada","precio":1e309,"categoria_id":1}`,
		},
		{
			"Categoria fuera de rango",
			`{"nombre":"Ensalada","precio":5.50,"categoria_id":999999999999999999999999}`,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/productos",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Los datos JSON del producto no son validos",
			)
		})
	}
}

// TestHTTPAgregarProductoCamposFaltantes verifica
// el rechazo de solicitudes incompletas.
func TestHTTPAgregarProductoCamposFaltantes(t *testing.T) {
	casos := []struct {
		nombre string
		datos  map[string]any
	}{
		{
			"Sin nombre",
			map[string]any{
				"precio":       5.50,
				"categoria_id": 1,
			},
		},
		{
			"Sin precio",
			map[string]any{
				"nombre":       "Ensalada Cesar",
				"categoria_id": 1,
			},
		},
		{
			"Sin categoria",
			map[string]any{
				"nombre": "Ensalada Cesar",
				"precio": 5.50,
			},
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			prepararCategoriasProductos(t, servidor)

			verificarErrorProducto(
				t,
				servidor,
				caso.datos,
			)
		})
	}
}

// TestHTTPListarProductosSinRegistros verifica
// el comportamiento del listado vacio.
func TestHTTPListarProductosSinRegistros(t *testing.T) {
	servidor := NewServidor()

	prepararCategoriasProductos(t, servidor)

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/productos",
		nil,
	)

	verificarEstado(t, respuesta, http.StatusBadRequest)

	var datos RespuestaError

	decodificarRespuesta(t, respuesta, &datos)

	if datos.Error == "" {
		t.Error("Debe devolverse un mensaje de error")
	}
}

// TestHTTPProductoRespuestaJSON verifica
// la estructura y los tipos de la respuesta GET.
func TestHTTPProductoRespuestaJSON(t *testing.T) {
	servidor := NewServidor()

	prepararCategoriasProductos(t, servidor)

	agregarProductoPrueba(
		t, servidor,
		"Ensalada Cesar",
		5.50,
		1,
	)

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/productos",
		nil,
	)

	verificarEstado(t, respuesta, http.StatusOK)

	var datos map[string]any

	decodificarRespuesta(t, respuesta, &datos)

	if len(datos) != 2 {
		t.Errorf(
			"Se esperaban 2 campos JSON. Obtenidos: %d",
			len(datos),
		)
	}

	if datos["cantidad"] != float64(1) {
		t.Error("Cantidad JSON incorrecta")
	}

	listado, correcto := datos["productos"].([]any)

	if !correcto {
		t.Fatal("El campo productos debe ser un arreglo JSON")
	}

	if len(listado) != 1 {
		t.Fatalf(
			"Se esperaba un producto. Obtenidos: %d",
			len(listado),
		)
	}

	esperado := "ID: 1 | Nombre: Ensalada Cesar | Precio: $5.50 | Categoria: Entradas"

	if listado[0] != esperado {
		t.Errorf(
			"Producto esperado: %s. Obtenido: %v",
			esperado,
			listado[0],
		)
	}
}

// TestHTTPProductoMensajeRegistro verifica
// la estructura de la respuesta POST.
func TestHTTPProductoMensajeRegistro(t *testing.T) {
	servidor := NewServidor()

	prepararCategoriasProductos(t, servidor)

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/productos",
		SolicitudProducto{
			Nombre:      "Ensalada Cesar",
			Precio:      5.50,
			CategoriaID: 1,
		},
	)

	verificarEstado(t, respuesta, http.StatusCreated)

	var datos map[string]string

	decodificarRespuesta(t, respuesta, &datos)

	if len(datos) != 1 {
		t.Error("La respuesta debe contener un solo campo")
	}

	if datos["mensaje"] != "Producto agregado correctamente" {
		t.Error("Mensaje de registro incorrecto")
	}
}

// TestHTTPProductoCaracteresUnicode verifica
// el procesamiento de caracteres Unicode.
func TestHTTPProductoCaracteresUnicode(t *testing.T) {
	servidor := NewServidor()

	prepararCategoriasProductos(t, servidor)

	agregarProductoPrueba(
		t, servidor,
		"Café con leche",
		2.50,
		3,
	)

	datos := listarProductosPrueba(t, servidor)

	verificarListadoProductos(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Café con leche | Precio: $2.50 | Categoria: Bebidas",
		},
	)
}

// TestHTTPProductoNormalizacion verifica
// la eliminacion de espacios externos.
func TestHTTPProductoNormalizacion(t *testing.T) {
	servidor := NewServidor()

	prepararCategoriasProductos(t, servidor)

	agregarProductoPrueba(
		t, servidor,
		"  Ensalada Cesar  ",
		5.50,
		1,
	)

	datos := listarProductosPrueba(t, servidor)

	verificarListadoProductos(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Ensalada Cesar | Precio: $5.50 | Categoria: Entradas",
		},
	)
}

// TestHTTPListarProductosOrden verifica
// que se conserve el orden de registro.
func TestHTTPListarProductosOrden(t *testing.T) {
	servidor := NewServidor()

	prepararCategoriasProductos(t, servidor)

	agregarProductoPrueba(
		t, servidor, "Tiramisu", 4.50, 4,
	)

	agregarProductoPrueba(
		t, servidor, "Ensalada Cesar", 5.50, 1,
	)

	agregarProductoPrueba(
		t, servidor, "Jugo de naranja", 3.00, 3,
	)

	datos := listarProductosPrueba(t, servidor)

	verificarListadoProductos(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Tiramisu | Precio: $4.50 | Categoria: Postres",
			"ID: 2 | Nombre: Ensalada Cesar | Precio: $5.50 | Categoria: Entradas",
			"ID: 3 | Nombre: Jugo de naranja | Precio: $3.00 | Categoria: Bebidas",
		},
	)
}

// TestHTTPProductoIntegridad verifica que las solicitudes
// invalidas no modifiquen registros ni consuman IDs.
func TestHTTPProductoIntegridad(t *testing.T) {
	servidor := NewServidor()

	prepararCategoriasProductos(t, servidor)

	agregarProductoPrueba(
		t, servidor,
		"Ensalada Cesar",
		5.50,
		1,
	)

	casos := []SolicitudProducto{
		{
			Nombre:      "Ensalada Cesar",
			Precio:      8.50,
			CategoriaID: 1,
		},
		{
			Nombre:      "",
			Precio:      5.50,
			CategoriaID: 1,
		},
		{
			Nombre:      "Sopa",
			Precio:      -5.00,
			CategoriaID: 1,
		},
		{
			Nombre:      "Hamburguesa",
			Precio:      7.50,
			CategoriaID: 99,
		},
	}

	for _, caso := range casos {
		verificarErrorProducto(
			t,
			servidor,
			caso,
		)
	}

	respuesta := ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPost,
		"/productos",
		`{"nombre":`,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"Los datos JSON del producto no son validos",
	)

	datos := listarProductosPrueba(t, servidor)

	verificarListadoProductos(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Ensalada Cesar | Precio: $5.50 | Categoria: Entradas",
		},
	)

	agregarProductoPrueba(
		t, servidor,
		"Jugo de naranja",
		3.00,
		3,
	)

	datos = listarProductosPrueba(t, servidor)

	verificarListadoProductos(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Ensalada Cesar | Precio: $5.50 | Categoria: Entradas",
			"ID: 2 | Nombre: Jugo de naranja | Precio: $3.00 | Categoria: Bebidas",
		},
	)
}

// TestHTTPProductosServidoresIndependientes verifica
// que cada servidor conserve sus propios productos.
func TestHTTPProductosServidoresIndependientes(t *testing.T) {
	servidor1 := NewServidor()
	servidor2 := NewServidor()

	prepararCategoriasProductos(t, servidor1)
	prepararCategoriasProductos(t, servidor2)

	agregarProductoPrueba(
		t, servidor1,
		"Ensalada Cesar",
		5.50,
		1,
	)

	respuesta := ejecutarSolicitud(
		t,
		servidor2,
		http.MethodGet,
		"/productos",
		nil,
	)

	verificarEstado(t, respuesta, http.StatusBadRequest)

	var errorRespuesta RespuestaError

	decodificarRespuesta(t, respuesta, &errorRespuesta)

	if errorRespuesta.Error == "" {
		t.Error("Debe devolverse un mensaje de error")
	}

	agregarProductoPrueba(
		t, servidor2,
		"Tiramisu",
		4.50,
		4,
	)

	datos1 := listarProductosPrueba(t, servidor1)
	datos2 := listarProductosPrueba(t, servidor2)

	verificarListadoProductos(
		t,
		datos1,
		[]string{
			"ID: 1 | Nombre: Ensalada Cesar | Precio: $5.50 | Categoria: Entradas",
		},
	)

	verificarListadoProductos(
		t,
		datos2,
		[]string{
			"ID: 1 | Nombre: Tiramisu | Precio: $4.50 | Categoria: Postres",
		},
	)
}

// TestHTTPProductoConsultasRepetidas verifica
// que las consultas no modifiquen los registros.
func TestHTTPProductoConsultasRepetidas(t *testing.T) {
	servidor := NewServidor()

	prepararCategoriasProductos(t, servidor)

	agregarProductoPrueba(
		t, servidor, "Ensalada Cesar", 5.50, 1,
	)

	agregarProductoPrueba(
		t, servidor, "Tiramisu", 4.50, 4,
	)

	esperados := []string{
		"ID: 1 | Nombre: Ensalada Cesar | Precio: $5.50 | Categoria: Entradas",
		"ID: 2 | Nombre: Tiramisu | Precio: $4.50 | Categoria: Postres",
	}

	for i := 0; i < 10; i++ {
		datos := listarProductosPrueba(t, servidor)

		verificarListadoProductos(
			t,
			datos,
			esperados,
		)
	}
}

// TestHTTPProductoListadoActualizado verifica
// que los nuevos productos aparezcan en el listado.
func TestHTTPProductoListadoActualizado(t *testing.T) {
	servidor := NewServidor()

	prepararCategoriasProductos(t, servidor)

	agregarProductoPrueba(
		t, servidor, "Ensalada Cesar", 5.50, 1,
	)

	primerListado := listarProductosPrueba(t, servidor)

	agregarProductoPrueba(
		t, servidor, "Tiramisu", 4.50, 4,
	)

	segundoListado := listarProductosPrueba(t, servidor)

	verificarListadoProductos(
		t,
		primerListado,
		[]string{
			"ID: 1 | Nombre: Ensalada Cesar | Precio: $5.50 | Categoria: Entradas",
		},
	)

	verificarListadoProductos(
		t,
		segundoListado,
		[]string{
			"ID: 1 | Nombre: Ensalada Cesar | Precio: $5.50 | Categoria: Entradas",
			"ID: 2 | Nombre: Tiramisu | Precio: $4.50 | Categoria: Postres",
		},
	)
}

// TestHTTPProductoRelacionCategorias verifica
// la relacion entre productos y sus categorias.
func TestHTTPProductoRelacionCategorias(t *testing.T) {
	servidor := NewServidor()

	prepararCategoriasProductos(t, servidor)

	agregarProductoPrueba(
		t, servidor, "Ensalada Cesar", 5.50, 1,
	)

	agregarProductoPrueba(
		t, servidor, "Sopa de verduras", 4.00, 1,
	)

	agregarProductoPrueba(
		t, servidor, "Jugo de naranja", 3.00, 3,
	)

	datos := listarProductosPrueba(t, servidor)

	verificarListadoProductos(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Ensalada Cesar | Precio: $5.50 | Categoria: Entradas",
			"ID: 2 | Nombre: Sopa de verduras | Precio: $4.00 | Categoria: Entradas",
			"ID: 3 | Nombre: Jugo de naranja | Precio: $3.00 | Categoria: Bebidas",
		},
	)

	categorias := listarCategoriasPrueba(t, servidor)

	verificarListadoCategorias(
		t,
		categorias,
		[]string{
			"ID: 1 | Nombre: Entradas | Descripcion: Entradas del restaurante",
			"ID: 2 | Nombre: Platos fuertes | Descripcion: Platos principales",
			"ID: 3 | Nombre: Bebidas | Descripcion: Bebidas del restaurante",
			"ID: 4 | Nombre: Postres | Descripcion: Postres del restaurante",
		},
	)
}

// TestHTTPProductoModulosIndependientes verifica
// la integridad de clientes, empleados y productos.
func TestHTTPProductoModulosIndependientes(t *testing.T) {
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

	prepararCategoriasProductos(t, servidor)

	agregarProductoPrueba(
		t, servidor,
		"Ensalada Cesar",
		5.50,
		1,
	)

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

	datos := listarProductosPrueba(t, servidor)

	verificarListadoProductos(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Ensalada Cesar | Precio: $5.50 | Categoria: Entradas",
		},
	)
}
