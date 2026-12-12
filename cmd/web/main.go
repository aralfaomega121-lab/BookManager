package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/aralfaomega121-lab/BookManager/catalogo"
	"github.com/aralfaomega121-lab/BookManager/repositorio"
	"github.com/aralfaomega121-lab/BookManager/resumen"
)

type libroJSON struct {
	Titulo string `json:"titulo"`
	Autor  string `json:"autor"`
}

type usuarioJSON struct {
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
}

// escribirError devuelve un mensaje de error en formato JSON.
func escribirError(w http.ResponseWriter, codigo int, mensaje string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": mensaje})
}

// nuevoServidor crea la API utilizando un repositorio compartido por sus handlers.
func nuevoServidor(registros *repositorio.Repositorio) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/libros", func(w http.ResponseWriter, r *http.Request) {
		registrados := registros.ObtenerLibros()
		respuesta := make([]libroJSON, 0, len(registrados))
		for _, libro := range registrados {
			respuesta = append(respuesta, libroJSON{Titulo: libro.Titulo(), Autor: libro.Autor()})
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(respuesta); err != nil {
			log.Printf("Error al responder libros: %v", err)
		}
	})

	mux.HandleFunc("POST /api/libros", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var datos libroJSON
		if err := decoder.Decode(&datos); err != nil {
			escribirError(w, http.StatusBadRequest, "JSON invalido: "+err.Error())
			return
		}
		if err := registros.AgregarLibro(datos.Titulo, datos.Autor); err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		respuesta := libroJSON{Titulo: strings.TrimSpace(datos.Titulo), Autor: strings.TrimSpace(datos.Autor)}
		if err := json.NewEncoder(w).Encode(respuesta); err != nil {
			log.Printf("Error al responder libro creado: %v", err)
		}
	})

	mux.HandleFunc("GET /api/libros/buscar", func(w http.ResponseWriter, r *http.Request) {
		termino := strings.TrimSpace(r.URL.Query().Get("titulo"))
		if termino == "" {
			escribirError(w, http.StatusBadRequest, "Debe indicar un titulo para buscar")
			return
		}
		coincidencias := catalogo.BuscarPorTitulo(registros.ObtenerLibros(), termino)
		respuesta := make([]libroJSON, 0, len(coincidencias))
		for _, libro := range coincidencias {
			respuesta = append(respuesta, libroJSON{Titulo: libro.Titulo(), Autor: libro.Autor()})
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(respuesta); err != nil {
			log.Printf("Error al responder busqueda: %v", err)
		}
	})

	mux.HandleFunc("GET /api/libros/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 {
			escribirError(w, http.StatusBadRequest, "Posicion de libro invalida")
			return
		}
		libro, err := registros.ObtenerLibroPorPosicion(id)
		if errors.Is(err, repositorio.ErrLibroNoEncontrado) {
			escribirError(w, http.StatusNotFound, err.Error())
			return
		}
		if err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(libroJSON{Titulo: libro.Titulo(), Autor: libro.Autor()}); err != nil {
			log.Printf("Error al responder libro: %v", err)
		}
	})

	mux.HandleFunc("POST /api/usuarios", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var datos usuarioJSON
		if err := decoder.Decode(&datos); err != nil {
			escribirError(w, http.StatusBadRequest, "JSON invalido: "+err.Error())
			return
		}
		if err := registros.RegistrarUsuario(datos.Nombre, datos.Correo); err != nil {
			if errors.Is(err, repositorio.ErrCorreoDuplicado) {
				escribirError(w, http.StatusConflict, err.Error())
			} else {
				escribirError(w, http.StatusBadRequest, err.Error())
			}
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		respuesta := usuarioJSON{Nombre: strings.TrimSpace(datos.Nombre), Correo: strings.TrimSpace(datos.Correo)}
		if err := json.NewEncoder(w).Encode(respuesta); err != nil {
			log.Printf("Error al responder usuario creado: %v", err)
		}
	})

	mux.HandleFunc("GET /api/usuarios", func(w http.ResponseWriter, r *http.Request) {
		registrados := registros.ObtenerUsuarios()
		respuesta := make([]usuarioJSON, 0, len(registrados))
		for _, usuario := range registrados {
			respuesta = append(respuesta, usuarioJSON{Nombre: usuario.Nombre(), Correo: usuario.Correo()})
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(respuesta); err != nil {
			log.Printf("Error al responder usuarios: %v", err)
		}
	})

	mux.HandleFunc("GET /api/estadisticas", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		respuesta := map[string]int{
			"total_libros":   registros.ContarLibros(),
			"total_usuarios": registros.ContarUsuarios(),
		}
		if err := json.NewEncoder(w).Encode(respuesta); err != nil {
			log.Printf("Error al responder estadisticas: %v", err)
		}
	})

	mux.HandleFunc("GET /api/resumen", func(w http.ResponseWriter, r *http.Request) {
		listaLibros := registros.ObtenerLibros()
		listaUsuarios := registros.ObtenerUsuarios()
		respuesta := make([]map[string]string, 0, len(listaLibros)+len(listaUsuarios))
		agregar := func(tipo string, elemento resumen.Resumible) {
			respuesta = append(respuesta, map[string]string{"tipo": tipo, "resumen": elemento.Resumen()})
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

func main() {
	registros := repositorio.NuevoRepositorio()
	log.Println("Servidor BookManager disponible en http://127.0.0.1:8080/api/libros")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nuevoServidor(registros)))
}
