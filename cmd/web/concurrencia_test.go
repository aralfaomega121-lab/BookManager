package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/aralfaomega121-lab/BookManager/repositorio"
)

// TestSolicitudesSimultaneas comprueba registros y consultas concurrentes.
func TestSolicitudesSimultaneas(t *testing.T) {
	servidor := nuevoServidor(repositorio.NuevoRepositorio())
	const cantidad = 20

	// Obtenemos el numero inicial de libros.
	inicio := httptest.NewRecorder()
	servidor.ServeHTTP(inicio,
		httptest.NewRequest(http.MethodGet, "/api/estadisticas", nil))

	if inicio.Code != http.StatusOK {
		t.Fatalf("Error al consultar estadisticas iniciales: %d", inicio.Code)
	}

	var antes struct {
		TotalLibros int `json:"total_libros"`
	}
	if err := json.Unmarshal(inicio.Body.Bytes(), &antes); err != nil {
		t.Fatal("JSON inicial invalido:", err)
	}

	var grupo sync.WaitGroup
	errores := make(chan string, cantidad*2)

	for i := 0; i < cantidad; i++ {
		grupo.Add(2)

		// Registramos un libro mediante POST.
		go func(numero int) {
			defer grupo.Done()

			datos := fmt.Sprintf(
				`{"titulo":"Libro simultaneo %d","autor":"Autor de prueba"}`,
				numero,
			)

			peticion := httptest.NewRequest(
				http.MethodPost, "/api/libros", strings.NewReader(datos))
			peticion.Header.Set("Content-Type", "application/json")

			respuesta := httptest.NewRecorder()
			servidor.ServeHTTP(respuesta, peticion)

			if respuesta.Code != http.StatusCreated {
				errores <- fmt.Sprintf("POST %d devolvio HTTP %d",
					numero, respuesta.Code)
			}
		}(i)

		// Consultamos libros simultaneamente mediante GET.
		go func() {
			defer grupo.Done()

			peticion := httptest.NewRequest(
				http.MethodGet, "/api/libros", nil)
			respuesta := httptest.NewRecorder()

			servidor.ServeHTTP(respuesta, peticion)

			if respuesta.Code != http.StatusOK {
				errores <- fmt.Sprintf(
					"GET devolvio HTTP %d", respuesta.Code)
			}
		}()
	}

	// Esperamos que terminen todas las solicitudes.
	grupo.Wait()
	close(errores)

	for mensaje := range errores {
		t.Error(mensaje)
	}

	// Comprobamos que no se perdieron registros.
	final := httptest.NewRecorder()
	servidor.ServeHTTP(final,
		httptest.NewRequest(http.MethodGet, "/api/estadisticas", nil))

	if final.Code != http.StatusOK {
		t.Fatalf("Error al consultar estadisticas finales: %d", final.Code)
	}

	var despues struct {
		TotalLibros int `json:"total_libros"`
	}
	if err := json.Unmarshal(final.Body.Bytes(), &despues); err != nil {
		t.Fatal("JSON final invalido:", err)
	}

	esperado := antes.TotalLibros + cantidad

	if despues.TotalLibros != esperado {
		t.Errorf("Se esperaban %d libros, se obtuvieron %d",
			esperado, despues.TotalLibros)
	}
}
