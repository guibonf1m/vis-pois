# 📊 VIS-POIS - Processador de CSV para Produtos

Um servidor HTTP em Go que processa arquivos CSV e converte os dados em estruturas de produtos com logs detalhados e tratamento de erros.

## 🚀 Funcionalidades

- ✅ Upload de arquivos CSV via HTTP multipart/form-data
- ✅ Processamento automático de CSV com detecção de separador (`,` ou `;`)
- ✅ Conversão automática para struct `Product`
- ✅ Logs detalhados de cada etapa do processamento
- ✅ Tratamento robusto de erros
- ✅ Validação de campos obrigatórios
- ✅ Suporte a arquivos grandes (testado com 1000+ linhas)

## 📋 Estrutura da Struct Product

```go
type Product struct {
    Index        int    `json:"index"`
    Name         string `json:"name"`
    Description  string `json:"description"`
    Brand        string `json:"brand"`
    Category     string `json:"category"`
    Price        int    `json:"price"`
    Currency     string `json:"currency"`
    Stock        int    `json:"stock"`
    EAN          string `json:"ean"`
    Color        string `json:"color"`
    Size         string `json:"size"`
    Availability string `json:"availability"`
    InternalID   int    `json:"internal_id"`
}
```

## 📁 Estrutura do Projeto

```
vis-pois/
├── main.go                 # Servidor HTTP principal
├── handlers/
│   ├── upload.go          # Handler para upload de CSV
│   └── csv.go             # (placeholder)
├── models/
│   └── produto.go         # Definição da struct Product
├── utils/
│   ├── csv_reader.go      # Funções de leitura e processamento CSV
│   └── validations.go     # (placeholder)
├── uploads/               # Diretório para arquivos enviados
├── outputs/               # Diretório para saídas
├── go.mod                 # Dependências do Go
└── README.md              # Este arquivo
```

## 🔧 Como Funciona a Leitura

1. **Upload**: Arquivo CSV é enviado via POST para `/leitura/teste`
2. **Salvamento**: Arquivo é salvo localmente em `uploads/`
3. **Leitura**: Arquivo é aberto com `os.Open()`
4. **Parsing**: Leitura linha por linha com `bufio.NewScanner`
5. **Cabeçalho**: Primeira linha é ignorada automaticamente
6. **Separação**: Campos separados por `,` ou `;` (detecção automática)
7. **Conversão**: Dados convertidos para struct `Product`
8. **Validação**: Campos numéricos validados e convertidos
9. **Logs**: Cada etapa é logada detalhadamente

## 📄 Exemplo de CSV Esperado

```csv
Index,Name,Description,Brand,Category,Price,Currency,Stock,EAN,Color,Size,Availability,InternalID
1,Notebook Dell,Laptop Dell Inspiron 15,Dell,Eletrônicos,2500,BRL,10,1234567890123,Preto,15.6,Disponível,1001
2,Mouse Logitech,Mouse sem fio Logitech MX,Logitech,Acessórios,150,BRL,25,2345678901234,Preto,Médio,Disponível,1002
3,Teclado Mecânico,Teclado mecânico RGB,Corsair,Acessórios,300,BRL,15,3456789012345,RGB,Full,Disponível,1003
```

**Importante**: O CSV deve ter exatamente 13 colunas na ordem especificada acima.

## 🛠️ Instalação e Execução

### Pré-requisitos
- Go 1.24.3 ou superior

### Executar o Projeto

1. Clone o repositório:
```bash
git clone https://github.com/seu-usuario/vis-pois.git
cd vis-pois
```

2. Execute o servidor:
```bash
go run main.go
```

3. O servidor estará disponível em:
```
http://localhost:8080
```

## 🧪 Como Testar

### Usando cURL

```bash
curl -X POST \
  http://localhost:8080/leitura/teste \
  -H "Content-Type: multipart/form-data" \
  -F "arquivo=@/caminho/para/seu/arquivo.csv"
```

### Usando Postman

1. **Método**: `POST`
2. **URL**: `http://localhost:8080/leitura/teste`
3. **Body**: 
   - Tipo: `form-data`
   - Key: `arquivo` (tipo: File)
   - Value: Selecionar arquivo CSV

### Resposta Esperada

```json
{
  "message": "Arquivo processado com sucesso",
  "produtos_criados": 1000
}
```

## 📊 Logs de Exemplo

Durante o processamento, você verá logs como:

```
2025/08/06 00:05:55 Servidor iniciado na porta 8080
2025/08/06 00:05:55 Endpoint disponível: POST http://localhost:8080/leitura/teste
2025/08/06 00:05:56 Recebendo requisição POST/leitura/teste
2025/08/06 00:05:56 Arquivo recebido: produtos.csv (tamanho: 50000 bytes)
2025/08/06 00:05:56 Arquivo salvo em: uploads/produtos.csv
2025/08/06 00:05:56 🔄 Iniciando leitura do arquivo: uploads/produtos.csv
2025/08/06 00:05:56 ✅ Arquivo 'uploads/produtos.csv' aberto com sucesso
2025/08/06 00:05:56 📋 Cabeçalho pulado: Index,Name,Description,Brand,Category,Price,Currency,Stock,EAN,Color,Size,Availability,InternalID
2025/08/06 00:05:56 ✅ Linha 1 processada: 13 campos encontrados
2025/08/06 00:05:56 ✅ Produto criado [Linha 1]: ID=1, Nome='Notebook Dell', Preço=2500, Stock=10
2025/08/06 00:05:56 🎉 Conversão concluída: 1000 produtos criados de 1000 linhas processadas
2025/08/06 00:05:56 🎉 Processamento concluído: 1000 produtos criados
```

## ⚠️ Tratamento de Erros

O sistema trata os seguintes tipos de erro:

- **Arquivo não encontrado**: Retorna erro 400
- **Arquivo vazio**: Retorna erro 400
- **Linha mal formatada**: Linha é ignorada com log de aviso
- **Campos insuficientes**: Linha é ignorada (< 13 campos)
- **Conversão numérica**: Linha é ignorada se campos numéricos forem inválidos
- **Erro de I/O**: Retorna erro 500

## 🤝 Contribuindo

1. Faça um fork do projeto
2. Crie uma branch para sua feature (`git checkout -b feature/nova-feature`)
3. Commit suas mudanças (`git commit -am 'Adiciona nova feature'`)
4. Push para a branch (`git push origin feature/nova-feature`)
5. Abra um Pull Request

## 📝 Licença

Este projeto está sob a licença MIT. Veja o arquivo `LICENSE` para mais detalhes.

## 🐛 Reportar Bugs

Se encontrar algum bug, por favor abra uma issue descrevendo:
- Comportamento esperado
- Comportamento atual
- Passos para reproduzir
- Arquivo CSV de exemplo (se aplicável)
