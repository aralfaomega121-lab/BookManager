package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestEstadisticas comprueba el codigo HTTP y el JSON.
func TestEstadisticas(t *testing.T) {
	servidor := nuevoServidor()

	solicitud := httptest.NewRequest(
		http.MethodGet, "/api/estadisticas", nil,
	)
	respuesta := httptest.NewRecorder()

	servidor.ServeHTTP(respuesta, solicitud)

	if respuesta.Code != http.StatusOK {
		t.Fatalf("Se esperaba HTTP 200, se obtuvo %d", respuesta.Code)
	}

	var datos map[string]int
	if err := json.Unmarshal(respuesta.Body.Bytes(), &datos); err != nil {
		t.Fatalf("JSON invalido: %v", err)
	}

	if _, existe := datos["total_libros"]; !existe {
		t.Error("Falta el campo total_libros")
	}

	if _, existe := datos["total_usuarios"]; !existe {
		t.Error("Falta el campo total_usuarios")
	}
}

// TestRegistroYConsultaLibro comprueba POST y GET de libros.
func TestRegistroYConsultaLibro(t *testing.T) {
	servidor := nuevoServidor()

	datos := `{"titulo":"Libro de prueba API","autor":"Autor de prueba"}`

	solicitud := httptest.NewRequest(
		http.MethodPost,
		"/api/libros",
		strings.NewReader(datos),
	)
	solicitud.Header.Set("Content-Type", "application/json")

	respuesta := httptest.NewRecorder()
	servidor.ServeHTTP(respuesta, solicitud)

	if respuesta.Code != http.StatusCreated {
		t.Fatalf("Se esperaba HTTP 201, se obtuvo %d: %s",
			respuesta.Code, respuesta.Body.String())
	}

	consulta := httptest.NewRequest(
		http.MethodGet, "/api/libros", nil,
	)
	resultado := httptest.NewRecorder()
	servidor.ServeHTTP(resultado, consulta)

	if resultado.Code != http.StatusOK {
		t.Fatalf("Se esperaba HTTP 200, se obtuvo %d", resultado.Code)
	}

	var registrados []libroJSON
	if err := json.Unmarshal(resultado.Body.Bytes(), &registrados); err != nil {
		t.Fatalf("JSON de consulta invalido: %v", err)
	}

	encontrado := false

	for _, libro := range registrados {
		if libro.Titulo == "Libro de prueba API" &&
			libro.Autor == "Autor de prueba" {
			encontrado = true
			break
		}
	}

	if !encontrado {
		t.Error("El libro registrado no aparece en la consulta")
	}
}

// TestErroresHTTP comprueba las respuestas de error del servidor.
func TestErroresHTTP(t *testing.T) {
	servidor := nuevoServidor()

	casos := []struct {
		nombre   string
		metodo   string
		ruta     string
		cuerpo   string
		esperado int
	}{
		{
			nombre:   "JSON incorrecto",
			metodo:   http.MethodPost,
			ruta:     "/api/libros",
			cuerpo:   `{"titulo":`,
			esperado: http.StatusBadRequest,
		},
		{
			nombre:   "Libro sin titulo",
			metodo:   http.MethodPost,
			ruta:     "/api/libros",
			cuerpo:   `{"titulo":"","autor":"Autor de prueba"}`,
			esperado: http.StatusBadRequest,
		},
		{
			nombre:   "Libro inexistente",
			metodo:   http.MethodGet,
			ruta:     "/api/libros/999999",
			cuerpo:   "",
			esperado: http.StatusNotFound,
		},
		{
			nombre:   "Metodo no permitido",
			metodo:   http.MethodPost,
			ruta:     "/api/estadisticas",
			cuerpo:   "",
			esperado: http.StatusMethodNotAllowed,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			solicitud := httptest.NewRequest(
				caso.metodo,
				caso.ruta,
				strings.NewReader(caso.cuerpo),
			)

			respuesta := httptest.NewRecorder()
			servidor.ServeHTTP(respuesta, solicitud)

			if respuesta.Code != caso.esperado {
				t.Errorf(
					"Se esperaba HTTP %d, se obtuvo %d",
					caso.esperado,
					respuesta.Code,
				)
			}
		})
	}
}
