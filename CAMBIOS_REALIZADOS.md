# Cambios realizados para atender la observación del docente

1. Se eliminó el almacenamiento mediante slices globales de los paquetes `libros` y `usuarios`.
2. Se creó el paquete `repositorio`, con la estructura `Repositorio`, slices privados y dos `sync.RWMutex`.
3. `Repositorio.AgregarLibro` y `Repositorio.RegistrarUsuario` ahora devuelven `error`; ya no imprimen mensajes. La consola presenta los errores y la API los transforma en respuestas HTTP.
4. Se actualizaron el menú de consola, el servidor web, el catálogo y las estadísticas para trabajar con la instancia del repositorio.
5. La API conserva sus ocho rutas. El registro de correos duplicados responde HTTP 409.
6. Se actualizaron las pruebas para utilizar un repositorio independiente por prueba y se añadieron pruebas de las ocho rutas, duplicados, resumen polimórfico y operaciones del repositorio.
7. Se amplió el README con la justificación de slices, receptores de valor, receptores de puntero, mutex y manejo de errores.

## Verificación realizada

Las siguientes comprobaciones finalizaron correctamente en el entorno de desarrollo:

- `go test ./... -count=1`
- `go test -race ./... -count=1`

El archivo `go.mod` conserva la directiva de versión que tenía el proyecto original.

## Antes de publicar en GitHub

1. Conserva una copia de seguridad de tu carpeta actual.
2. Extrae este ZIP en una carpeta nueva.
3. Ejecuta las pruebas anteriores en tu computadora.
4. Ejecuta `go run .` para revisar el menú y `go run ./cmd/web` para iniciar la API.
5. Si todo funciona, copia los cambios a tu repositorio local y realiza un commit.
