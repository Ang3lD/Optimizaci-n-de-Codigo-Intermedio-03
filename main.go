package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Servir el archivo index.html en la ruta principal
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "compilador_descuento.html")
	})

	port := ":8080"
	fmt.Printf("Servidor Golang desplegado correctamente.\n")
	fmt.Printf("Abre tu navegador en: http://localhost%s\n", port)

	// Iniciar servidor en el puerto 8080
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}
