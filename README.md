# Stress Test CLI

CLI em Go para testes de carga em serviços web. Informe a URL, o número total de requisições e a concorrência; ao final, um relatório é exibido no console.

## Parâmetros

| Parâmetro       | Descrição                              |
|-----------------|----------------------------------------|
| `--url`         | URL do serviço a ser testado           |
| `--requests`    | Número total de requisições            |
| `--concurrency` | Número de chamadas simultâneas         |

## Execução local

Requisitos: Go 1.25+

```bash
go run . --url=http://google.com --requests=1000 --concurrency=10
```

Ou compile e execute o binário:

```bash
go build -o stress-test .
./stress-test --url=http://google.com --requests=1000 --concurrency=10
```

## Execução via Docker

### Build da imagem

Na raiz do repositório:

```bash
docker build -t stress-test .
```

### Executar o teste

```bash
docker run stress-test --url=http://google.com --requests=1000 --concurrency=10
```

## Relatório

Ao término, o programa exibe:

- Tempo total da execução
- Quantidade total de requests realizados
- Quantidade de requests com status HTTP 200
- Distribuição dos demais códigos de status (404, 500, erros de rede, etc.)

Exemplo de saída:

```
Tempo total: 2.345s
Requests realizados: 1000
Requests com status 200: 987
Distribuição de outros status:
  HTTP 301: 10
  HTTP 503: 3
```
