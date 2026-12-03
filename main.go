
package main

import (
	"fmt"
	"time"

	"restaugest/categorias"
	"restaugest/clientes"
	"restaugest/empleados"
	"restaugest/inventario"
	"restaugest/pagos"
	"restaugest/pedidos"
	"restaugest/productos"
	"restaugest/reportes"
)

// main integra los ocho modulos del sistema RestauGest.
func main() {
	fmt.Println("=== RESTAUGEST ===")
	fmt.Println("Sistema de Gestion de Restaurantes")

	gestorClientes := demostrarClientes()

	demostrarEmpleados()

	gestorCategorias := demostrarCategorias()

	gestorProductos := demostrarProductos(gestorCategorias)

	gestorInventario := demostrarInventario(gestorProductos)

	gestorPedidos := demostrarPedidos(
		gestorClientes,
		gestorProductos,
		gestorInventario,
	)

	gestorPagos := demostrarPagos(gestorPedidos)

	demostrarReportes(gestorPagos)

	fmt.Println("\n========== FIN DE LA DEMOSTRACION ==========")
	fmt.Println("Los ocho modulos de RestauGest han sido integrados.")
}

// ==================================================
// FUNCIONES AUXILIARES
// ==================================================

// mostrarResultado centraliza la presentacion de operaciones.
func mostrarResultado(err error, mensaje string) {
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println(mensaje)
	}
}

// mostrarErrorEsperado comprueba el rechazo de datos invalidos.
func mostrarErrorEsperado(err error) {
	if err != nil {
		fmt.Println("Error esperado:", err)
	} else {
		fmt.Println("FALLO: la operacion debio ser rechazada")
	}
}

// mostrarListado presenta los registros de cada modulo.
func mostrarListado(listado []string, err error) {
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	for _, datos := range listado {
		fmt.Println(datos)
	}
}

// ==================================================
// MODULO 1: CLIENTES
// ==================================================

// demostrarClientes comprueba el modulo y devuelve
// el gestor para reutilizarlo en pedidos.
func demostrarClientes() *clientes.GestorClientes {
	fmt.Println("\n========== MODULO CLIENTES ==========")

	gestor := clientes.NewGestorClientes()

	fmt.Println("\n--- Registro de clientes ---")

	mostrarResultado(
		gestor.RegistrarCliente("Ana Perez", "0991234567", "ana@gmail.com"),
		"Cliente registrado correctamente.",
	)

	mostrarResultado(
		gestor.RegistrarCliente("Carlos Lopez", "0987654321", "carlos@gmail.com"),
		"Cliente registrado correctamente.",
	)

	fmt.Println("\n--- Consulta de clientes ---")

	for _, id := range []int{1, 2} {
		datos, err := gestor.ConsultarCliente(id)

		if err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Println(datos)
		}
	}

	fmt.Println("\n--- Actualizacion de cliente ---")

	cliente, err := gestor.ObtenerCliente(1)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		if err := cliente.SetNombre("Ana Maria Perez"); err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Println("Nombre actualizado:", cliente.Nombre())
		}
	}

	fmt.Println("\n--- Pruebas de manejo de errores ---")

	mostrarErrorEsperado(
		gestor.RegistrarCliente("12345", "0999999999", "cliente@gmail.com"),
	)

	mostrarErrorEsperado(
		gestor.RegistrarCliente("Maria Torres", "ABC1234567", "maria@gmail.com"),
	)

	mostrarErrorEsperado(
		gestor.RegistrarCliente("Maria Torres", "0999999999", "correo-invalido"),
	)

	_, err = gestor.ConsultarCliente(99)
	mostrarErrorEsperado(err)

	cliente, err = gestor.ObtenerCliente(1)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		mostrarErrorEsperado(cliente.SetNombre(""))
		fmt.Println("Nombre conservado:", cliente.Nombre())
	}

	return gestor
}

// ==================================================
// MODULO 2: EMPLEADOS
// ==================================================

// demostrarEmpleados comprueba las operaciones
// y validaciones del modulo de empleados.
func demostrarEmpleados() {
	fmt.Println("\n========== MODULO EMPLEADOS ==========")

	gestor := empleados.NewGestorEmpleados()

	fmt.Println("\n--- Registro de empleados ---")

	mostrarResultado(
		gestor.RegistrarEmpleado("Juan Martinez", "Chef", 850.00),
		"Empleado registrado correctamente.",
	)

	mostrarResultado(
		gestor.RegistrarEmpleado("Laura Gomez", "Mesera", 550.00),
		"Empleado registrado correctamente.",
	)

	fmt.Println("\n--- Consulta de empleados ---")

	for _, id := range []int{1, 2} {
		datos, err := gestor.ConsultarEmpleado(id)

		if err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Println(datos)
		}
	}

	fmt.Println("\n--- Actualizacion de empleado ---")

	empleado, err := gestor.ObtenerEmpleado(1)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		if err := empleado.SetCargo("Chef Ejecutivo"); err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Println("Cargo actualizado:", empleado.Cargo())
		}

		if err := empleado.SetSalario(1000.00); err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Printf("Salario actualizado: $%.2f\n", empleado.Salario())
		}
	}

	fmt.Println("\n--- Pruebas de manejo de errores ---")

	mostrarErrorEsperado(
		gestor.RegistrarEmpleado("12345", "Cocinero", 600.00),
	)

	mostrarErrorEsperado(
		gestor.RegistrarEmpleado("Pedro Ruiz", "", 600.00),
	)

	mostrarErrorEsperado(
		gestor.RegistrarEmpleado("Pedro Ruiz", "Cocinero", -500.00),
	)

	_, err = gestor.ConsultarEmpleado(99)
	mostrarErrorEsperado(err)

	empleado, err = gestor.ObtenerEmpleado(1)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		mostrarErrorEsperado(empleado.SetSalario(-100.00))
		fmt.Printf("Salario conservado: $%.2f\n", empleado.Salario())
	}
}

// ==================================================
// MODULO 3: CATEGORIAS
// ==================================================

// demostrarCategorias comprueba el modulo y devuelve
// el gestor para reutilizarlo en productos.
func demostrarCategorias() *categorias.GestorCategorias {
	fmt.Println("\n========== MODULO CATEGORIAS ==========")

	gestor := categorias.NewGestorCategorias()

	fmt.Println("\n--- Creacion de categorias ---")

	mostrarResultado(
		gestor.CrearCategoria("Entradas", "Platos ligeros para iniciar la comida"),
		"Categoria creada correctamente.",
	)

	mostrarResultado(
		gestor.CrearCategoria("Platos fuertes", "Platos principales del restaurante"),
		"Categoria creada correctamente.",
	)

	mostrarResultado(
		gestor.CrearCategoria("Bebidas", "Bebidas frias y calientes"),
		"Categoria creada correctamente.",
	)

	mostrarResultado(
		gestor.CrearCategoria("Postres", "Preparaciones dulces"),
		"Categoria creada correctamente.",
	)

	fmt.Println("\n--- Listado de categorias ---")

	mostrarListado(gestor.ListarCategorias())

	fmt.Println("\n--- Actualizacion de categoria ---")

	err := gestor.ActualizarCategoria(
		3,
		"Bebidas",
		"Bebidas naturales, frias y calientes",
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		categoria, err := gestor.ObtenerCategoria(3)

		if err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Println("Descripcion actualizada:", categoria.Descripcion())
		}
	}

	fmt.Println("\n--- Pruebas de manejo de errores ---")

	mostrarErrorEsperado(
		gestor.CrearCategoria("", "Categoria sin nombre"),
	)

	mostrarErrorEsperado(
		gestor.CrearCategoria("12345", "Categoria invalida"),
	)

	mostrarErrorEsperado(
		gestor.CrearCategoria("Ensaladas", ""),
	)

	mostrarErrorEsperado(
		gestor.CrearCategoria("bebidas", "Categoria repetida"),
	)

	_, err = gestor.ObtenerCategoria(99)
	mostrarErrorEsperado(err)

	mostrarErrorEsperado(
		gestor.ActualizarCategoria(3, "", "Nueva descripcion"),
	)

	categoria, err := gestor.ObtenerCategoria(3)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Nombre conservado:", categoria.Nombre())
		fmt.Println("Descripcion conservada:", categoria.Descripcion())
	}

	return gestor
}

// ==================================================
// MODULO 4: PRODUCTOS
// ==================================================

// demostrarProductos comprueba el modulo y devuelve
// el gestor para reutilizarlo en inventario y pedidos.
func demostrarProductos(
	gestorCategorias *categorias.GestorCategorias,
) *productos.GestorProductos {
	fmt.Println("\n========== MODULO PRODUCTOS ==========")

	gestor := productos.NewGestorProductos(gestorCategorias)

	fmt.Println("\n--- Registro de productos ---")

	mostrarResultado(
		gestor.AgregarProducto("Ensalada Cesar", 5.50, 1),
		"Producto registrado correctamente.",
	)

	mostrarResultado(
		gestor.AgregarProducto("Pollo a la plancha", 9.50, 2),
		"Producto registrado correctamente.",
	)

	mostrarResultado(
		gestor.AgregarProducto("Jugo de naranja", 3.00, 3),
		"Producto registrado correctamente.",
	)

	mostrarResultado(
		gestor.AgregarProducto("Tiramisu", 4.50, 4),
		"Producto registrado correctamente.",
	)

	fmt.Println("\n--- Listado de productos ---")

	mostrarListado(gestor.ListarProductos())

	fmt.Println("\n--- Consulta de producto ---")

	producto, err := gestor.ObtenerProducto(2)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Producto encontrado:", producto.Nombre())
		fmt.Printf("Precio: $%.2f\n", producto.Precio())
	}

	fmt.Println("\n--- Actualizacion de producto ---")

	err = gestor.ActualizarProducto(
		2,
		"Pollo a la plancha",
		10.50,
		2,
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		producto, err := gestor.ObtenerProducto(2)

		if err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Printf("Precio actualizado: $%.2f\n", producto.Precio())
		}
	}

	fmt.Println("\n--- Pruebas de manejo de errores ---")

	mostrarErrorEsperado(gestor.AgregarProducto("", 5.00, 1))

	mostrarErrorEsperado(gestor.AgregarProducto("12345", 5.00, 1))

	mostrarErrorEsperado(gestor.AgregarProducto("Hamburguesa", -5.00, 2))

	mostrarErrorEsperado(gestor.AgregarProducto("Hamburguesa", 8.00, 99))

	mostrarErrorEsperado(gestor.AgregarProducto("tiramisu", 5.00, 4))

	_, err = gestor.ObtenerProducto(99)
	mostrarErrorEsperado(err)

	mostrarErrorEsperado(
		gestor.ActualizarProducto(2, "Pollo a la plancha", -10.00, 2),
	)

	producto, err = gestor.ObtenerProducto(2)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Nombre conservado:", producto.Nombre())
		fmt.Printf("Precio conservado: $%.2f\n", producto.Precio())
	}

	return gestor
}

// ==================================================
// MODULO 5: INVENTARIO
// ==================================================

// demostrarInventario comprueba los movimientos de stock
// y devuelve el gestor para reutilizarlo en pedidos.
func demostrarInventario(
	gestorProductos *productos.GestorProductos,
) *inventario.GestorInventario {
	fmt.Println("\n========== MODULO INVENTARIO ==========")

	gestor := inventario.NewGestorInventario(gestorProductos)

	fmt.Println("\n--- Registro inicial de stock ---")

	mostrarResultado(
		gestor.RegistrarStock(1, 20),
		"Stock registrado correctamente.",
	)

	mostrarResultado(
		gestor.RegistrarStock(2, 30),
		"Stock registrado correctamente.",
	)

	mostrarResultado(
		gestor.RegistrarStock(3, 50),
		"Stock registrado correctamente.",
	)

	mostrarResultado(
		gestor.RegistrarStock(4, 15),
		"Stock registrado correctamente.",
	)

	fmt.Println("\n--- Listado de inventario ---")

	mostrarListado(gestor.ListarInventario())

	fmt.Println("\n--- Consulta de stock ---")

	stock, err := gestor.ConsultarStock(2)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Stock del producto 2:", stock, "unidades")
	}

	fmt.Println("\n--- Actualizacion de stock ---")

	err = gestor.ActualizarStock(2, 40)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		stock, err := gestor.ConsultarStock(2)

		if err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Println("Stock actualizado:", stock, "unidades")
		}
	}

	fmt.Println("\n--- Entrada de productos ---")

	err = gestor.AumentarStock(2, 10)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		stock, err := gestor.ConsultarStock(2)

		if err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Println("Stock despues de la entrada:", stock, "unidades")
		}
	}

	fmt.Println("\n--- Salida de productos ---")

	err = gestor.DisminuirStock(2, 5)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		stock, err := gestor.ConsultarStock(2)

		if err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Println("Stock despues de la salida:", stock, "unidades")
		}
	}

	fmt.Println("\n--- Pruebas de manejo de errores ---")

	mostrarErrorEsperado(gestor.RegistrarStock(99, 10))
	mostrarErrorEsperado(gestor.RegistrarStock(2, 20))
	mostrarErrorEsperado(gestor.ActualizarStock(2, -10))
	mostrarErrorEsperado(gestor.AumentarStock(2, -5))
	mostrarErrorEsperado(gestor.DisminuirStock(2, 0))
	mostrarErrorEsperado(gestor.DisminuirStock(2, 100))

	_, err = gestor.ConsultarStock(99)
	mostrarErrorEsperado(err)

	stock, err = gestor.ConsultarStock(2)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Stock conservado:", stock, "unidades")
	}

	fmt.Println("\n--- Inventario final ---")

	mostrarListado(gestor.ListarInventario())

	return gestor
}

// ==================================================
// MODULO 6: PEDIDOS
// ==================================================

// demostrarPedidos comprueba la creacion de pedidos,
// el calculo del total y el descuento automatico de stock.
func demostrarPedidos(
	gestorClientes *clientes.GestorClientes,
	gestorProductos *productos.GestorProductos,
	gestorInventario *inventario.GestorInventario,
) *pedidos.GestorPedidos {
	fmt.Println("\n========== MODULO PEDIDOS ==========")

	gestor := pedidos.NewGestorPedidos(
		gestorClientes,
		gestorProductos,
		gestorInventario,
	)

	fmt.Println("\n--- Inventario antes de los pedidos ---")

	mostrarListado(gestorInventario.ListarInventario())

	fmt.Println("\n--- Creacion de pedidos ---")

	mostrarResultado(
		gestor.CrearPedido(1, 2, 2),
		"Pedido registrado correctamente.",
	)

	mostrarResultado(
		gestor.CrearPedido(2, 3, 3),
		"Pedido registrado correctamente.",
	)

	mostrarResultado(
		gestor.CrearPedido(1, 4, 1),
		"Pedido registrado correctamente.",
	)

	fmt.Println("\n--- Consulta de pedido ---")

	datos, err := gestor.ConsultarPedido(1)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println(datos)
	}

	fmt.Println("\n--- Listado de pedidos ---")

	mostrarListado(gestor.ListarPedidos())

	fmt.Println("\n--- Calculo del total ---")

	pedido, err := gestor.ObtenerPedido(1)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("Precio unitario: $%.2f\n", pedido.PrecioUnitario())
		fmt.Println("Cantidad solicitada:", pedido.Cantidad())
		fmt.Printf("Total del pedido: $%.2f\n", pedido.Total())
	}

	fmt.Println("\n--- Pruebas de manejo de errores ---")

	mostrarErrorEsperado(gestor.CrearPedido(99, 2, 1))
	mostrarErrorEsperado(gestor.CrearPedido(1, 99, 1))
	mostrarErrorEsperado(gestor.CrearPedido(1, 2, -5))
	mostrarErrorEsperado(gestor.CrearPedido(1, 2, 0))
	mostrarErrorEsperado(gestor.CrearPedido(1, 2, 100))

	_, err = gestor.ConsultarPedido(99)
	mostrarErrorEsperado(err)

	fmt.Println("\n--- Verificacion de stock conservado ---")

	stock, err := gestorInventario.ConsultarStock(2)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Stock conservado del producto 2:", stock, "unidades")
	}

	fmt.Println("\n--- Inventario despues de los pedidos ---")

	mostrarListado(gestorInventario.ListarInventario())

	fmt.Println("\n--- Pedidos validos registrados ---")

	mostrarListado(gestor.ListarPedidos())

	return gestor
}

// ==================================================
// MODULO 7: PAGOS
// ==================================================

// demostrarPagos comprueba las interfaces, el polimorfismo,
// el registro de pagos y las validaciones de las transacciones.
func demostrarPagos(
	gestorPedidos *pedidos.GestorPedidos,
) *pagos.GestorPagos {
	fmt.Println("\n========== MODULO PAGOS ==========")

	gestor := pagos.NewGestorPagos(gestorPedidos)

	fmt.Println("\n--- Demostracion de interfaces y polimorfismo ---")

	// Un mismo slice almacena tres tipos diferentes
	// porque todos implementan la interfaz MetodoPago.
	metodos := []pagos.MetodoPago{
		pagos.PagoEfectivo{},
		pagos.PagoTarjeta{},
		pagos.PagoTransferencia{},
	}

	// Cada implementacion responde a los mismos metodos.
	for _, metodo := range metodos {
		err := metodo.Procesar(10.00)

		if err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Printf(
				"Metodo: %s | Procesamiento simulado correcto\n",
				metodo.Nombre(),
			)
		}
	}

	fmt.Println("\n--- Pruebas de manejo de errores ---")

	// Pedido inexistente.
	mostrarErrorEsperado(
		gestor.RegistrarPago(99, 10.00, "efectivo"),
	)

	// Monto negativo.
	mostrarErrorEsperado(
		gestor.RegistrarPago(1, -21.00, "efectivo"),
	)

	// Monto igual a cero.
	mostrarErrorEsperado(
		gestor.RegistrarPago(1, 0, "efectivo"),
	)

	// Monto inferior al total.
	mostrarErrorEsperado(
		gestor.RegistrarPago(1, 10.00, "efectivo"),
	)

	// Monto superior al total.
	mostrarErrorEsperado(
		gestor.RegistrarPago(1, 30.00, "efectivo"),
	)

	// Monto con mas de dos decimales.
	mostrarErrorEsperado(
		gestor.RegistrarPago(1, 21.001, "efectivo"),
	)

	// Metodo no reconocido.
	mostrarErrorEsperado(
		gestor.RegistrarPago(1, 21.00, "desconocido"),
	)

	fmt.Printf(
		"Total recaudado antes de pagos validos: $%.2f\n",
		gestor.TotalRecaudado(),
	)

	fmt.Println("\n--- Registro de pagos ---")

	mostrarResultado(
		gestor.RegistrarPago(1, 21.00, "efectivo"),
		"Pago en efectivo registrado correctamente.",
	)

	mostrarResultado(
		gestor.RegistrarPago(2, 9.00, "tarjeta"),
		"Pago con tarjeta registrado correctamente.",
	)

	mostrarResultado(
		gestor.RegistrarPago(3, 4.50, "transferencia"),
		"Pago por transferencia registrado correctamente.",
	)

	fmt.Println("\n--- Consulta de pago ---")

	datos, err := gestor.ConsultarPago(1)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println(datos)
	}

	fmt.Println("\n--- Listado de pagos ---")

	mostrarListado(gestor.ListarPagos())

	fmt.Println("\n--- Estado de los pedidos ---")

	for _, id := range []int{1, 2, 3} {
		if gestor.PedidoPagado(id) {
			fmt.Printf("Pedido %d: Pagado\n", id)
		} else {
			fmt.Printf("Pedido %d: Pendiente\n", id)
		}
	}

	fmt.Println("\n--- Validacion de pagos duplicados ---")

	mostrarErrorEsperado(
		gestor.RegistrarPago(1, 21.00, "efectivo"),
	)

	_, err = gestor.ConsultarPago(99)
	mostrarErrorEsperado(err)

	fmt.Println("\n--- Total recaudado ---")

	fmt.Printf(
		"Total de pagos registrados: %d\n",
		len(gestor.ObtenerPagos()),
	)

	fmt.Printf(
		"Total recaudado: $%.2f\n",
		gestor.TotalRecaudado(),
	)

	return gestor
}

// ==================================================
// MODULO 8: REPORTES
// ==================================================

// demostrarReportes comprueba la generacion de reportes,
// el calculo de ingresos y las validaciones de fechas.
func demostrarReportes(
	gestorPagos *pagos.GestorPagos,
) {
	fmt.Println("\n========== MODULO REPORTES ==========")

	gestor := reportes.NewGestorReportes(gestorPagos)

	// Se utiliza el anio actual para incluir los pagos
	// registrados durante la ejecucion del programa.
	anio := time.Now().Year()

	fechaInicio := fmt.Sprintf("%d-01-01", anio)
	fechaFin := fmt.Sprintf("%d-12-31", anio)

	fmt.Println("\n--- Generacion del reporte anual ---")

	reporte, err := gestor.GenerarReporteVentas(
		fechaInicio,
		fechaFin,
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Print(reporte)
	}

	fmt.Println("\n--- Consulta de indicadores ---")

	indicadores, err := gestor.ObtenerReporteVentas(
		fechaInicio,
		fechaFin,
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println(
			"Cantidad de transacciones:",
			indicadores.Cantidad(),
		)

		fmt.Printf(
			"Ingresos totales: $%.2f\n",
			indicadores.Total(),
		)

		fmt.Printf(
			"Ingreso promedio: $%.2f\n",
			indicadores.Promedio(),
		)

		fmt.Printf(
			"Ingresos en efectivo: $%.2f\n",
			indicadores.TotalPorMetodo("Efectivo"),
		)

		fmt.Printf(
			"Ingresos con tarjeta: $%.2f\n",
			indicadores.TotalPorMetodo("Tarjeta"),
		)

		fmt.Printf(
			"Ingresos por transferencia: $%.2f\n",
			indicadores.TotalPorMetodo("Transferencia"),
		)
	}

	fmt.Println("\n--- Pruebas de manejo de errores ---")

	// Fecha inicial con formato incorrecto.
	_, err = gestor.GenerarReporteVentas(
		"fecha-invalida",
		fechaFin,
	)

	mostrarErrorEsperado(err)

	// Fecha final inexistente.
	_, err = gestor.GenerarReporteVentas(
		fechaInicio,
		fmt.Sprintf("%d-02-30", anio),
	)

	mostrarErrorEsperado(err)

	// Rango de fechas invertido.
	_, err = gestor.GenerarReporteVentas(
		fechaFin,
		fechaInicio,
	)

	mostrarErrorEsperado(err)

	fmt.Println("\n--- Reporte de un periodo sin ventas ---")

	// El anio anterior no contiene pagos en este prototipo.
	reporteVacio, err := gestor.GenerarReporteVentas(
		fmt.Sprintf("%d-01-01", anio-1),
		fmt.Sprintf("%d-12-31", anio-1),
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Print(reporteVacio)
	}

	fmt.Println("\n--- Verificacion de ingresos conservados ---")

	fmt.Printf(
		"Total de pagos originales: %d\n",
		len(gestorPagos.ObtenerPagos()),
	)

	fmt.Printf(
		"Total recaudado conservado: $%.2f\n",
		gestorPagos.TotalRecaudado(),
	)
}
