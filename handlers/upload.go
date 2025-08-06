package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"vis-pois/utils"
)

func UploadCSV(w http.ResponseWriter, r *http.Request) {
	log.Printf("Recebendo requisição POST/leitura/teste")

	if r.Method != http.MethodPost {
		log.Printf("Método não permitido: %s", r.Method)
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		log.Printf("Erro ao fazer parse do form: %v", err)
		http.Error(w, "Erro ao processar formulário", http.StatusBadRequest)
		return
	}

	file, handler, err := r.FormFile("arquivo")
	if err != nil {
		log.Printf("Erro ao obter o arquivo: %v", err)
		http.Error(w, "Arquivo não encontrado", http.StatusBadRequest)
		return
	}
	defer file.Close()

	log.Printf("Arquivo recebido: %s (tamanho: %d bytes)", handler.Filename, handler.Size)

	uploadsDir := "uploads"
	err = os.MkdirAll(uploadsDir, 0755)
	if err != nil {
		log.Printf("Erro ao criar diretório uploads: %v", err)
		http.Error(w, "Erro interno do servidor", http.StatusInternalServerError)
		return
	}

	localPath := filepath.Join(uploadsDir, handler.Filename)
	dst, err := os.Create(localPath)
	if err != nil {
		log.Printf("Erro ao criar arquivo local: %v", err)
		http.Error(w, "Erro ao salvar arquivo", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	_, err = io.Copy(dst, file)
	if err != nil {
		log.Printf("Erro ao copiar arquivo: %v", err)
		http.Error(w, "Erro ao salvar arquivo", http.StatusInternalServerError)
		return
	}

	log.Printf("Arquivo salvo em: %s", localPath)

	produtos, err := utils.CSVParaProducts(localPath)
	if err != nil {
		log.Printf("Erro ao processar CSV: %v", err)
		http.Error(w, "Erro ao processar CSV: "+err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("🎉 Processamento concluído: %d produtos criados", len(produtos))

	// Resposta de sucesso
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message": "Arquivo processado com sucesso", "produtos_criados": ` +
		fmt.Sprintf("%d", len(produtos)) + `}`))
}
