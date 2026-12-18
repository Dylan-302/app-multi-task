# Multitask App

Aplicación de consola desarrollada en **Go** que reúne diferentes utilidades y módulos de práctica en un único punto de entrada. El programa presenta un menú principal desde el que el usuario puede acceder a cada módulo sin tener que ejecutar cada ejercicio por separado.

> **Estado:** proyecto personal en desarrollo. La documentación describe la estructura y las opciones visibles en el punto de entrada del repositorio. Los detalles internos de cada módulo pueden ampliarse a medida que se consolide su implementación.

## Módulos disponibles

El menú principal integra las siguientes opciones:

| Módulo | Descripción |
|---|---|
| Calculator | Acceso al módulo de calculadora. |
| Student Manager | Acceso al módulo de gestión de estudiantes. |
| Inventory Manager | Acceso al módulo de gestión de inventario. |
| Bank Simulator | Acceso al simulador bancario. |
| To-Do CLI | Acceso al módulo de tareas desde la terminal. |

La aplicación permite navegar entre estas opciones mediante un menú interactivo y salir del programa desde la opción correspondiente.

## Tecnologías

- **Go (Golang):** lenguaje principal y punto de entrada de la aplicación.
- **Go Modules:** gestión de dependencias.
- **SQLite (modernc.org/sqlite):** dependencia declarada para persistencia local.
- **Google UUID:** dependencia declarada para generación y manejo de identificadores.
- **Chi:** dependencia HTTP declarada en el módulo.

Las dependencias anteriores se identifican en `go.mod`. Su presencia en el archivo de módulos no implica que todas estén utilizadas por cada módulo de la aplicación.

## Estructura general

El punto de entrada se encuentra en `main.go`. Desde allí se importan y ejecutan los módulos independientes:

```text
.
├── main.go
├── BANKSIMULATOR/
├── STUDENTMANAGE2/
├── calculadora1/
├── inventorimanager/
├── To-Do_Cli/
├── go.mod
└── go.sum
```

Los nombres de las carpetas reflejan la separación de funcionalidades. La estructura interna de cada módulo puede evolucionar de forma independiente.

## Ejecución

### Requisitos

- Go instalado y disponible en el PATH.
- Git para clonar el repositorio.

### Instalación

```bash
git clone https://github.com/Dylan-302/app-multi-task.git
cd app-multi-task
go mod download
```

### Iniciar la aplicación

```bash
go run .
```

Al iniciar, se muestra el menú principal. Escribe el número de la opción que deseas ejecutar.

## Objetivo técnico

Este proyecto reúne distintos ejercicios y módulos bajo una aplicación modular de consola. Permite practicar:

- Organización de código Go mediante paquetes.
- Separación de funcionalidades en módulos.
- Integración de paquetes desde un punto de entrada común.
- Construcción de interfaces de consola basadas en menús.
- Gestión de dependencias con Go Modules.

## Alcance y mejoras futuras

Entre las posibles mejoras se encuentran la validación robusta de entradas, pruebas automatizadas por módulo, persistencia documentada de los datos, manejo uniforme de errores y una interfaz de consola más consistente.

Estas mejoras se presentan como **trabajo futuro**, no como funcionalidades ya implementadas.

## Autor

**Dylan Barrios**

---

Este repositorio tiene fines de aprendizaje y desarrollo personal.
