package administracion

import "fmt"

// MostrarEstadisticas presenta las cantidades recibidas del repositorio.
func MostrarEstadisticas(totalLibros, totalUsuarios int) {
	fmt.Println("\n--- ESTADISTICAS DE BOOKMANAGER ---")
	fmt.Println("Libros registrados:", totalLibros)
	fmt.Println("Usuarios registrados:", totalUsuarios)
}
