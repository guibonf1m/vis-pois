package utils

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"vis-pois/models"
)

func lerCSV(nomeArquivo string) ([][]string, error) {
	file, err := os.Open(nomeArquivo)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var linhas [][]string
	scanner := bufio.NewScanner(file)

	if scanner.Scan() {
		
	}

	for scanner.Scan() {
		linha := scanner.Text()
		
		var campos []string
		if strings.Contains(linha, ",") {
			campos = strings.Split(linha, ",")
		} else if strings.Contains(linha, ";") {
			campos = strings.Split(linha, ";")
		} else {
			campos = []string{linha}
		}
		
		for i, campo := range campos {
			campos[i] = strings.TrimSpace(campo)
		}
		
		linhas = append(linhas, campos)
	}

	return linhas, scanner.Err()
}

func CSVParaProducts(nomeArquivo string) ([]models.Product, error){
	dados, err := lerCSV(nomeArquivo)
	if err != nil {
		return nil, err
	}

	var produtos []models.Product

	for _, linha := range dados {
		// Verificar se tem pelo menos os campos obrigatórios
		if len(linha) < 13 {
			continue // Pula se não tiver todos os 13 campos
		}
	
		// Converter campos numéricos
		index, err := strconv.Atoi(linha[0])
		if err != nil {
			continue
		}
		
		preco, err := strconv.Atoi(linha[5])
		if err != nil {
			continue
		}
		
		stock, err := strconv.Atoi(linha[7])
		if err != nil {
			continue
		}
		
		internalID, err := strconv.Atoi(linha[12])
		if err != nil {
			continue
		}

		produto := models.Product{
			Index:        index,           // linha[0]
			Name:         linha[1],        // linha[1]
			Description:  linha[2],        // linha[2]
			Brand:        linha[3],        // linha[3]
			Category:     linha[4],        // linha[4]
			Price:        preco,           // linha[5]
			Currency:     linha[6],        // linha[6]
			Stock:        stock,           // linha[7]
			EAN:          linha[8],        // linha[8]
			Color:        linha[9],        // linha[9]
			Size:         linha[10],       // linha[10]
			Availability: linha[11],       // linha[11]
			InternalID:   internalID,      // linha[12]
		}

		produtos = append(produtos, produto)
	}

	return produtos, nil
}