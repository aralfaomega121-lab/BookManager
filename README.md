# BookManager - Sistema de Gestión de Libros Electrónicos

## Descripción

BookManager es un proyecto académico desarrollado en Go para la asignatura Programación Orientada a Objetos de la Universidad Internacional del Ecuador. Permite gestionar libros y usuarios desde una aplicación de consola y desde una API HTTP que intercambia información en formato JSON.

## Datos académicos

- **Estudiante:** Irlanda Araceli Tipan Ailla.
- **Universidad:** Universidad Internacional del Ecuador (UIDE).
- **Carrera:** Ingeniería en Ciberseguridad.
- **Asignatura:** Programación Orientada a Objetos.
- **Docente:** Ing. Carlos Andrés Arévalo Torres.
- **Período:** Diciembre de 2026.

## Objetivo

Aplicar los conocimientos de las cuatro unidades de la asignatura mediante un sistema modular que integre estructuras de datos, programación orientada a objetos, servicios web, manejo de errores y concurrencia.

## Organización del proyecto

- `main.go`: menú de consola.
- `libros/`: estructura `Libro`, constructores, getters, setters y resumen.
- `usuarios/`: estructura `Usuario`, constructores, getters, setters y resumen.
- `repositorio/`: estructura `Repositorio`, almacenamiento privado de libros y usuarios y métodos de registro y consulta.
- `catalogo/`: búsqueda de libros a partir de una lista recibida como parámetro.
- `lectura/`: lectura y descarga del archivo digital de ejemplo.
- `administracion/`: presentación de estadísticas.
- `resumen/`: interfaz `Resumible` y presentación polimórfica de libros y usuarios.
- `cmd/web/`: servidor HTTP, ocho endpoints y pruebas de la API.

## Decisiones de diseño

### Estructuras y encapsulación

`Libro` y `Usuario` representan las entidades principales. Sus campos son privados para impedir modificaciones directas desde otros paquetes. Los constructores `NuevoLibro` y `NuevoUsuario` crean las entidades y reutilizan los setters para validar los datos.

### Repositorio y almacenamiento

Los registros ya no se almacenan en slices globales. Se utiliza la estructura `Repositorio`, que mantiene los slices privados de libros y usuarios y ofrece métodos para agregarlos, consultarlos y contar sus elementos. Cada punto de entrada (consola y servidor web) crea una instancia del repositorio y sus componentes comparten esa instancia durante la ejecución. Como el almacenamiento es en memoria, dos procesos ejecutados por separado no comparten automáticamente sus registros.

Los slices permiten almacenar una cantidad variable de registros y conservar el orden de incorporación. Se mantienen privados para que el acceso y las modificaciones se realicen mediante los métodos del repositorio. No se utilizó un map porque las operaciones principales requieren recorrer y mostrar las listas en el orden de registro; para el tamaño y alcance actual, recorrer los usuarios para comprobar correos duplicados es suficiente. Si el volumen de datos creciera, podría evaluarse un índice por correo.

### Manejo de errores

`Repositorio.AgregarLibro` y `Repositorio.RegistrarUsuario` devuelven un valor `error` cuando los datos no cumplen las validaciones o cuando se intenta registrar un correo duplicado. Estos métodos no imprimen mensajes. La aplicación de consola decide cómo presentar el error y la API lo transforma en el código HTTP correspondiente.

### Receptores de valor y de puntero

Los métodos de consulta de `Libro` y `Usuario`, como `Titulo`, `Autor`, `Nombre`, `Correo` y `Resumen`, utilizan receptores de valor porque únicamente leen los campos y no necesitan modificar la entidad.

Los setters `SetTitulo`, `SetAutor`, `SetNombre` y `SetCorreo` utilizan receptores de puntero porque deben modificar los campos de la estructura original y conservar los cambios. Los constructores devuelven punteros a las entidades ya inicializadas para que el objeto creado pueda utilizarse directamente.

Los métodos de `Repositorio` utilizan receptores de puntero porque modifican los slices internos y porque la estructura contiene valores `sync.RWMutex`. Copiar un mutex después de haber sido utilizado no es seguro; por ello se trabaja sobre la misma instancia del repositorio y se evita copiarla. Esta elección también permite que todas las partes de la aplicación compartan el mismo almacenamiento durante una ejecución.

### Concurrencia

`Repositorio` mantiene un `sync.RWMutex` para los libros y otro para los usuarios. Los métodos de consulta utilizan bloqueos de lectura y los métodos de registro utilizan bloqueos de escritura. La comprobación de correos duplicados y el registro del usuario se realizan dentro del mismo bloqueo para evitar duplicados por solicitudes simultáneas.

### Interfaces y polimorfismo

La interfaz `Resumible` es implementada por `Libro` y `Usuario`. El servicio `/api/resumen` utiliza el mismo comportamiento para generar el resumen de ambos tipos.

## Ejecución

Para iniciar la aplicación de consola:

```bash
go run .
```

Para iniciar el servidor web:

```bash
go run ./cmd/web
```

El servidor escucha localmente en `http://127.0.0.1:8080`.

## Servicios web

| N.º | Método | Ruta | Funcionalidad |
|---|---|---|---|
| 1 | GET | `/api/libros` | Consultar todos los libros |
| 2 | POST | `/api/libros` | Registrar un libro |
| 3 | GET | `/api/libros/buscar?titulo=texto` | Buscar libros por título |
| 4 | GET | `/api/libros/{id}` | Consultar un libro por posición (inicia en 1) |
| 5 | POST | `/api/usuarios` | Registrar un usuario |
| 6 | GET | `/api/usuarios` | Consultar usuarios |
| 7 | GET | `/api/estadisticas` | Consultar cantidades registradas |
| 8 | GET | `/api/resumen` | Consultar resúmenes de libros y usuarios |

Los servicios de registro reciben JSON. Las respuestas utilizan códigos HTTP como 200, 201, 400, 404, 405 y 409.

## Pruebas

Ejecutar todas las pruebas:

```bash
go test ./... -v
```

Ejecutar las pruebas con el detector de condiciones de carrera:

```bash
go test -race ./... -count=1
```

Las pruebas de `cmd/web` comprueban estadísticas, registro y consulta de libros, errores HTTP y solicitudes simultáneas (20 registros y 20 consultas). Las pruebas del paquete `repositorio` comprueban el retorno de errores, el rechazo de correos duplicados y la consulta por posición.

## Limitaciones actuales

- Los registros se conservan en memoria durante la ejecución y se pierden al detener el programa.
- La consola y el servidor web, si se ejecutan como procesos separados, utilizan instancias de repositorio independientes.
- No se utiliza una base de datos.
- No se implementa autenticación ni autorización.
- La API está configurada para ejecución local.
- La consulta individual de libros utiliza la posición en la lista y no un identificador permanente.

## Mejoras futuras

Se propone incorporar persistencia con PostgreSQL, identificadores permanentes, autenticación y autorización, una interfaz web, una aplicación móvil, respaldos y despliegue en contenedores.

## Repositorio

https://github.com/aralfaomega121-lab/BookManager
