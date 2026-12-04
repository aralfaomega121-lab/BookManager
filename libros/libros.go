package libros

import (
	"errors"
	"fmt"
	"strings"
)

// Libro guarda la informacion de un libro.
type Libro struct {
	titulo string
	autor  string
}

// Titulo permite consultar el titulo del libro.
func (l Libro) Titulo() string {
	return l.titulo
}

// SetTitulo permite cambiar el titulo de forma segura.
func (l *Libro) SetTitulo(nuevo string) error {
	nuevo = strings.TrimSpace(nuevo)

	if nuevo == "" {
		return errors.New("el titulo no puede estar vacio")
	}

	l.titulo = nuevo
	return nil
}

// SetAutor permite cambiar el autor de forma segura.
func (l *Libro) SetAutor(nuevo string) error {
	nuevo = strings.TrimSpace(nuevo)

	if nuevo == "" {
		return errors.New("el autor no puede estar vacio")
	}

	l.autor = nuevo
	return nil
}

// Autor permite consultar el autor del libro.
func (l Libro) Autor() string {
	return l.autor
}

// Resumen devuelve la informacion principal del libro.
func (l Libro) Resumen() string {
	return fmt.Sprintf("Libro: %s | Autor: %s", l.Titulo(), l.Autor())
}

// NuevoLibro crea un libro y comprueba sus datos.
func NuevoLibro(titulo, autor string) (*Libro, error) {
	libro := &Libro{}

	if err := libro.SetTitulo(titulo); err != nil {
		return nil, err
	}

	if err := libro.SetAutor(autor); err != nil {
		return nil, err
	}

	return libro, nil

}

// Lista donde se guardan los libros.
var listaLibros []Libro

// AgregarLibro permite registrar un libro.
func AgregarLibro(titulo string, autor string) {
	nuevo, err := NuevoLibro(titulo, autor)
	if err != nil {
		fmt.Println("No se pudo registrar el libro:", err)
		return
	}

	listaLibros = append(listaLibros, *nuevo)
	fmt.Println("Libro registrado correctamente.")
}

// MostrarLibros presenta los libros registrados.
func MostrarLibros() {
	if len(listaLibros) == 0 {
		fmt.Println("No hay libros registrados.")
		return
	}

	fmt.Println("\n--- LIBROS REGISTRADOS ---")

	for i, libro := range listaLibros {
		fmt.Printf("%d. %s - %s\n",
			i+1, libro.Titulo(), libro.Autor())
	}
}

// ObtenerLibros devuelve una copia de los libros registrados.
func ObtenerLibros() []Libro {
	copia := make([]Libro, len(listaLibros))
	copy(copia, listaLibros)
	return copia
}

// ContarLibros devuelve la cantidad de libros registrados.
func ContarLibros() int {
	return len(listaLibros)
}
