package main

import (
    "fmt"
    "net/http"
)

func main() {
    // Configuramos la ruta principal
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "¡El servidor Go de alto rendimiento está vivo y funcionando desde WSL2!")
    })

    // Levantamos el servidor en el puerto 8080
    fmt.Println("Iniciando el motor... Escuchando en el puerto 8080")
    http.ListenAndServe(":8080", nil)
}