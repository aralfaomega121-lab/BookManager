package repositorio

import (
	"errors"
	"strings"
	"sync"

	"github.com/aralfaomega121-lab/BookManager/libros"
	"github.com/aralfaomega121-lab/BookManager/usuarios"
)

var (
	// ErrCorreoDuplicado indica que ya existe un usuario con ese correo.
	ErrCorreoDuplicado = errors.New("el correo ya esta registrado")
	// ErrLibroNoEncontrado indica que la posicion solicitada no existe.
	ErrLibroNoEncontrado = errors.New("libro no encontrado")
)

// Repositorio administra los libros y usuarios registrados en memoria.
// Los slices son privados y solo se modifican mediante sus metodos.
type Repositorio struct {
	librosMu   sync.RWMutex
	libros     []libros.Libro
	usuariosMu sync.RWMutex
	usuarios   []usuarios.Usuario
}

// NuevoRepositorio crea un repositorio vacio para una ejecucion de BookManager.
func NuevoRepositorio() *Repositorio {
	return &Repositorio{}
}

// AgregarLibro valida y agrega un libro al repositorio.
func (r *Repositorio) AgregarLibro(titulo, autor string) error {
	nuevo, err := libros.NuevoLibro(titulo, autor)
	if err != nil {
		return err
	}

	r.librosMu.Lock()
	defer r.librosMu.Unlock()

	r.libros = append(r.libros, *nuevo)
	return nil
}

// RegistrarUsuario valida y registra un usuario si su correo no existe.
func (r *Repositorio) RegistrarUsuario(nombre, correo string) error {
	nuevo, err := usuarios.NuevoUsuario(nombre, correo)
	if err != nil {
		return err
	}

	r.usuariosMu.Lock()
	defer r.usuariosMu.Unlock()

	for _, registrado := range r.usuarios {
		if strings.EqualFold(registrado.Correo(), nuevo.Correo()) {
			return ErrCorreoDuplicado
		}
	}

	r.usuarios = append(r.usuarios, *nuevo)
	return nil
}

// ObtenerLibros devuelve una copia de los libros registrados.
func (r *Repositorio) ObtenerLibros() []libros.Libro {
	r.librosMu.RLock()
	defer r.librosMu.RUnlock()

	copia := make([]libros.Libro, len(r.libros))
	copy(copia, r.libros)
	return copia
}

// ObtenerUsuarios devuelve una copia de los usuarios registrados.
func (r *Repositorio) ObtenerUsuarios() []usuarios.Usuario {
	r.usuariosMu.RLock()
	defer r.usuariosMu.RUnlock()

	copia := make([]usuarios.Usuario, len(r.usuarios))
	copy(copia, r.usuarios)
	return copia
}

// ObtenerLibroPorPosicion devuelve el libro ubicado en una posicion que inicia en 1.
func (r *Repositorio) ObtenerLibroPorPosicion(posicion int) (libros.Libro, error) {
	r.librosMu.RLock()
	defer r.librosMu.RUnlock()

	if posicion < 1 || posicion > len(r.libros) {
		return libros.Libro{}, ErrLibroNoEncontrado
	}

	return r.libros[posicion-1], nil
}

// ContarLibros devuelve la cantidad de libros registrados.
func (r *Repositorio) ContarLibros() int {
	r.librosMu.RLock()
	defer r.librosMu.RUnlock()
	return len(r.libros)
}

// ContarUsuarios devuelve la cantidad de usuarios registrados.
func (r *Repositorio) ContarUsuarios() int {
	r.usuariosMu.RLock()
	defer r.usuariosMu.RUnlock()
	return len(r.usuarios)
}
