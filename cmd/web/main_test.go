package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aralfaomega121-lab/BookManager/repositorio"
)

// TestEstadisticas comprueba el codigo HTTP y el JSON.
func TestEstadisticas(t *testing.T) {
	servidor := nuevoServidor(repositorio.NuevoRepositorio())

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
	servidor := nuevoServidor(repositorio.NuevoRepositorio())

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
	servidor := nuevoServidor(repositorio.NuevoRepositorio())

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

// TestRegistroUsuarioDuplicado comprueba que la API rechace correos repetidos.
func TestRegistroUsuarioDuplicado(t *testing.T) {
	servidor := nuevoServidor(repositorio.NuevoRepositorio())
	cuerpo := `{"nombre":"Ana Lopez","correo":"ana@example.com"}`

	for intento := 1; intento <= 2; intento++ {
		solicitud := httptest.NewRequest(http.MethodPost, "/api/usuarios", strings.NewReader(cuerpo))
		solicitud.Header.Set("Content-Type", "application/json")
		respuesta := httptest.NewRecorder()
		servidor.ServeHTTP(respuesta, solicitud)

		esperado := http.StatusCreated
		if intento == 2 {
			esperado = http.StatusConflict
		}
		if respuesta.Code != esperado {
			t.Fatalf("Intento %d: se esperaba HTTP %d, se obtuvo %d", intento, esperado, respuesta.Code)
		}
	}
}

// TestResumenIncluyeLibrosYUsuarios comprueba el uso polimorfico de Resumible.
func TestResumenIncluyeLibrosYUsuarios(t *testing.T) {
	registros := repositorio.NuevoRepositorio()
	if err := registros.AgregarLibro("El principito", "Antoine de Saint-Exupery"); err != nil {
		t.Fatal(err)
	}
	if err := registros.RegistrarUsuario("Ana Lopez", "ana@example.com"); err != nil {
		t.Fatal(err)
	}
	servidor := nuevoServidor(registros)
	respuesta := httptest.NewRecorder()
	servidor.ServeHTTP(respuesta, httptest.NewRequest(http.MethodGet, "/api/resumen", nil))

	if respuesta.Code != http.StatusOK {
		t.Fatalf("Se esperaba HTTP 200, se obtuvo %d", respuesta.Code)
	}
	var datos []map[string]string
	if err := json.Unmarshal(respuesta.Body.Bytes(), &datos); err != nil {
		t.Fatalf("JSON de resumen invalido: %v", err)
	}
	if len(datos) != 2 {
		t.Fatalf("Se esperaban 2 resumenes, se obtuvieron %d", len(datos))
	}
}

// TestOchoServiciosWeb comprueba las ocho rutas HTTP implementadas.
func TestOchoServiciosWeb(t *testing.T) {
	servidor := nuevoServidor(repositorio.NuevoRepositorio())

	registrarLibro := httptest.NewRequest(http.MethodPost, "/api/libros", strings.NewReader(`{"titulo":"El principito","autor":"Antoine de Saint-Exupery"}`))
	registrarLibro.Header.Set("Content-Type", "application/json")
	respuestaLibro := httptest.NewRecorder()
	servidor.ServeHTTP(respuestaLibro, registrarLibro)
	if respuestaLibro.Code != http.StatusCreated {
		t.Fatalf("POST /api/libros: se esperaba 201 y se obtuvo %d", respuestaLibro.Code)
	}

	registrarUsuario := httptest.NewRequest(http.MethodPost, "/api/usuarios", strings.NewReader(`{"nombre":"Ana Lopez","correo":"ana@example.com"}`))
	registrarUsuario.Header.Set("Content-Type", "application/json")
	respuestaUsuario := httptest.NewRecorder()
	servidor.ServeHTTP(respuestaUsuario, registrarUsuario)
	if respuestaUsuario.Code != http.StatusCreated {
		t.Fatalf("POST /api/usuarios: se esperaba 201 y se obtuvo %d", respuestaUsuario.Code)
	}

	consultas := []struct {
		ruta   string
		metodo string
	}{
		{ruta: "/api/libros", metodo: http.MethodGet},
		{ruta: "/api/libros/buscar?titulo=principito", metodo: http.MethodGet},
		{ruta: "/api/libros/1", metodo: http.MethodGet},
		{ruta: "/api/usuarios", metodo: http.MethodGet},
		{ruta: "/api/estadisticas", metodo: http.MethodGet},
		{ruta: "/api/resumen", metodo: http.MethodGet},
	}

	for _, consulta := range consultas {
		t.Run(consulta.ruta, func(t *testing.T) {
			respuesta := httptest.NewRecorder()
			servidor.ServeHTTP(respuesta, httptest.NewRequest(consulta.metodo, consulta.ruta, nil))
			if respuesta.Code != http.StatusOK {
				t.Errorf("%s: se esperaba HTTP 200 y se obtuvo %d", consulta.ruta, respuesta.Code)
			}
		})
	}
}
