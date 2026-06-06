# Go Notepad

API REST para gerenciamento de notas desenvolvida em Go com persistência em
SQLite.

## Objetivo

Praticar a organização de uma aplicação em camadas, aplicando Repository Pattern
e injeção de dependência para manter o domínio, o acesso a dados e os handlers
HTTP desacoplados.

## Resultado esperado

Uma API capaz de criar, listar, buscar, atualizar e excluir notas, com código
organizado, testável e sem dependências globais.

## Como executar

Requisitos: Go 1.24+ e um compilador C instalado, necessário para o driver
SQLite.

```bash
go run .
```

Por padrão, a API fica disponível em `http://localhost:8080` e cria o arquivo
`notes.db`. Use as variáveis `HTTP_ADDRESS` e `DATABASE_PATH` para alterar esses
valores.

## Rotas

| Método | Rota          | Descrição              |
|--------|---------------|------------------------|
| POST   | `/notes`      | Cria uma nota          |
| GET    | `/notes`      | Lista todas as notas   |
| GET    | `/notes/{id}` | Busca uma nota pelo ID |
| PUT    | `/notes/{id}` | Atualiza uma nota      |
| DELETE | `/notes/{id}` | Exclui uma nota        |

## Validando a API

Com a aplicação em execução, utilize os comandos abaixo para validar o fluxo
completo. Os exemplos consideram que a nota criada recebeu o ID `1`.

### 1. Criar uma nota

```bash
curl -X POST http://localhost:8080/notes \
  -H 'Content-Type: application/json' \
  -d '{"title":"Estudar MVC","content":"Finalizar o desafio"}'
```

### 2. Listar todas as notas

```bash
curl http://localhost:8080/notes
```

### 3. Buscar uma nota pelo ID

```bash
curl http://localhost:8080/notes/1
```

### 4. Atualizar uma nota

```bash
curl -X PUT http://localhost:8080/notes/1 \
  -H 'Content-Type: application/json' \
  -d '{"title":"Estudar injeção de dependência","content":"Concluir a API"}'
```

### 5. Excluir uma nota

```bash
curl -i -X DELETE http://localhost:8080/notes/1
```

A exclusão retorna o status HTTP `204 No Content`. Uma nova busca pelo mesmo ID
deve retornar `404 Not Found`:

```bash
curl -i http://localhost:8080/notes/1
```

## Como testar

Os testes automatizados executam o mesmo fluxo CRUD utilizando um banco SQLite
em memória:

```bash
go test ./...
```
