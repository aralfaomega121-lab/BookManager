package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/aralfaomega121-lab/BookManager/libros"
	"github.com/aralfaomega121-lab/BookManager/resumen"
	"github.com/aralfaomega121-lab/BookManager/usuarios"
)

// libroJSON representa los datos de un libro en la API.
type libroJSON struct {
	Titulo string `json:"titulo"`
	Autor  string `json:"autor"`
}

// usuarioJSON representa los datos de un usuario en la API.
type usuarioJSON struct {
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
}

// escribirError devuelve mensajes de error en formato JSON.
func escribirError(w http.ResponseWriter, codigo int, mensaje string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": mensaje,
	})
}

func nuevoServidor() http.Handler {
	mux := http.NewServeMux()
	var librosMu sync.RWMutex
	var usuariosMu sync.RWMutex

	// GET /api/libros consulta los libros registrados.
	mux.HandleFunc("GET /api/libros", func(w http.ResponseWriter, r *http.Request) {
		librosMu.RLock()
		registrados := libros.ObtenerLibros()
		librosMu.RUnlock()

		respuesta := make([]libroJSON, 0, len(registrados))

		for _, libro := range registrados {
			respuesta = append(respuesta, libroJSON{
				Titulo: libro.Titulo(),
				Autor:  libro.Autor(),
			})
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(respuesta); err != nil {
			log.Printf("Error al responder libros: %v", err)
		}
	})

	// POST /api/libros valida y registra un nuevo libro.
	mux.HandleFunc("POST /api/libros", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		var datos libroJSON

		if err := decoder.Decode(&datos); err != nil {
			escribirError(w, http.StatusBadRequest, "JSON invalido: "+err.Error())
			return
		}

		nuevo, err := libros.NuevoLibro(datos.Titulo, datos.Autor)
		if err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}

		librosMu.Lock()
		libros.AgregarLibro(nuevo.Titulo(), nuevo.Autor())
		librosMu.Unlock()

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)

		if err := json.NewEncoder(w).Encode(libroJSON{
			Titulo: nuevo.Titulo(),
			Autor:  nuevo.Autor(),
		}); err != nil {
			log.Printf("Error al responder libro creado: %v", err)
		}
	})

	// GET /api/libros/buscar busca libros por una parte del titulo.
	mux.HandleFunc("GET /api/libros/buscar", func(w http.ResponseWriter, r *http.Request) {
		termino := strings.TrimSpace(r.URL.Query().Get("titulo"))

		if termino == "" {
			escribirError(w, http.StatusBadRequest, "Debe indicar un titulo para buscar")
			return
		}

		librosMu.RLock()
		registrados := libros.ObtenerLibros()
		librosMu.RUnlock()

		resultados := make([]libroJSON, 0)

		for _, libro := range registrados {
			if strings.Contains(strings.ToLower(libro.Titulo()), strings.ToLower(termino)) {
				resultados = append(resultados, libroJSON{
					Titulo: libro.Titulo(),
					Autor:  libro.Autor(),
				})
			}
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		if err := json.NewEncoder(w).Encode(resultados); err != nil {
			log.Printf("Error al responder busqueda: %v", err)
		}
	})

	// GET /api/libros/{id} consulta un libro por su posicion.
	mux.HandleFunc("GET /api/libros/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))

		if err != nil || id < 1 {
			escribirError(w, http.StatusBadRequest, "ID de libro invalido")
			return
		}

		librosMu.RLock()
		registrados := libros.ObtenerLibros()
		librosMu.RUnlock()

		if id > len(registrados) {
			escribirError(w, http.StatusNotFound, "Libro no encontrado")
			return
		}

		libro := registrados[id-1]

		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		if err := json.NewEncoder(w).Encode(libroJSON{
			Titulo: libro.Titulo(),
			Autor:  libro.Autor(),
		}); err != nil {
			log.Printf("Error al responder libro: %v", err)
		}
	})

	// POST /api/usuarios registra usuarios y evita correos duplicados.
	mux.HandleFunc("POST /api/usuarios", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		var datos usuarioJSON

		if err := decoder.Decode(&datos); err != nil {
			escribirError(w, http.StatusBadRequest, "JSON invalido: "+err.Error())
			return
		}

		nuevo, err := usuarios.NuevoUsuario(datos.Nombre, datos.Correo)
		if err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}

		// Protegemos la comprobacion y el registro con un mutex.
		usuariosMu.Lock()

		for _, registrado := range usuarios.ObtenerUsuarios() {
			if strings.EqualFold(registrado.Correo(), nuevo.Correo()) {
				usuariosMu.Unlock()
				escribirError(w, http.StatusConflict, "El correo ya esta registrado")
				return
			}
		}

		usuarios.RegistrarUsuario(nuevo.Nombre(), nuevo.Correo())
		usuariosMu.Unlock()

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)

		if err := json.NewEncoder(w).Encode(usuarioJSON{
			Nombre: nuevo.Nombre(),
			Correo: nuevo.Correo(),
		}); err != nil {
			log.Printf("Error al responder usuario creado: %v", err)
		}
	})

	// GET /api/usuarios consulta los usuarios registrados.
	mux.HandleFunc("GET /api/usuarios", func(w http.ResponseWriter, r *http.Request) {
		usuariosMu.RLock()
		registrados := usuarios.ObtenerUsuarios()
		usuariosMu.RUnlock()

		respuesta := make([]usuarioJSON, 0, len(registrados))

		for _, usuario := range registrados {
			respuesta = append(respuesta, usuarioJSON{
				Nombre: usuario.Nombre(),
				Correo: usuario.Correo(),
			})
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		if err := json.NewEncoder(w).Encode(respuesta); err != nil {
			log.Printf("Error al responder usuarios: %v", err)
		}
	})

	// GET /api/estadisticas muestra la cantidad de libros y usuarios.
	mux.HandleFunc("GET /api/estadisticas", func(w http.ResponseWriter, r *http.Request) {
		// Consultamos las listas de forma segura.
		librosMu.RLock()
		totalLibros := len(libros.ObtenerLibros())
		librosMu.RUnlock()

		usuariosMu.RLock()
		totalUsuarios := len(usuarios.ObtenerUsuarios())
		usuariosMu.RUnlock()

		// Enviamos las estadisticas en formato JSON.
		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		respuesta := map[string]int{
			"total_libros":   totalLibros,
			"total_usuarios": totalUsuarios,
		}

		if err := json.NewEncoder(w).Encode(respuesta); err != nil {
			log.Printf("Error al responder estadisticas: %v", err)
		}
	})

	// GET /api/resumen utiliza una interfaz para resumir libros y usuarios.
	mux.HandleFunc("GET /api/resumen", func(w http.ResponseWriter, r *http.Request) {
		librosMu.RLock()
		listaLibros := libros.ObtenerLibros()
		librosMu.RUnlock()

		usuariosMu.RLock()
		listaUsuarios := usuarios.ObtenerUsuarios()
		usuariosMu.RUnlock()

		respuesta := make([]map[string]string, 0, len(listaLibros)+len(listaUsuarios))

		// Una misma funcion trabaja con Libro y Usuario.
		agregar := func(tipo string, elemento resumen.Resumible) {
			respuesta = append(respuesta, map[string]string{
				"tipo":    tipo,
				"resumen": elemento.Resumen(),
			})
		}

		for _, libro := range listaLibros {
			agregar("libro", libro)
		}

		for _, usuario := range listaUsuarios {
			agregar("usuario", usuario)
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		if err := json.NewEncoder(w).Encode(respuesta); err != nil {
			log.Printf("Error al responder resumen: %v", err)
		}
	})

	return mux
}

// main inicia el servidor web de BookManager.
func main() {
	log.Println("Servidor BookManager disponible en http://127.0.0.1:8080/api/libros")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nuevoServidor()))
}
