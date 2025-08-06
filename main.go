package main

import (
	"log"
	"net/http"
	"vis-pois/handlers"
)

func main() {
	http.HandleFunc("/leitura/teste", handlers.UploadCSV)

	log.Printf("Servidor iniciado na porta 8080")
	log.Printf("Endpoint disponível: POST http://localhost:8080/leitura/teste")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatalf("Erro ao iniciar servidor: %v", err)
	}
}
