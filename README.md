
# BookManager - Sistema de Gestión de Libros Electrónicos

## Descripción del proyecto

BookManager es un proyecto académico desarrollado en Go para la asignatura Programación Orientada a Objetos de la Universidad Internacional del Ecuador.

El sistema permite registrar usuarios, organizar libros, buscar títulos, consultar un archivo digital de ejemplo y visualizar estadísticas.

## Objetivo general

Desarrollar un sistema sencillo de gestión de libros electrónicos que permita aplicar los conocimientos de programación orientada a objetos en Go.

## Módulos del sistema

### 1. Gestión de usuarios
- Registrar usuarios con nombre y correo.
- Consultar usuarios registrados.
- Validar los datos ingresados.
- Evitar correos duplicados.

### 2. Gestión de libros
- Registrar libros con título y autor.
- Mostrar los libros registrados.
- Validar los datos antes del registro.

### 3. Búsqueda y catálogo
- Buscar libros por título o parte del título.
- Mostrar los resultados encontrados.

### 4. Lectura y descarga
- Leer un archivo digital de ejemplo.
- Guardar una copia del archivo en la computadora.

### 5. Administración
- Consultar la cantidad de libros registrados.
- Consultar la cantidad de usuarios registrados.

### 6. Resumen de registros
- Mostrar información de libros y usuarios.
- Aplicar interfaces y polimorfismo.

## Conceptos de programación aplicados

### Estructuras (struct)
Se utilizaron las estructuras Libro y Usuario para organizar los datos del sistema.

### Slices
Se utilizaron slices para almacenar los registros de libros y usuarios, porque permiten agregar elementos sin establecer una cantidad fija.

No se implementaron maps, ya que para el alcance actual del proyecto las listas permiten realizar las operaciones necesarias.

### Encapsulación
Los campos de libros y usuarios se protegieron mediante nombres no exportados. Para consultar y modificar la información se utilizaron métodos Getter y Setter.

### Constructores
Se desarrollaron NuevoLibro() y NuevoUsuario() para crear registros con datos válidos.

### Manejo de errores
El sistema comprueba que los campos obligatorios tengan información y rechaza algunos correos incorrectos. También evita registrar correos duplicados.

### Interfaces y polimorfismo
Se creó la interfaz Resumible, implementada por Libro y Usuario.

La función MostrarResumen() permite presentar información de ambos tipos de registros.

## Organización del proyecto

- main.go: menú principal.
- libros/: gestión de libros.
- usuarios/: gestión de usuarios.
- catalogo/: búsqueda de libros.
- lectura/: lectura y descarga.
- administracion/: estadísticas.
- resumen/: interfaz Resumible.
- go.mod: configuración del módulo de Go.

## Ejecución del programa

Para ejecutar BookManager, ingresar a la carpeta del proyecto desde PowerShell y utilizar:

go run .

## Pruebas realizadas

Se crearon pruebas automatizadas para comprobar el registro de libros y usuarios.

Para ejecutarlas:

go test ./... -v

Las pruebas permiten verificar que se aceptan datos válidos y se rechazan determinados registros incorrectos.

## Alcance y limitaciones

BookManager funciona mediante un menú de consola. Los registros se almacenan temporalmente en memoria y se pierden cuando se cierra el programa.

Por ahora no utiliza una base de datos, no permite iniciar sesión y la lectura y descarga se realizan sobre un archivo de ejemplo.

## Conclusión

Durante el desarrollo de BookManager aprendí a utilizar estructuras, métodos, constructores, encapsulación e interfaces en Go.

También tuve que corregir errores de programación y realizar pruebas para comprobar que las funcionalidades trabajaran correctamente.

Este proyecto me permitió comprender mejor cómo organizar un sistema en diferentes paquetes y guardar sus avances mediante GitHub.

## Repositorio

https://github.com/aralfaomega121-lab/BookManager
