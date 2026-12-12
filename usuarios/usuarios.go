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

// Correo permite consultar el correo del usuario.
func (u Usuario) Correo() string {
	return u.correo
}

// Resumen devuelve la informacion principal del usuario.
func (u Usuario) Resumen() string {
	return fmt.Sprintf("Usuario: %s | Correo: %s", u.Nombre(), u.Correo())
}

// NuevoUsuario crea un usuario y valida sus datos mediante los setters.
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
