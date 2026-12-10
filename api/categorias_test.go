package api

import (
	"fmt"
	"net/http"
	"testing"
)

// crearCategoriaPrueba registra una categoria mediante HTTP
// y verifica la respuesta exitosa.
func crearCategoriaPrueba(
	t *testing.T,
	servidor *Servidor,
	nombre string,
	descripcion string,
) {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/categorias",
		SolicitudCategoria{
			Nombre:      nombre,
			Descripcion: descripcion,
		},
	)

	verificarEstado(t, respuesta, http.StatusCreated)

	var datos map[string]string

	decodificarRespuesta(t, respuesta, &datos)

	if datos["mensaje"] != "Categoria creada correctamente" {
		t.Errorf("Mensaje incorrecto: %s", datos["mensaje"])
	}
}

// listarCategoriasPrueba obtiene el listado mediante HTTP.
func listarCategoriasPrueba(
	t *testing.T,
	servidor *Servidor,
) RespuestaCategorias {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/categorias",
		nil,
	)

	verificarEstado(t, respuesta, http.StatusOK)

	var datos RespuestaCategorias

	decodificarRespuesta(t, respuesta, &datos)

	return datos
}

// verificarListadoCategorias comprueba la cantidad,
// el contenido y el orden de las categorias.
func verificarListadoCategorias(
	t *testing.T,
	datos RespuestaCategorias,
	esperadas []string,
) {
	t.Helper()

	if datos.Cantidad != len(esperadas) {
		t.Errorf(
			"Cantidad esperada: %d. Obtenida: %d",
			len(esperadas),
			datos.Cantidad,
		)
	}

	if len(datos.Categorias) != len(esperadas) {
		t.Fatalf(
			"Longitud esperada: %d. Obtenida: %d",
			len(esperadas),
			len(datos.Categorias),
		)
	}

	for i, esperada := range esperadas {
		if datos.Categorias[i] != esperada {
			t.Errorf(
				"Categoria %d esperada: %s. Obtenida: %s",
				i+1,
				esperada,
				datos.Categorias[i],
			)
		}
	}
}

// verificarErrorCategoria comprueba que la respuesta
// contenga un mensaje JSON de error.
func verificarErrorCategoria(
	t *testing.T,
	servidor *Servidor,
	solicitud any,
) {
	t.Helper()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/categorias",
		solicitud,
	)

	verificarEstado(t, respuesta, http.StatusBadRequest)

	var datos RespuestaError

	decodificarRespuesta(t, respuesta, &datos)

	if datos.Error == "" {
		t.Error("Debe devolverse un mensaje de error")
	}
}

// TestHTTPCrearCategoria verifica la creacion exitosa.
func TestHTTPCrearCategoria(t *testing.T) {
	servidor := NewServidor()

	crearCategoriaPrueba(
		t,
		servidor,
		"Entradas",
		"Entradas y aperitivos del restaurante",
	)
}

// TestHTTPListarCategorias verifica el listado exitoso.
func TestHTTPListarCategorias(t *testing.T) {
	servidor := NewServidor()

	crearCategoriaPrueba(
		t,
		servidor,
		"Entradas",
		"Entradas y aperitivos del restaurante",
	)

	datos := listarCategoriasPrueba(t, servidor)

	verificarListadoCategorias(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Entradas | Descripcion: Entradas y aperitivos del restaurante",
		},
	)
}

// TestHTTPCrearCategoriasConsecutivas verifica
// la asignacion consecutiva de identificadores.
func TestHTTPCrearCategoriasConsecutivas(t *testing.T) {
	servidor := NewServidor()

	casos := []SolicitudCategoria{
		{
			Nombre:      "Entradas",
			Descripcion: "Entradas y aperitivos",
		},
		{
			Nombre:      "Platos fuertes",
			Descripcion: "Platos principales",
		},
		{
			Nombre:      "Bebidas",
			Descripcion: "Bebidas frias y calientes",
		},
		{
			Nombre:      "Postres",
			Descripcion: "Postres del restaurante",
		},
	}

	esperadas := make([]string, 0, len(casos))

	for i, caso := range casos {
		crearCategoriaPrueba(
			t,
			servidor,
			caso.Nombre,
			caso.Descripcion,
		)

		esperadas = append(
			esperadas,
			fmt.Sprintf(
				"ID: %d | Nombre: %s | Descripcion: %s",
				i+1,
				caso.Nombre,
				caso.Descripcion,
			),
		)
	}

	datos := listarCategoriasPrueba(t, servidor)

	verificarListadoCategorias(t, datos, esperadas)
}

// TestHTTPCrearCategoriaNombreInvalido verifica
// el rechazo de nombres incorrectos.
func TestHTTPCrearCategoriaNombreInvalido(t *testing.T) {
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

			verificarErrorCategoria(
				t,
				servidor,
				SolicitudCategoria{
					Nombre:      caso.valor,
					Descripcion: "Descripcion valida",
				},
			)
		})
	}
}

// TestHTTPCrearCategoriaDescripcionInvalida verifica
// el rechazo de descripciones vacias.
func TestHTTPCrearCategoriaDescripcionInvalida(t *testing.T) {
	casos := []struct {
		nombre string
		valor  string
	}{
		{"Descripcion vacia", ""},
		{"Solo espacios", "   "},
		{"Solo tabulaciones", "\t\t"},
		{"Solo saltos de linea", "\n\n"},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			verificarErrorCategoria(
				t,
				servidor,
				SolicitudCategoria{
					Nombre:      "Entradas",
					Descripcion: caso.valor,
				},
			)
		})
	}
}

// TestHTTPCrearCategoriaDuplicada verifica
// el rechazo de nombres repetidos.
func TestHTTPCrearCategoriaDuplicada(t *testing.T) {
	servidor := NewServidor()

	crearCategoriaPrueba(
		t,
		servidor,
		"Bebidas",
		"Bebidas del restaurante",
	)

	verificarErrorCategoria(
		t,
		servidor,
		SolicitudCategoria{
			Nombre:      "Bebidas",
			Descripcion: "Otra descripcion",
		},
	)

	datos := listarCategoriasPrueba(t, servidor)

	verificarListadoCategorias(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Bebidas | Descripcion: Bebidas del restaurante",
		},
	)
}

// TestHTTPCrearCategoriaDuplicadaMayusculas verifica
// la deteccion de duplicados sin distinguir mayusculas.
func TestHTTPCrearCategoriaDuplicadaMayusculas(t *testing.T) {
	casos := []struct {
		nombre string
		valor  string
	}{
		{"Mayusculas", "BEBIDAS"},
		{"Minusculas", "bebidas"},
		{"Combinacion", "BeBiDaS"},
		{"Espacios externos", "  Bebidas  "},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			crearCategoriaPrueba(
				t,
				servidor,
				"Bebidas",
				"Descripcion original",
			)

			verificarErrorCategoria(
				t,
				servidor,
				SolicitudCategoria{
					Nombre:      caso.valor,
					Descripcion: "Otra descripcion",
				},
			)

			datos := listarCategoriasPrueba(t, servidor)

			verificarListadoCategorias(
				t,
				datos,
				[]string{
					"ID: 1 | Nombre: Bebidas | Descripcion: Descripcion original",
				},
			)
		})
	}
}

// TestHTTPCrearCategoriaJSONMalformado verifica
// el rechazo de solicitudes JSON incorrectas.
func TestHTTPCrearCategoriaJSONMalformado(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{
			"Objeto incompleto",
			`{"nombre":"Entradas"`,
		},
		{
			"Texto sin formato JSON",
			`datos incorrectos`,
		},
		{
			"Coma incorrecta",
			`{"nombre":"Entradas",}`,
		},
		{
			"Valor incompleto",
			`{"descripcion":}`,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/categorias",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Los datos JSON de la categoria no son validos",
			)
		})
	}
}

// TestHTTPCrearCategoriaCuerpoVacio verifica
// el rechazo de solicitudes sin contenido.
func TestHTTPCrearCategoriaCuerpoVacio(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPost,
		"/categorias",
		"",
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"Los datos JSON de la categoria no son validos",
	)
}

// TestHTTPCrearCategoriaObjetoVacio verifica
// el rechazo de objetos sin campos obligatorios.
func TestHTTPCrearCategoriaObjetoVacio(t *testing.T) {
	servidor := NewServidor()

	verificarErrorCategoria(
		t,
		servidor,
		map[string]any{},
	)
}

// TestHTTPCrearCategoriaJSONNulo verifica
// el rechazo de un valor JSON null.
func TestHTTPCrearCategoriaJSONNulo(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPost,
		"/categorias",
		`null`,
	)

	verificarEstado(t, respuesta, http.StatusBadRequest)

	var datos RespuestaError

	decodificarRespuesta(t, respuesta, &datos)

	if datos.Error == "" {
		t.Error("Debe devolverse un mensaje de error")
	}
}

// TestHTTPCrearCategoriaCamposDesconocidos verifica
// el funcionamiento de DisallowUnknownFields.
func TestHTTPCrearCategoriaCamposDesconocidos(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/categorias",
		map[string]any{
			"nombre":      "Entradas",
			"descripcion": "Entradas del restaurante",
			"estado":      "activo",
		},
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"Los datos JSON de la categoria no son validos",
	)
}

// TestHTTPCrearCategoriaTiposIncorrectos verifica
// el rechazo de tipos JSON incompatibles.
func TestHTTPCrearCategoriaTiposIncorrectos(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{
			"Nombre numerico",
			`{"nombre":123,"descripcion":"Entradas"}`,
		},
		{
			"Descripcion numerica",
			`{"nombre":"Entradas","descripcion":123}`,
		},
		{
			"Nombre booleano",
			`{"nombre":true,"descripcion":"Entradas"}`,
		},
		{
			"Descripcion booleana",
			`{"nombre":"Entradas","descripcion":false}`,
		},
		{
			"Nombre como arreglo",
			`{"nombre":["Entradas"],"descripcion":"Entradas"}`,
		},
		{
			"Descripcion como objeto",
			`{"nombre":"Entradas","descripcion":{"texto":"Entradas"}}`,
		},
		{
			"Arreglo en lugar de objeto",
			`[]`,
		},
		{
			"Cadena en lugar de objeto",
			`"Entradas"`,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			respuesta := ejecutarSolicitudCruda(
				t,
				servidor,
				http.MethodPost,
				"/categorias",
				caso.cuerpo,
			)

			verificarRespuestaError(
				t,
				respuesta,
				http.StatusBadRequest,
				"Los datos JSON de la categoria no son validos",
			)
		})
	}
}

// TestHTTPCrearCategoriaCamposFaltantes verifica
// el rechazo de solicitudes incompletas.
func TestHTTPCrearCategoriaCamposFaltantes(t *testing.T) {
	casos := []struct {
		nombre string
		datos  map[string]any
	}{
		{
			"Sin nombre",
			map[string]any{
				"descripcion": "Entradas del restaurante",
			},
		},
		{
			"Sin descripcion",
			map[string]any{
				"nombre": "Entradas",
			},
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servidor := NewServidor()

			verificarErrorCategoria(
				t,
				servidor,
				caso.datos,
			)
		})
	}
}

// TestHTTPListarCategoriasSinRegistros verifica
// el comportamiento del listado cuando no hay categorias.
func TestHTTPListarCategoriasSinRegistros(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/categorias",
		nil,
	)

	verificarEstado(t, respuesta, http.StatusBadRequest)

	var datos RespuestaError

	decodificarRespuesta(t, respuesta, &datos)

	if datos.Error == "" {
		t.Error("Debe devolverse un mensaje de error")
	}
}

// TestHTTPCategoriaRespuestaJSON verifica
// la estructura y los tipos de la respuesta GET.
func TestHTTPCategoriaRespuestaJSON(t *testing.T) {
	servidor := NewServidor()

	crearCategoriaPrueba(
		t,
		servidor,
		"Entradas",
		"Entradas del restaurante",
	)

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodGet,
		"/categorias",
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

	listado, correcto := datos["categorias"].([]any)

	if !correcto {
		t.Fatal("El campo categorias debe ser un arreglo JSON")
	}

	if len(listado) != 1 {
		t.Fatalf(
			"Se esperaba una categoria. Obtenidas: %d",
			len(listado),
		)
	}

	esperado := "ID: 1 | Nombre: Entradas | Descripcion: Entradas del restaurante"

	if listado[0] != esperado {
		t.Errorf(
			"Categoria esperada: %s. Obtenida: %v",
			esperado,
			listado[0],
		)
	}
}

// TestHTTPCategoriaMensajeCreacion verifica
// la estructura de la respuesta POST.
func TestHTTPCategoriaMensajeCreacion(t *testing.T) {
	servidor := NewServidor()

	respuesta := ejecutarSolicitud(
		t,
		servidor,
		http.MethodPost,
		"/categorias",
		SolicitudCategoria{
			Nombre:      "Entradas",
			Descripcion: "Entradas del restaurante",
		},
	)

	verificarEstado(t, respuesta, http.StatusCreated)

	var datos map[string]string

	decodificarRespuesta(t, respuesta, &datos)

	if len(datos) != 1 {
		t.Error("La respuesta debe contener un solo campo")
	}

	if datos["mensaje"] != "Categoria creada correctamente" {
		t.Error("Mensaje de creacion incorrecto")
	}
}

// TestHTTPCategoriaCaracteresUnicode verifica
// el procesamiento de caracteres Unicode.
func TestHTTPCategoriaCaracteresUnicode(t *testing.T) {
	servidor := NewServidor()

	crearCategoriaPrueba(
		t,
		servidor,
		"Cafetería",
		"Café, té y bebidas de la región",
	)

	datos := listarCategoriasPrueba(t, servidor)

	verificarListadoCategorias(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Cafetería | Descripcion: Café, té y bebidas de la región",
		},
	)
}

// TestHTTPCategoriaNormalizacion verifica
// la eliminacion de espacios externos.
func TestHTTPCategoriaNormalizacion(t *testing.T) {
	servidor := NewServidor()

	crearCategoriaPrueba(
		t,
		servidor,
		"  Entradas  ",
		"  Entradas del restaurante  ",
	)

	datos := listarCategoriasPrueba(t, servidor)

	verificarListadoCategorias(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Entradas | Descripcion: Entradas del restaurante",
		},
	)
}

// TestHTTPListarCategoriasOrden verifica
// que se conserve el orden de registro.
func TestHTTPListarCategoriasOrden(t *testing.T) {
	servidor := NewServidor()

	crearCategoriaPrueba(
		t, servidor, "Postres", "Postres del restaurante",
	)

	crearCategoriaPrueba(
		t, servidor, "Entradas", "Entradas del restaurante",
	)

	crearCategoriaPrueba(
		t, servidor, "Bebidas", "Bebidas del restaurante",
	)

	datos := listarCategoriasPrueba(t, servidor)

	verificarListadoCategorias(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Postres | Descripcion: Postres del restaurante",
			"ID: 2 | Nombre: Entradas | Descripcion: Entradas del restaurante",
			"ID: 3 | Nombre: Bebidas | Descripcion: Bebidas del restaurante",
		},
	)
}

// TestHTTPCategoriaIntegridad verifica que las solicitudes
// invalidas no modifiquen registros ni consuman IDs.
func TestHTTPCategoriaIntegridad(t *testing.T) {
	servidor := NewServidor()

	crearCategoriaPrueba(
		t,
		servidor,
		"Entradas",
		"Descripcion original",
	)

	// Intento de registro duplicado.
	verificarErrorCategoria(
		t,
		servidor,
		SolicitudCategoria{
			Nombre:      "Entradas",
			Descripcion: "Descripcion modificada",
		},
	)

	// Intento de registro sin nombre.
	verificarErrorCategoria(
		t,
		servidor,
		SolicitudCategoria{
			Nombre:      "",
			Descripcion: "Descripcion valida",
		},
	)

	// Intento de registro sin descripcion.
	verificarErrorCategoria(
		t,
		servidor,
		SolicitudCategoria{
			Nombre:      "Bebidas",
			Descripcion: "",
		},
	)

	// Intento de registro con JSON incorrecto.
	respuesta := ejecutarSolicitudCruda(
		t,
		servidor,
		http.MethodPost,
		"/categorias",
		`{"nombre":`,
	)

	verificarRespuestaError(
		t,
		respuesta,
		http.StatusBadRequest,
		"Los datos JSON de la categoria no son validos",
	)

	// La categoria original debe conservar sus datos.
	datos := listarCategoriasPrueba(t, servidor)

	verificarListadoCategorias(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Entradas | Descripcion: Descripcion original",
		},
	)

	// El siguiente registro valido debe recibir el ID 2.
	crearCategoriaPrueba(
		t,
		servidor,
		"Bebidas",
		"Bebidas del restaurante",
	)

	datos = listarCategoriasPrueba(t, servidor)

	verificarListadoCategorias(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Entradas | Descripcion: Descripcion original",
			"ID: 2 | Nombre: Bebidas | Descripcion: Bebidas del restaurante",
		},
	)
}

// TestHTTPCategoriasServidoresIndependientes verifica
// que cada servidor mantenga sus propios registros.
func TestHTTPCategoriasServidoresIndependientes(t *testing.T) {
	servidor1 := NewServidor()
	servidor2 := NewServidor()

	crearCategoriaPrueba(
		t,
		servidor1,
		"Entradas",
		"Entradas del restaurante",
	)

	respuesta := ejecutarSolicitud(
		t,
		servidor2,
		http.MethodGet,
		"/categorias",
		nil,
	)

	verificarEstado(t, respuesta, http.StatusBadRequest)

	var errorRespuesta RespuestaError

	decodificarRespuesta(t, respuesta, &errorRespuesta)

	if errorRespuesta.Error == "" {
		t.Error("Debe devolverse un mensaje de error")
	}

	crearCategoriaPrueba(
		t,
		servidor2,
		"Bebidas",
		"Bebidas del restaurante",
	)

	datos1 := listarCategoriasPrueba(t, servidor1)
	datos2 := listarCategoriasPrueba(t, servidor2)

	verificarListadoCategorias(
		t,
		datos1,
		[]string{
			"ID: 1 | Nombre: Entradas | Descripcion: Entradas del restaurante",
		},
	)

	verificarListadoCategorias(
		t,
		datos2,
		[]string{
			"ID: 1 | Nombre: Bebidas | Descripcion: Bebidas del restaurante",
		},
	)
}

// TestHTTPCategoriaConsultasRepetidas verifica
// que las consultas no modifiquen los registros.
func TestHTTPCategoriaConsultasRepetidas(t *testing.T) {
	servidor := NewServidor()

	crearCategoriaPrueba(
		t,
		servidor,
		"Entradas",
		"Entradas del restaurante",
	)

	crearCategoriaPrueba(
		t,
		servidor,
		"Bebidas",
		"Bebidas del restaurante",
	)

	esperadas := []string{
		"ID: 1 | Nombre: Entradas | Descripcion: Entradas del restaurante",
		"ID: 2 | Nombre: Bebidas | Descripcion: Bebidas del restaurante",
	}

	for i := 0; i < 10; i++ {
		datos := listarCategoriasPrueba(t, servidor)

		verificarListadoCategorias(t, datos, esperadas)
	}
}

// TestHTTPCategoriaListadoActualizado verifica
// que los nuevos registros aparezcan en el listado.
func TestHTTPCategoriaListadoActualizado(t *testing.T) {
	servidor := NewServidor()

	crearCategoriaPrueba(
		t,
		servidor,
		"Entradas",
		"Entradas del restaurante",
	)

	primerListado := listarCategoriasPrueba(t, servidor)

	crearCategoriaPrueba(
		t,
		servidor,
		"Postres",
		"Postres del restaurante",
	)

	segundoListado := listarCategoriasPrueba(t, servidor)

	verificarListadoCategorias(
		t,
		primerListado,
		[]string{
			"ID: 1 | Nombre: Entradas | Descripcion: Entradas del restaurante",
		},
	)

	verificarListadoCategorias(
		t,
		segundoListado,
		[]string{
			"ID: 1 | Nombre: Entradas | Descripcion: Entradas del restaurante",
			"ID: 2 | Nombre: Postres | Descripcion: Postres del restaurante",
		},
	)
}

// TestHTTPCategoriaModulosIndependientes verifica
// la independencia entre categorias, clientes y empleados.
func TestHTTPCategoriaModulosIndependientes(t *testing.T) {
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

	crearCategoriaPrueba(
		t,
		servidor,
		"Entradas",
		"Entradas del restaurante",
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

	datos := listarCategoriasPrueba(t, servidor)

	verificarListadoCategorias(
		t,
		datos,
		[]string{
			"ID: 1 | Nombre: Entradas | Descripcion: Entradas del restaurante",
		},
	)
}
