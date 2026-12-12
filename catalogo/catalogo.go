package catalogo

import (
	"strings"

	"github.com/aralfaomega121-lab/BookManager/libros"
)

// BuscarPorTitulo busca coincidencias dentro de una lista recibida como parametro.
func BuscarPorTitulo(registrados []libros.Libro, texto string) []libros.Libro {
	busqueda := strings.ToLower(strings.TrimSpace(texto))
	resultados := make([]libros.Libro, 0)

	if busqueda == "" {
		return resultados
	}

	for _, libro := range registrados {
		if strings.Contains(strings.ToLower(libro.Titulo()), busqueda) {
			resultados = append(resultados, libro)
		}
	}

	return resultados
}
