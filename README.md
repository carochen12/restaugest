
# RestauGest – Sistema de Gestión de Restaurantes

## 1. Información académica

- **Universidad:** Universidad Internacional del Ecuador (UIDE).
- **Carrera:** Ingeniería en Inteligencia Artificial.
- **Asignatura:** Programación Orientada a Objetos.
- **Docente:** Carlos Arévalo.
- **Estudiante:** Carolina Lisha Chen Ou.
- **Actividad:** Aprendizaje Autónomo 2 – Desarrollo del Sistema de Gestión.
- **Modalidad:** Individual.
- **Año:** 2026.

## 2. Repositorio del proyecto

[Repositorio de RestauGest en GitHub](https://github.com/carochen12/restaugest)

## 3. Video explicativo y demostrativo

[Ver video del Aprendizaje Autónomo 2 – RestauGest en YouTube](https://youtu.be/PRVcdg5Oah8)

El video presenta el desarrollo del sistema, las decisiones de diseño, la aplicación de los fundamentos de programación orientada a objetos y la demostración de las funcionalidades implementadas mediante GitHub Codespaces.

### 3.1. Guion del video

1. Presentación e introducción del proyecto.
2. Explicación de la arquitectura y organización de los paquetes.
3. Descripción de los ocho módulos funcionales.
4. Explicación de structs, constructores y métodos.
5. Justificación del uso de receptores por valor y puntero.
6. Aplicación de encapsulación.
7. Justificación del uso de slices y maps.
8. Manejo de errores y validaciones.
9. Implementación de interfaces y polimorfismo.
10. Documentación y comentarios del código.
11. Compilación y ejecución del sistema en GitHub Codespaces.
12. Demostración de las funcionalidades y resultados.
13. Conclusiones y logros alcanzados.

## 4. Descripción del proyecto

RestauGest es un sistema de gestión de restaurantes desarrollado en el lenguaje de programación Go, aplicando los fundamentos de la programación orientada a objetos mediante structs, métodos, constructores, encapsulación, interfaces y manejo de errores.

El proyecto fue diseñado inicialmente en el Aprendizaje Autónomo 1, donde se definieron ocho módulos funcionales, sus responsabilidades y la arquitectura de paquetes.

En el Aprendizaje Autónomo 2 se implementaron las funcionalidades propuestas, incorporando estructuras de datos, validaciones, integración entre paquetes y principios de programación orientada a objetos.

## 5. Objetivo general

Desarrollar un sistema de gestión de restaurantes utilizando el lenguaje de programación Go, mediante la implementación de estructuras, métodos, constructores, encapsulación e interfaces que permitan administrar las principales operaciones del establecimiento de manera organizada, modular y funcional.

## 6. Alcance del sistema

El sistema permite administrar:

- Registro, consulta y actualización de clientes.
- Registro, consulta y actualización de empleados.
- Creación, listado y actualización de categorías.
- Registro, consulta y actualización de productos.
- Control de inventario y movimientos de stock.
- Creación, consulta y listado de pedidos.
- Registro de pagos mediante diferentes métodos.
- Generación de reportes de ventas por periodo.

La versión actual funciona mediante la terminal y almacena los datos en memoria durante la ejecución del programa.

No incluye una base de datos persistente, interfaz gráfica, aplicación web, integración bancaria real, servicio de entrega a domicilio ni administración de múltiples sucursales.

## 7. Arquitectura del sistema

El proyecto mantiene la arquitectura modular definida en el Aprendizaje Autónomo 1.

Cada módulo funcional corresponde a un paquete independiente de Go. El archivo go.mod se encuentra en la raíz del proyecto y define el módulo general del sistema.

Esta organización sigue las recomendaciones de la documentación oficial de Go sobre la distribución de paquetes dentro de un módulo (The Go Authors, s. f.-c).

### 7.1. Estructura de archivos y paquetes

```text
restaugest/
├── go.mod
├── main.go
├── README.md
├── clientes/
│   └── clientes.go
├── empleados/
│   └── empleados.go
├── categorias/
│   └── categorias.go
├── productos/
│   └── productos.go
├── inventario/
│   └── inventario.go
├── pedidos/
│   └── pedidos.go
├── pagos/
│   └── pagos.go
└── reportes/
    └── reportes.go
```

### 7.2. Responsabilidades de los paquetes

| Paquete | Responsabilidad |
|---|---|
| clientes | Administrar la información de los clientes. |
| empleados | Administrar los datos del personal. |
| categorias | Organizar los productos en categorías. |
| productos | Administrar los productos y sus precios. |
| inventario | Controlar las existencias y movimientos de stock. |
| pedidos | Gestionar los pedidos y calcular sus importes. |
| pagos | Registrar y validar los pagos de los pedidos. |
| reportes | Generar reportes e indicadores de ventas. |
| main | Integrar los paquetes y demostrar sus funcionalidades. |

## 8. Desarrollo de los módulos funcionales

### 8.1. Módulo de clientes

El módulo permite registrar, consultar y actualizar la información de los clientes del restaurante.

**Funcionalidades implementadas:**

- Registro de clientes.
- Consulta mediante identificador.
- Actualización de datos personales.
- Validación de nombres, teléfonos y correos electrónicos.
- Manejo de errores ante registros inválidos o inexistentes.

**Decisiones de diseño:**

Se implementaron los structs Cliente y GestorClientes para separar la representación de los datos de las operaciones administrativas.

Los constructores NewCliente y NewGestorClientes permiten inicializar los objetos y las estructuras necesarias para su funcionamiento.

Se utiliza un map para almacenar los clientes mediante identificadores únicos, facilitando su búsqueda.

Los campos no exportados protegen los datos personales frente a modificaciones directas desde otros paquetes.

Los métodos de actualización utilizan receptores puntero y validan los datos antes de modificar el objeto original.

### 8.2. Módulo de empleados

El módulo administra la información del personal del restaurante.

**Funcionalidades implementadas:**

- Registro de empleados.
- Consulta mediante identificador.
- Actualización de cargo.
- Actualización de salario.
- Validación de nombres, cargos y salarios.
- Manejo de errores ante datos inválidos.

**Decisiones de diseño:**

Se implementaron los structs Empleado y GestorEmpleados para separar los datos individuales de la administración de los registros.

Los constructores permiten inicializar las entidades y el gestor.

Se utiliza un map para localizar empleados mediante su identificador.

Los campos privados y los métodos de acceso permiten aplicar encapsulación.

Los métodos SetCargo y SetSalario utilizan receptores puntero para modificar el empleado original. Las validaciones impiden registrar cargos vacíos o salarios inválidos.

### 8.3. Módulo de categorías

El módulo organiza los productos del restaurante mediante categorías.

**Funcionalidades implementadas:**

- Creación de categorías.
- Consulta de categorías.
- Listado de categorías.
- Actualización de nombres y descripciones.
- Validación de categorías duplicadas.
- Manejo de errores ante datos inválidos.

**Decisiones de diseño:**

Se implementaron los structs Categoria y GestorCategorias para representar y administrar las categorías.

Los constructores permiten inicializar los objetos y validar sus datos.

Se utilizan estructuras de datos que facilitan la búsqueda por identificador y la presentación de los registros.

La encapsulación permite controlar las modificaciones de nombres y descripciones.

Las validaciones evitan categorías duplicadas y registros con información incompleta.

Este módulo se integra con productos para comprobar que cada producto pertenezca a una categoría existente.

### 8.4. Módulo de productos

El módulo administra los productos disponibles en el restaurante.

**Funcionalidades implementadas:**

- Registro de productos.
- Consulta de productos.
- Listado de productos.
- Actualización de nombres, precios y categorías.
- Validación de precios.
- Validación de categorías existentes.
- Control de productos duplicados.

**Decisiones de diseño:**

Se implementaron los structs Producto y GestorProductos para representar los productos y administrar sus registros.

El gestor recibe el gestor de categorías para comprobar que los productos estén asociados a categorías válidas.

Se utiliza un map para facilitar la búsqueda de productos mediante identificadores.

Los campos privados y los métodos de acceso protegen la información.

Las operaciones de actualización validan los datos antes de modificar los registros, evitando precios inválidos o categorías inexistentes.

### 8.5. Módulo de inventario

El módulo controla las existencias de los productos registrados en el restaurante.

**Funcionalidades implementadas:**

- Registro inicial de stock.
- Consulta de existencias.
- Actualización de stock.
- Entrada de productos.
- Salida de productos.
- Listado del inventario.
- Validación de existencias suficientes.

**Decisiones de diseño:**

Se emplean structs y un gestor de inventario para representar y administrar las existencias.

El gestor de inventario recibe el gestor de productos para comprobar que cada producto exista antes de registrar su stock.

Se utilizan identificadores de productos como claves para facilitar la consulta de existencias.

Las operaciones de entrada y salida validan las cantidades antes de modificar el inventario.

Se impide registrar cantidades negativas o retirar más unidades de las disponibles.

Este módulo se integra con pedidos para descontar automáticamente las unidades solicitadas.

### 8.6. Módulo de pedidos

El módulo administra las solicitudes de productos realizadas por los clientes.

**Funcionalidades implementadas:**

- Creación de pedidos.
- Consulta de pedidos.
- Listado de pedidos.
- Cálculo automático del importe total.
- Validación de clientes y productos.
- Verificación de stock disponible.
- Descuento automático de existencias.

**Decisiones de diseño:**

Se implementaron los structs Pedido y GestorPedidos para representar y administrar los pedidos.

El gestor recibe los gestores de clientes, productos e inventario, permitiendo reutilizar la información existente sin duplicar registros.

El precio unitario y la cantidad solicitada permiten calcular el importe total del pedido.

Se conserva el precio unitario utilizado al momento de registrar el pedido.

Las validaciones se realizan antes de descontar las existencias, evitando modificaciones del inventario cuando una solicitud es inválida.

La encapsulación protege la información del pedido frente a modificaciones directas.

### 8.7. Módulo de pagos

El módulo administra las transacciones correspondientes a los pedidos del restaurante.

**Funcionalidades implementadas:**

- Registro de pagos.
- Consulta de pagos.
- Listado de pagos.
- Pago en efectivo.
- Pago con tarjeta.
- Pago por transferencia.
- Validación del importe del pedido.
- Control de pagos duplicados.
- Consulta del estado de pago de los pedidos.
- Cálculo del total recaudado.

**Decisiones de diseño:**

Se implementaron los structs Pago y GestorPagos para representar y administrar las transacciones.

El gestor de pagos recibe el gestor de pedidos para comprobar la existencia del pedido y validar su importe.

Se implementó la interfaz MetodoPago para establecer un comportamiento común entre diferentes métodos de pago.

Las implementaciones PagoEfectivo, PagoTarjeta y PagoTransferencia permiten aplicar polimorfismo.

Cada implementación responde a los métodos definidos por la interfaz, permitiendo procesar diferentes tipos de pago mediante una misma estructura.

Las validaciones impiden registrar pagos duplicados e importes inválidos.

El procesamiento de pagos es simulado y no realiza transacciones bancarias reales.

### 8.8. Módulo de reportes

El módulo genera información sobre los ingresos obtenidos por el restaurante.

**Funcionalidades implementadas:**

- Generación de reportes por rango de fechas.
- Cálculo de ingresos totales.
- Cálculo de la cantidad de transacciones.
- Cálculo del ingreso promedio.
- Clasificación de ingresos por método de pago.
- Cálculo de porcentajes por método de pago.
- Validación de fechas.
- Generación de reportes sin transacciones.

**Decisiones de diseño:**

Se implementaron los structs ReporteVentas y GestorReportes para representar los resultados y administrar la generación de reportes.

Los constructores permiten inicializar los reportes y establecer la conexión con el gestor de pagos.

Se utiliza un map de tipo map[string]float64 para acumular los ingresos por método de pago.

Se utiliza un slice de strings para presentar los métodos de pago en un orden determinado.

Los campos no exportados protegen los resultados calculados. No se incorporan setters públicos porque los indicadores deben obtenerse de las transacciones registradas.

Las validaciones comprueban que las fechas sean correctas y que el rango consultado sea válido.

Un periodo sin ventas genera un reporte con valores iguales a cero, evitando divisiones entre cero.

## 9. Aplicación de la programación orientada a objetos

### 9.1. Structs y constructores

Go no utiliza clases tradicionales. En su lugar, permite definir tipos mediante structs y asociarles métodos (The Go Authors, s. f.-e).

En RestauGest se utilizan structs para representar las entidades del restaurante y gestores para administrar sus operaciones.

Por ejemplo:

```go
type Cliente struct {
    id       int
    nombre   string
    telefono string
    correo   string
}
```

Los constructores siguen la convención NewNombre, permitiendo inicializar los objetos y validar sus datos.

Ejemplos:

- NewCliente
- NewGestorClientes
- NewGestorEmpleados
- NewGestorCategorias
- NewGestorProductos
- NewGestorInventario
- NewGestorPedidos
- NewGestorPagos
- NewGestorReportes

Esta organización permite separar responsabilidades y facilita el mantenimiento del código.

### 9.2. Métodos y tipos de receptores

Go permite utilizar receptores por valor y receptores puntero en la definición de métodos (The Go Authors, s. f.-a).

Los receptores por valor permiten consultar información sin modificar directamente los campos del objeto original.

Ejemplo:

```go
func (c Cliente) Nombre() string {
    return c.nombre
}
```

Los receptores puntero permiten modificar el objeto original.

Un ejemplo es el método SetNombre del struct Cliente:

```go
func (c *Cliente) SetNombre(nombre string) error
```

Este método valida el nombre antes de modificarlo.

La elección del receptor depende de si la operación necesita consultar o modificar el estado de la entidad.

### 9.3. Encapsulación

La encapsulación se implementa mediante campos no exportados, cuyos nombres comienzan con letras minúsculas.

En Go, los identificadores exportados comienzan con mayúscula y pueden utilizarse desde otros paquetes, mientras que los identificadores no exportados permanecen accesibles dentro de su propio paquete (The Go Authors, s. f.-b).

El acceso a los datos se realiza mediante métodos públicos.

Ejemplos de métodos de consulta:

- ID()
- Nombre()
- Telefono()
- Correo()
- Cargo()
- Salario()
- Precio()
- Total()

Ejemplos de métodos de actualización:

- SetNombre()
- SetTelefono()
- SetCorreo()
- SetCargo()
- SetSalario()

Los métodos de actualización incorporan validaciones para proteger la integridad de los datos.

Si una actualización es inválida, se devuelve un error y se conserva la información anterior.

### 9.4. Uso de slices y maps

Go proporciona slices para trabajar con secuencias de elementos y maps para almacenar asociaciones entre claves y valores (The Go Authors, s. f.-a).

En RestauGest se utilizan estas estructuras según las necesidades de almacenamiento y procesamiento de la información.

| Estructura | Aplicación | Justificación |
|---|---|---|
| Map | Registros de clientes, empleados y otros datos identificados por ID. | Facilita la búsqueda mediante claves únicas. |
| Map | Ingresos agrupados por método de pago. | Permite acumular valores por categoría. |
| Slice | Secuencias de identificadores y listados. | Facilita el recorrido de elementos. |
| Slice | Métodos de pago. | Permite recorrer diferentes implementaciones de una interfaz. |
| Slice | Presentación de reportes. | Mantiene un orden determinado de presentación. |

Ejemplo de tipo map utilizado en clientes:

```go
map[int]*Cliente
```

Ejemplo de tipo map utilizado en reportes:

```go
map[string]float64
```

Ejemplo de slice utilizado para representar los métodos de pago:

```go
[]string{"Efectivo", "Tarjeta", "Transferencia"}
```

Los maps permiten localizar y agrupar información mediante claves, mientras que los slices permiten recorrer colecciones de elementos en un orden determinado.

### 9.5. Manejo de errores

El sistema utiliza el tipo error de Go para comunicar operaciones inválidas. El manejo explícito de errores permite comprobar el resultado de una operación y actuar según corresponda (The Go Authors, s. f.-b).

Las funciones y métodos que pueden fallar devuelven un error, que posteriormente se comprueba mediante estructuras condicionales.

Ejemplo:

```go
if err != nil {
    fmt.Println("Error:", err)
}
```

Entre las validaciones implementadas se encuentran:

- Nombres inválidos o vacíos.
- Teléfonos y correos electrónicos inválidos.
- Salarios incorrectos.
- Categorías duplicadas.
- Productos inexistentes.
- Precios inválidos.
- Stock insuficiente.
- Cantidades negativas o iguales a cero.
- Pedidos inexistentes.
- Pagos duplicados.
- Importes incorrectos.
- Rangos de fechas inválidos.

El manejo de errores permite detectar situaciones incorrectas y evitar modificaciones indebidas de los registros.

### 9.6. Interfaces y polimorfismo

Las interfaces en Go permiten definir comportamientos mediante conjuntos de métodos. Los tipos que implementan los métodos requeridos satisfacen la interfaz de manera implícita (The Go Authors, s. f.-e).

La interfaz MetodoPago permite establecer un comportamiento común para diferentes formas de pago.

El módulo de pagos cuenta con tres implementaciones:

- PagoEfectivo.
- PagoTarjeta.
- PagoTransferencia.

Estas implementaciones pueden utilizarse mediante una misma interfaz.

El polimorfismo permite procesar diferentes métodos de pago utilizando una lógica común, sin depender directamente de una implementación específica.

Esta decisión facilita la incorporación de nuevos métodos de pago sin modificar innecesariamente las operaciones existentes.

### 9.7. Comentarios y documentación del código

Se incorporaron comentarios para documentar los structs, constructores y métodos exportados.

También se añadieron comentarios en operaciones que requieren una explicación adicional, como:

- Validación de datos antes de actualizar registros.
- Descuento automático de stock.
- Procesamiento de diferentes métodos de pago.
- Prevención de pagos duplicados.
- Acumulación de ingresos.
- Filtrado de pagos por fechas.
- Prevención de divisiones entre cero.

Los comentarios explican el propósito y las decisiones relevantes del código, facilitando su comprensión y mantenimiento.

## 10. Integración de los módulos

El archivo main.go integra los ocho paquetes y ejecuta las demostraciones correspondientes.

Los gestores se inicializan de acuerdo con sus dependencias, permitiendo reutilizar los registros durante la ejecución del programa.

El flujo principal del sistema es el siguiente:

```mermaid
flowchart TD
    A[RestauGest - main.go] --> B[Clientes]
    A --> C[Empleados]
    A --> D[Categorias]
    D --> E[Productos]
    E --> F[Inventario]
    B --> G[Pedidos]
    E --> G
    F --> G
    G --> H[Pagos]
    H --> I[Reportes]
```

Los clientes, productos e inventario proporcionan la información necesaria para crear pedidos.

Los pedidos se utilizan para registrar los pagos y los pagos registrados permiten generar los reportes de ventas.

El módulo de empleados funciona de manera independiente dentro del prototipo.

## 11. Compilación, ejecución y pruebas

### 11.1. Requisitos técnicos

- Lenguaje de programación Go.
- Go 1.22 o una versión compatible posterior.
- Git.
- GitHub.
- GitHub Codespaces o un entorno local compatible.

El proyecto utiliza paquetes propios y bibliotecas estándar de Go.

La documentación y los recursos oficiales del lenguaje se encuentran disponibles en el sitio web de Go (The Go Authors, s. f.-d).

### 11.2. Clonar el repositorio

```bash
git clone https://github.com/carochen12/restaugest.git
cd restaugest
```

### 11.3. Compilar el proyecto

```bash
go build ./...
```

Este comando permite verificar la compilación de todos los paquetes del sistema.

### 11.4. Ejecutar el proyecto

```bash
go run .
```

El programa ejecuta las demostraciones de los ocho módulos, incluyendo operaciones válidas y pruebas de manejo de errores.

### 11.5. Resultados de las pruebas funcionales

| Módulo | Prueba realizada | Resultado |
|---|---|---|
| Clientes | Registro, consulta y actualización de clientes. | Correcto |
| Empleados | Registro, consulta y actualización de cargos y salarios. | Correcto |
| Categorías | Creación, listado y actualización de categorías. | Correcto |
| Productos | Registro, listado y actualización de productos. | Correcto |
| Inventario | Registro de stock, entradas y salidas. | Correcto |
| Pedidos | Creación de pedidos y descuento de existencias. | Correcto |
| Pagos | Registro de pagos y rechazo de duplicados. | Correcto |
| Reportes | Generación de reportes y validación de fechas. | Correcto |

Las pruebas se realizaron mediante GitHub Codespaces, utilizando datos de demostración incorporados en main.go.

Estas pruebas permiten comprobar el funcionamiento del prototipo mediante la terminal.

### 11.6. Resultados de la demostración de ventas

Durante la demostración se registraron tres pedidos y sus respectivos pagos.

| Pedido | Producto | Cantidad | Total | Método de pago |
|---|---|---:|---:|---|
| 1 | Pollo a la plancha | 2 | $21.00 | Efectivo |
| 2 | Jugo de naranja | 3 | $9.00 | Tarjeta |
| 3 | Tiramisu | 1 | $4.50 | Transferencia |
| | | | **$34.50** | |

**Indicadores de ventas:**

| Indicador | Resultado |
|---|---:|
| Cantidad de transacciones | 3 |
| Total recaudado | $34.50 |
| Ingreso promedio por transacción | $11.50 |
| Ingresos en efectivo | $21.00 |
| Ingresos con tarjeta | $9.00 |
| Ingresos por transferencia | $4.50 |

También se verificó que un periodo sin ventas genere un reporte con valores iguales a cero y que la generación de reportes no modifique los pagos originales.

## 12. Conclusiones y logros

El desarrollo de RestauGest permitió aplicar los conocimientos adquiridos en las unidades 2 y 3 de la asignatura de Programación Orientada a Objetos.

Se implementaron los ocho módulos definidos en el Aprendizaje Autónomo 1, utilizando structs, métodos, constructores, encapsulación, slices, maps, interfaces y manejo de errores.

La organización mediante paquetes independientes facilitó la separación de responsabilidades y la integración progresiva de las funcionalidades.

La implementación de validaciones permitió proteger la integridad de los registros y controlar operaciones incorrectas.

El uso de interfaces en el módulo de pagos permitió aplicar el polimorfismo mediante diferentes implementaciones de un comportamiento común.

Las pruebas realizadas en GitHub Codespaces permitieron demostrar la ejecución de los módulos y la integración de las principales operaciones del restaurante.

Como futuras mejoras se propone incorporar una base de datos persistente, una interfaz gráfica o web, autenticación de usuarios y pruebas automatizadas.

## 13. Referencias bibliográficas

The Go Authors. (s. f.-a). *A tour of Go*. https://go.dev/tour/

The Go Authors. (s. f.-b). *Effective Go*. https://go.dev/doc/effective_go

The Go Authors. (s. f.-c). *Organizing a Go module*. https://go.dev/doc/modules/layout

The Go Authors. (s. f.-d). *The Go programming language*. https://go.dev/

The Go Authors. (s. f.-e). *The Go programming language specification*. https://go.dev/ref/spec
