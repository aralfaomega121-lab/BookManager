package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/aralfaomega121-lab/BookManager/administracion"
	"github.com/aralfaomega121-lab/BookManager/catalogo"
	"github.com/aralfaomega121-lab/BookManager/lectura"
	"github.com/aralfaomega121-lab/BookManager/repositorio"
	"github.com/aralfaomega121-lab/BookManager/resumen"
)

func mostrarUsuarios(registros *repositorio.Repositorio) {
	lista := registros.ObtenerUsuarios()
	if len(lista) == 0 {
		fmt.Println("No hay usuarios registrados.")
		return
	}

	fmt.Println("\n--- USUARIOS REGISTRADOS ---")
	for i, usuario := range lista {
		fmt.Printf("%d. %s - %s\n", i+1, usuario.Nombre(), usuario.Correo())
	}
}

func mostrarLibros(registros *repositorio.Repositorio) {
	lista := registros.ObtenerLibros()
	if len(lista) == 0 {
		fmt.Println("No hay libros registrados.")
		return
	}

	fmt.Println("\n--- LIBROS REGISTRADOS ---")
	for i, libro := range lista {
		fmt.Printf("%d. %s - %s\n", i+1, libro.Titulo(), libro.Autor())
	}
}

func main() {
	lector := bufio.NewScanner(os.Stdin)
	registros := repositorio.NuevoRepositorio()

	for {
		fmt.Println("\n===== BOOKMANAGER =====")
		fmt.Println("Sistema de Gestion de Libros Electronicos")
		fmt.Println("1. Gestion de usuarios")
		fmt.Println("2. Gestion de libros")
		fmt.Println("3. Busqueda y catalogo")
		fmt.Println("4. Lectura y descarga")
		fmt.Println("5. Administracion")
		fmt.Println("6. Resumen de registros")
		fmt.Println("0. Salir")
		if !lector.Scan() {
			return
		}

		opcion := strings.TrimSpace(lector.Text())

		switch opcion {
		case "1":
			fmt.Println("\n--- GESTION DE USUARIOS ---")
			fmt.Println("1. Registrar usuario")
			fmt.Println("2. Mostrar usuarios")
			fmt.Print("Seleccione una opcion: ")
			if !lector.Scan() {
				return
			}

			switch strings.TrimSpace(lector.Text()) {
			case "1":
				fmt.Print("Ingrese el nombre: ")
				if !lector.Scan() {
					return
				}
				nombre := strings.TrimSpace(lector.Text())
				fmt.Print("Ingrese el correo: ")
				if !lector.Scan() {
					return
				}
				correo := strings.TrimSpace(lector.Text())

				if err := registros.RegistrarUsuario(nombre, correo); err != nil {
					fmt.Println("No se pudo registrar el usuario:", err)
				} else {
					fmt.Println("Usuario registrado correctamente.")
				}
			case "2":
				mostrarUsuarios(registros)
			default:
				fmt.Println("Opcion no valida.")
			}

		case "2":
			fmt.Println("\n--- GESTION DE LIBROS ---")
			fmt.Println("1. Agregar libro")
			fmt.Println("2. Mostrar libros")
			fmt.Print("Seleccione una opcion: ")
			if !lector.Scan() {
				return
			}

			switch strings.TrimSpace(lector.Text()) {
			case "1":
				fmt.Print("Ingrese el titulo: ")
				if !lector.Scan() {
					return
				}
				titulo := strings.TrimSpace(lector.Text())
				fmt.Print("Ingrese el autor: ")
				if !lector.Scan() {
					return
				}
				autor := strings.TrimSpace(lector.Text())

				if err := registros.AgregarLibro(titulo, autor); err != nil {
					fmt.Println("No se pudo registrar el libro:", err)
				} else {
					fmt.Println("Libro registrado correctamente.")
				}
			case "2":
				mostrarLibros(registros)
			default:
				fmt.Println("Opcion no valida.")
			}

		case "3":
			fmt.Println("\n--- BUSQUEDA DE LIBROS ---")
			fmt.Print("Ingrese el titulo o una palabra: ")
			if !lector.Scan() {
				return
			}
			texto := strings.TrimSpace(lector.Text())
			if texto == "" {
				fmt.Println("Debe ingresar una palabra.")
				continue
			}

			resultados := catalogo.BuscarPorTitulo(registros.ObtenerLibros(), texto)
			if len(resultados) == 0 {
				fmt.Println("No se encontraron libros.")
			} else {
				fmt.Println("Libros encontrados:")
				for i, libro := range resultados {
					fmt.Printf("%d. %s - %s\n", i+1, libro.Titulo(), libro.Autor())
				}
			}

		case "4":
			fmt.Println("\n--- LECTURA Y DESCARGA ---")
			fmt.Println("1. Leer libro de ejemplo")
			fmt.Println("2. Descargar libro de ejemplo")
			fmt.Print("Seleccione una opcion: ")
			if !lector.Scan() {
				return
			}

			switch strings.TrimSpace(lector.Text()) {
			case "1":
				lectura.LeerEjemplo()
			case "2":
				lectura.DescargarEjemplo()
			default:
				fmt.Println("Opcion no valida.")
			}

		case "5":
			administracion.MostrarEstadisticas(registros.ContarLibros(), registros.ContarUsuarios())

		case "6":
			fmt.Println("\n--- RESUMEN DE REGISTROS ---")
			for _, libro := range registros.ObtenerLibros() {
				resumen.MostrarResumen(libro)
			}
			for _, usuario := range registros.ObtenerUsuarios() {
				resumen.MostrarResumen(usuario)
			}

		case "0":
			fmt.Println("Gracias por utilizar BookManager.")
			return
		default:
			fmt.Println("Opcion no valida.")
		}
	}
}
