package repositorio

import "testing"

func TestAgregarLibroValidoYError(t *testing.T) {
	r := NuevoRepositorio()
	if err := r.AgregarLibro("El principito", "Antoine de Saint-Exupery"); err != nil {
		t.Fatalf("No se esperaba error al agregar libro: %v", err)
	}
	if r.ContarLibros() != 1 {
		t.Fatalf("Se esperaba 1 libro, se obtuvieron %d", r.ContarLibros())
	}
	if err := r.AgregarLibro(" ", "Autor"); err == nil {
		t.Fatal("Se esperaba error al agregar un titulo vacio")
	}
}

func TestRegistrarUsuarioYCorreoDuplicado(t *testing.T) {
	r := NuevoRepositorio()
	if err := r.RegistrarUsuario("Ana Lopez", "ana@example.com"); err != nil {
		t.Fatalf("No se esperaba error al registrar usuario: %v", err)
	}
	if err := r.RegistrarUsuario("Ana Lopez", "ANA@example.com"); err != ErrCorreoDuplicado {
		t.Fatalf("Se esperaba ErrCorreoDuplicado, se obtuvo: %v", err)
	}
	if r.ContarUsuarios() != 1 {
		t.Fatalf("Se esperaba 1 usuario, se obtuvieron %d", r.ContarUsuarios())
	}
}

func TestObtenerLibroPorPosicion(t *testing.T) {
	r := NuevoRepositorio()
	if err := r.AgregarLibro("El principito", "Antoine de Saint-Exupery"); err != nil {
		t.Fatal(err)
	}
	libro, err := r.ObtenerLibroPorPosicion(1)
	if err != nil {
		t.Fatal(err)
	}
	if libro.Titulo() != "El principito" {
		t.Fatalf("Titulo inesperado: %s", libro.Titulo())
	}
	if _, err := r.ObtenerLibroPorPosicion(2); err != ErrLibroNoEncontrado {
		t.Fatalf("Se esperaba ErrLibroNoEncontrado, se obtuvo: %v", err)
	}
}
