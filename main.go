
package main

import (
	"fmt"

	"restaugest/categorias"
	"restaugest/clientes"
	"restaugest/empleados"
	"restaugest/inventario"
	"restaugest/productos"
)

func main() {
	fmt.Println("=== RESTAUGEST ===")
	fmt.Println("Sistema de Gestion de Restaurantes")

	demostrarClientes()
	demostrarEmpleados()

	gestorCategorias := demostrarCategorias()
	gestorProductos := demostrarProductos(gestorCategorias)
	demostrarInventario(gestorProductos)
}

// ==================================================
// MODULO 1: CLIENTES
// ==================================================

// demostrarClientes comprueba las funcionalidades
// y validaciones del modulo de clientes.
func demostrarClientes() {
	fmt.Println("\n========== MODULO CLIENTES ==========")

	gestor := clientes.NewGestorClientes()

	fmt.Println("\n--- Registro de clientes ---")

	err := gestor.RegistrarCliente(
		"Ana Perez",
		"0991234567",
		"ana@gmail.com",
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Cliente registrado correctamente.")
	}

	err = gestor.RegistrarCliente(
		"Carlos Lopez",
		"0987654321",
		"carlos@gmail.com",
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Cliente registrado correctamente.")
	}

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
		err = cliente.SetNombre("Ana Maria Perez")

		if err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Println("Nombre actualizado:", cliente.Nombre())
		}
	}

	fmt.Println("\n--- Pruebas de manejo de errores ---")

	err = gestor.RegistrarCliente(
		"12345",
		"0999999999",
		"cliente@gmail.com",
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	err = gestor.RegistrarCliente(
		"Maria Torres",
		"ABC1234567",
		"maria@gmail.com",
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	err = gestor.RegistrarCliente(
		"Maria Torres",
		"0999999999",
		"correo-invalido",
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	_, err = gestor.ConsultarCliente(99)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	cliente, err = gestor.ObtenerCliente(1)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		err = cliente.SetNombre("")

		if err != nil {
			fmt.Println("Error esperado:", err)
		}

		fmt.Println("Nombre conservado:", cliente.Nombre())
	}
}

// ==================================================
// MODULO 2: EMPLEADOS
// ==================================================

// demostrarEmpleados comprueba las funcionalidades
// y validaciones del modulo de empleados.
func demostrarEmpleados() {
	fmt.Println("\n========== MODULO EMPLEADOS ==========")

	gestor := empleados.NewGestorEmpleados()

	fmt.Println("\n--- Registro de empleados ---")

	err := gestor.RegistrarEmpleado(
		"Juan Martinez",
		"Chef",
		850.00,
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Empleado registrado correctamente.")
	}

	err = gestor.RegistrarEmpleado(
		"Laura Gomez",
		"Mesera",
		550.00,
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Empleado registrado correctamente.")
	}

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

	err = gestor.RegistrarEmpleado(
		"12345",
		"Cocinero",
		600.00,
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	err = gestor.RegistrarEmpleado(
		"Pedro Ruiz",
		"",
		600.00,
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	err = gestor.RegistrarEmpleado(
		"Pedro Ruiz",
		"Cocinero",
		-500.00,
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	_, err = gestor.ConsultarEmpleado(99)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	empleado, err = gestor.ObtenerEmpleado(1)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		err = empleado.SetSalario(-100.00)

		if err != nil {
			fmt.Println("Error esperado:", err)
		}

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

	err := gestor.CrearCategoria(
		"Entradas",
		"Platos ligeros para iniciar la comida",
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Categoria creada correctamente.")
	}

	err = gestor.CrearCategoria(
		"Platos fuertes",
		"Platos principales del restaurante",
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Categoria creada correctamente.")
	}

	err = gestor.CrearCategoria(
		"Bebidas",
		"Bebidas frias y calientes",
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Categoria creada correctamente.")
	}

	err = gestor.CrearCategoria(
		"Postres",
		"Preparaciones dulces",
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Categoria creada correctamente.")
	}

	fmt.Println("\n--- Listado de categorias ---")

	listado, err := gestor.ListarCategorias()

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		for _, datos := range listado {
			fmt.Println(datos)
		}
	}

	fmt.Println("\n--- Actualizacion de categoria ---")

	err = gestor.ActualizarCategoria(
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

	err = gestor.CrearCategoria(
		"",
		"Categoria sin nombre",
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	err = gestor.CrearCategoria(
		"12345",
		"Categoria invalida",
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	err = gestor.CrearCategoria(
		"Ensaladas",
		"",
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	err = gestor.CrearCategoria(
		"bebidas",
		"Categoria repetida",
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	_, err = gestor.ObtenerCategoria(99)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	err = gestor.ActualizarCategoria(
		3,
		"",
		"Nueva descripcion",
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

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
// el gestor para reutilizarlo en inventario.
func demostrarProductos(gestorCategorias *categorias.GestorCategorias) *productos.GestorProductos {
	fmt.Println("\n========== MODULO PRODUCTOS ==========")

	gestor := productos.NewGestorProductos(gestorCategorias)

	fmt.Println("\n--- Registro de productos ---")

	err := gestor.AgregarProducto(
		"Ensalada Cesar",
		5.50,
		1,
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Producto registrado correctamente.")
	}

	err = gestor.AgregarProducto(
		"Pollo a la plancha",
		9.50,
		2,
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Producto registrado correctamente.")
	}

	err = gestor.AgregarProducto(
		"Jugo de naranja",
		3.00,
		3,
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Producto registrado correctamente.")
	}

	err = gestor.AgregarProducto(
		"Tiramisu",
		4.50,
		4,
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Producto registrado correctamente.")
	}

	fmt.Println("\n--- Listado de productos ---")

	listado, err := gestor.ListarProductos()

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		for _, datos := range listado {
			fmt.Println(datos)
		}
	}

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

	err = gestor.AgregarProducto("", 5.00, 1)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	err = gestor.AgregarProducto("12345", 5.00, 1)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	err = gestor.AgregarProducto("Hamburguesa", -5.00, 2)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	err = gestor.AgregarProducto("Hamburguesa", 8.00, 99)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	err = gestor.AgregarProducto("tiramisu", 5.00, 4)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	_, err = gestor.ObtenerProducto(99)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	err = gestor.ActualizarProducto(
		2,
		"Pollo a la plancha",
		-10.00,
		2,
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	producto, err = gestor.ObtenerProducto(2)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Nombre conservado:", producto.Nombre())
		fmt.Printf("Precio conservado: $%.2f\n", producto.Precio())
	}

	// Se devuelve el mismo gestor para compartir los productos
	// registrados con el modulo inventario.
	return gestor
}

// ==================================================
// MODULO 5: INVENTARIO
// ==================================================

// demostrarInventario comprueba las existencias,
// movimientos de stock y validaciones del inventario.
func demostrarInventario(gestorProductos *productos.GestorProductos) {
	fmt.Println("\n========== MODULO INVENTARIO ==========")

	gestor := inventario.NewGestorInventario(gestorProductos)

	fmt.Println("\n--- Registro inicial de stock ---")

	err := gestor.RegistrarStock(1, 20)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Stock registrado correctamente.")
	}

	err = gestor.RegistrarStock(2, 30)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Stock registrado correctamente.")
	}

	err = gestor.RegistrarStock(3, 50)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Stock registrado correctamente.")
	}

	err = gestor.RegistrarStock(4, 15)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Stock registrado correctamente.")
	}

	fmt.Println("\n--- Listado de inventario ---")

	listado, err := gestor.ListarInventario()

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		for _, datos := range listado {
			fmt.Println(datos)
		}
	}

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

	// Prueba 1: producto inexistente.
	err = gestor.RegistrarStock(99, 10)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 2: registro duplicado.
	err = gestor.RegistrarStock(2, 20)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 3: stock negativo.
	err = gestor.ActualizarStock(2, -10)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 4: entrada invalida.
	err = gestor.AumentarStock(2, -5)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 5: salida invalida.
	err = gestor.DisminuirStock(2, 0)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 6: stock insuficiente.
	err = gestor.DisminuirStock(2, 100)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 7: consulta de stock inexistente.
	_, err = gestor.ConsultarStock(99)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Se comprueba que las operaciones invalidas
	// no modificaron las existencias originales.
	stock, err = gestor.ConsultarStock(2)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Stock conservado:", stock, "unidades")
	}

	fmt.Println("\n--- Inventario final ---")

	listado, err = gestor.ListarInventario()

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		for _, datos := range listado {
			fmt.Println(datos)
		}
	}
}
