package libros

import "testing"

// TestNuevoLibro comprueba el registro de libros.
func TestNuevoLibro(t *testing.T) {
	libro, err := NuevoLibro("El principito", "Antoine de Saint-Exupery")

	if err != nil {
		t.Fatal("No se pudo crear un libro valido:", err)
	}

	if libro.Titulo() != "El principito" {
		t.Error("El titulo registrado es incorrecto")
	}

	// Comprobamos que no se acepten titulos vacios.
	_, err = NuevoLibro("   ", "Autor de prueba")

	if err == nil {
		t.Error("El sistema permitio un titulo vacio")
	}

	// Comprobamos que no se acepten autores vacios.
	_, err = NuevoLibro("Libro de prueba", "")

	if err == nil {
		t.Error("El sistema permitio un autor vacio")
	}
}
