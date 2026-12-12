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

// SetTitulo valida y modifica el titulo del libro.
func (l *Libro) SetTitulo(nuevo string) error {
	nuevo = strings.TrimSpace(nuevo)
	if nuevo == "" {
		return errors.New("el titulo no puede estar vacio")
	}
	l.titulo = nuevo
	return nil
}

// SetAutor valida y modifica el autor del libro.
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

// NuevoLibro crea un libro y comprueba sus datos mediante los setters.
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
