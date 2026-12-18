# Multitask App

Aplicación modular de consola desarrollada en **Go**. Reúne varios módulos de práctica en un único programa y permite acceder a ellos mediante un menú principal.

> **Estado:** proyecto personal de aprendizaje. Esta documentación describe las funcionalidades visibles en el código actual; no representa una aplicación web ni un sistema desplegado.

## Módulos

| Módulo | Funcionalidades identificadas |
|---|---|
| **Student Manager** | Registrar estudiantes con nombre, edad y nota; listar registros; identificar al estudiante con la nota más alta. |
| **Inventory Manager** | Registrar productos con nombre, precio y cantidad; listar inventario; eliminar productos. Incluye validaciones para precio positivo y cantidad no negativa. |
| **Bank Simulator** | Crear cuentas de ahorro o corrientes, consultar cuentas y saldos, realizar depósitos, retiros y transferencias entre cuentas. Utiliza una base de datos SQLite local (bank.db). |
| **To-Do CLI** | Crear tareas con nombre y descripción, listarlas, marcarlas como completadas y eliminarlas. |
| **Calculator** | Acceso al módulo de calculadora desde el menú principal. |

Los módulos de estudiantes, inventario y tareas almacenan sus colecciones en memoria mediante slices; por tanto, sus datos no se conservan al cerrar el programa. El simulador bancario es el módulo que cuenta con persistencia SQLite identificada en el código.

## Stack tecnológico

- **Go:** lenguaje principal.
- **Go Modules:** administración de módulos y dependencias.
- **SQLite:** persistencia local del simulador bancario mediante modernc.org/sqlite.
- **Google UUID:** dependencia declarada en el módulo.
- **Chi:** dependencia declarada en go.mod; no se presenta como una funcionalidad HTTP activa de la aplicación.

> Las dependencias se listan según go.mod. Que una dependencia esté declarada no significa que todos los módulos la utilicen.

## Organización del proyecto

~~~text
.
├── main.go
├── BANKSIMULATOR/
│   ├── internal/
│   └── pkg/
├── STUDENTMANAGE2/
├── calculadora1/
├── inventorimanager/
├── To-Do_Cli/
├── utils/
├── bank.db
├── go.mod
└── go.sum
~~~

- main.go: menú principal y punto de entrada.
- Cada carpeta funcional contiene un módulo separado.
- utils/: utilidades compartidas para lectura y validación de entradas.
- BANKSIMULATOR/internal/ y BANKSIMULATOR/pkg/: organización interna del simulador bancario.
- bank.db: archivo local de SQLite utilizado por el simulador bancario.

## Requisitos

- Go instalado y disponible en el PATH.
- Git.

## Instalación y ejecución

~~~bash
git clone https://github.com/Dylan-302/app-multi-task.git
cd app-multi-task
go mod download
go run .
~~~

El programa muestra un menú numerado. Selecciona el módulo que deseas ejecutar y utiliza la opción de retorno para volver al menú principal cuando esté disponible.

## Conceptos aplicados

- Modularización mediante paquetes de Go.
- Integración de módulos independientes desde un punto de entrada.
- Manejo de estructuras y colecciones en memoria.
- Validación de entradas de usuario.
- Operaciones CRUD básicas en módulos de consola.
- Persistencia local con SQLite en el simulador bancario.
- Separación de componentes internos en el módulo bancario.

## Limitaciones conocidas y mejoras futuras

- Persistir estudiantes, productos y tareas en una base de datos.
- Añadir pruebas unitarias y de integración.
- Unificar el tratamiento de errores y validaciones.
- Mejorar la validación de entradas y los mensajes de consola.
- Documentar con mayor detalle las operaciones internas de cada módulo.
- Evitar almacenar datos locales de prueba o archivos de base de datos con información sensible en el repositorio.

Estas mejoras son propuestas y no se presentan como características ya implementadas.

## Autor

**Dylan Barrios**
