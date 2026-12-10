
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

---

# PROYECTO FINAL - UNIDAD 4

## Datos académicos

**Estudiante:** Irlanda Araceli Tipan Ailla

**Universidad:** Universidad Internacional del Ecuador (UIDE)

**Carrera:** Ingeniería en Ciberseguridad

**Asignatura:** Programación Orientada a Objetos

**Docente:** Ing. Carlos Andrés Arévalo Torres

**Fecha:** Diciembre de 2026

## Implementación de servicios web

En esta etapa se amplió BookManager incorporando una API REST desarrollada en Go.

El sistema conserva su menú de consola y ahora también permite registrar y consultar información mediante solicitudes HTTP y respuestas JSON.

## Servicios web implementados

| N.º | Método | Ruta | Funcionalidad |
|---|---|---|---|
| 1 | GET | /api/libros | Consultar todos los libros |
| 2 | POST | /api/libros | Registrar un libro |
| 3 | GET | /api/libros/buscar?titulo=texto | Buscar libros por título |
| 4 | GET | /api/libros/{id} | Consultar un libro por posición |
| 5 | POST | /api/usuarios | Registrar un usuario |
| 6 | GET | /api/usuarios | Consultar usuarios |
| 7 | GET | /api/estadisticas | Consultar cantidades registradas |
| 8 | GET | /api/resumen | Consultar resúmenes de libros y usuarios |

## Ejecución del servidor web

Desde la carpeta principal de BookManager:

go run ./cmd/web

El servidor estará disponible en:

http://127.0.0.1:8080

## Tecnologías utilizadas

- Go: lenguaje de programación.
- net/http: implementación del servidor y rutas HTTP.
- encoding/json: intercambio de información en JSON.
- sync.RWMutex: protección de registros compartidos.
- net/http/httptest: pruebas automatizadas HTTP.
- Git y GitHub: control de versiones.

## Concurrencia

BookManager utiliza sync.RWMutex para coordinar el acceso a las listas de libros y usuarios desde los servicios web.

Las consultas utilizan RLock y RUnlock, mientras que las operaciones de registro utilizan Lock y Unlock.

Esta decisión permite proteger la información cuando el servidor atiende varias solicitudes simultáneas.

## Pruebas automatizadas

Se implementaron pruebas para comprobar:

- La respuesta HTTP y el JSON de estadísticas.
- El registro y consulta de libros.
- Las respuestas de error HTTP 400, 404 y 405.
- La ejecución concurrente de 20 registros y 20 consultas.

Comandos utilizados:

go test ./...

go test ./cmd/web -v

go test -race ./... -count=1

Las pruebas realizadas finalizaron correctamente, sin advertencias de condiciones de carrera en las ejecuciones comprobadas.

## Decisiones de diseño

Se utilizaron slices porque permiten administrar listas de libros y usuarios cuyo tamaño puede cambiar.

Se emplearon estructuras con campos encapsulados y métodos Getter y Setter para controlar el acceso a sus datos.

Los métodos que modifican una estructura utilizan receptores por puntero cuando es necesario cambiar sus valores.

Se conservó la interfaz Resumible, implementada por Libro y Usuario, para demostrar polimorfismo.

Los servicios web se implementaron en un paquete separado para mantener el menú de consola y la API organizados.

## Limitaciones actuales

- Los registros permanecen temporalmente en memoria.
- Al detener el programa, los registros no se conservan.
- No se utiliza una base de datos.
- La consulta de libros por ID utiliza su posición en la lista, no un identificador permanente.
- El servidor está configurado para ejecutarse localmente.

## Mejoras futuras

Como ampliaciones del sistema se propone incorporar una base de datos, identificadores permanentes, autenticación de usuarios y una interfaz gráfica web.

