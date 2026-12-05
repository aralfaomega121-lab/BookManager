package usuarios

import "testing"

// TestNuevoUsuario comprueba la validacion de usuarios.
func TestNuevoUsuario(t *testing.T) {

	// Prueba 1: registrar un usuario correcto.
	usuario, err := NuevoUsuario("Ana Lopez", "ana@example.com")

	if err != nil {
		t.Fatal("No se pudo crear un usuario valido:", err)
	}

	if usuario.Nombre() != "Ana Lopez" {
		t.Error("El nombre registrado es incorrecto")
	}

	// Prueba 2: rechazar un nombre vacio.
	_, err = NuevoUsuario("", "ana@example.com")

	if err == nil {
		t.Error("El sistema permitio un nombre vacio")
	}

	// Prueba 3: rechazar un correo sin arroba.
	_, err = NuevoUsuario("Carlos Perez", "carlosgmail.com")

	if err == nil {
		t.Error("El sistema permitio un correo incorrecto")
	}
}
