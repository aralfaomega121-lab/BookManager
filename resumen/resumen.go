package resumen

import "fmt"

// Resumible representa elementos que pueden mostrar un resumen.
type Resumible interface {
	Resumen() string
}

// MostrarResumen presenta la informacion del elemento.
func MostrarResumen(elemento Resumible) {
	fmt.Println(elemento.Resumen())
}
