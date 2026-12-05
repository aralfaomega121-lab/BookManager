package usuarios

import (
	"fmt"
	"strings"
)

// Usuario representa una persona registrada.
type Usuario struct {
	nombre string
	correo string
}

// Nombre permite consultar el nombre del usuario.
func (u Usuario) Nombre() string {
	return u.nombre
}

// SetNombre valida y modifica el nombre del usuario.
func (u *Usuario) SetNombre(nuevo string) error {
	nuevo = strings.TrimSpace(nuevo)

	if nuevo == "" {
		return fmt.Errorf("el nombre no puede estar vacio")
	}

	u.nombre = nuevo
	return nil
}

// SetCorreo valida y modifica el correo del usuario.
func (u *Usuario) SetCorreo(nuevo string) error {
	nuevo = strings.TrimSpace(nuevo)

	if nuevo == "" {
		return fmt.Errorf("el correo no puede estar vacio")
	}

	if strings.Count(nuevo, "@") != 1 || strings.ContainsAny(nuevo, " \t") {
		return fmt.Errorf("el formato del correo no es valido")
	}

	u.correo = nuevo
	return nil
}

// Resumen devuelve la informacion principal del usuario.
func (u Usuario) Resumen() string {
	return fmt.Sprintf("Usuario: %s | Correo: %s", u.Nombre(), u.Correo())
}

// Lista de usuarios registrados.
var listaUsuarios []Usuario

// RegistrarUsuario agrega un usuario despues de validar sus datos.
func RegistrarUsuario(nombre string, correo string) {
	nuevo, err := NuevoUsuario(nombre, correo)
	if err != nil {
		fmt.Println("No se pudo registrar el usuario:", err)
		return
	}

	for _, usuario := range listaUsuarios {
		if strings.EqualFold(usuario.Correo(), nuevo.Correo()) {
			fmt.Println("Este correo ya esta registrado.")
			return
		}
	}

	listaUsuarios = append(listaUsuarios, *nuevo)
	fmt.Println("Usuario registrado correctamente.")
}

// MostrarUsuarios presenta los usuarios registrados.
func MostrarUsuarios() {
	if len(listaUsuarios) == 0 {
		fmt.Println("No hay usuarios registrados.")
		return
	}

	fmt.Println("\n--- USUARIOS REGISTRADOS ---")

	for i, usuario := range listaUsuarios {
		fmt.Printf("%d. %s - %s\n",
			i+1, usuario.Nombre(), usuario.Correo())
	}
}

// ContarUsuarios devuelve la cantidad de usuarios.
func ContarUsuarios() int {
	return len(listaUsuarios)
}

// ObtenerUsuarios devuelve una copia de los usuarios registrados.
func ObtenerUsuarios() []Usuario {
	copia := make([]Usuario, len(listaUsuarios))
	copy(copia, listaUsuarios)
	return copia
}

// Correo permite consultar el correo del usuario.
func (u Usuario) Correo() string {
	return u.correo
}

// NuevoUsuario crea un usuario y valida sus datos.
func NuevoUsuario(nombre, correo string) (*Usuario, error) {
	usuario := &Usuario{}

	if err := usuario.SetNombre(nombre); err != nil {
		return nil, err
	}

	if err := usuario.SetCorreo(correo); err != nil {
		return nil, err
	}

	return usuario, nil
}
