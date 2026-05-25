# Go Web API Example

Projeto de estudos para construir uma Web API em Go usando a biblioteca padrão como base principal.

A proposta é evoluir a aplicação aos poucos, entendendo bem cada peça antes de adicionar frameworks ou dependências externas. Até aqui, o foco tem sido criar uma API HTTP simples, com rotas, middlewares, JSON, graceful shutdown, bootstrap da aplicação e pontos preparados para integrações futuras.

## Objetivos de estudo

- Entender `net/http` e o modelo de `http.Handler`.
- Criar um web server reutilizável com options.
- Mapear rotas usando `http.ServeMux`.
- Aplicar middlewares globais e por rota.
- Trabalhar com `context.Context` para cancelamento e shutdown.
- Implementar graceful shutdown com `SIGINT` e `SIGTERM`.
- Criar helpers para request/response JSON.
- Separar `main` do bootstrap da aplicação.
- Organizar rotas fora do bootstrap usando interfaces pequenas.
- Preparar o projeto para banco, cache e filas sem implementar as integrações ainda.
- Usar `slog` para logs estruturados.
- Escrever testes unitários para handlers, rotas, web server e bootstrap.

## Estrutura

```text
cmd/
  api/
    main.go

internal/
  bootstrap/
    app.go
    bootstrap.go
    cache.go
    config.go
    database.go
    queue.go

  handlers/
    hello.go
    users.go

  helpers/
    json_helper.go

  middlewares/
    auth.go
    logging.go
    recovery.go

  routes/
    hello.go
    routes.go
    users.go

  webserver/
    options.go
    routes.go
    webserver.go
```

## Como rodar

```sh
go run ./cmd/api
```

Por padrão, o servidor sobe em:

```text
http://localhost:8080
```

Também é possível alterar a porta via variável de ambiente:

```sh
HTTP_ADDR=:9090 go run ./cmd/api
```

## Endpoints

### Hello

```sh
curl http://localhost:8080/hello
```

O handler simula uma operação mais demorada e respeita o cancelamento do request via `context.Context`.

### Listar usuários

```sh
curl http://localhost:8080/users
```

### Criar usuário

```sh
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Ana"}'
```

Esta rota usa middleware específico de autenticação, além dos middlewares globais.

## Web server

O pacote `internal/webserver` encapsula `http.Server` e concentra recursos comuns da aplicação:

- endereço padrão;
- padrão de functional options;
- timeouts;
- graceful shutdown;
- composição de middlewares;
- registro de rotas com middlewares opcionais por rota.

Exemplo conceitual:

```go
server := webserver.New(
	nil,
	webserver.WithRoutes(
		webserver.HandleFunc("GET /hello", handlers.Hello),
	),
	webserver.WithMiddlewares(
		middlewares.Recovery,
		middlewares.Logging,
	),
)
```

## Rotas

As rotas ficam no pacote `internal/routes`.

Cada grupo de rotas implementa a interface `RouteProvider`:

```go
type RouteProvider interface {
	Routes() []webserver.Route
}
```

Isso mantém o mapeamento HTTP fora do `main` e fora do bootstrap. O bootstrap apenas recebe os providers e monta o servidor.

Atualmente existem dois grupos:

- `Hello`, para `GET /hello`;
- `Users`, para `GET /users` e `POST /users`.

## Middlewares

O projeto usa middlewares no formato idiomático:

```go
type Middleware func(http.Handler) http.Handler
```

Middlewares atuais:

- `Recovery`: captura panics, registra o erro com stack trace e evita derrubar o processo.
- `Logging`: registra entrada e saída das requisições com `slog`.
- `Auth`: middleware por rota usado em `POST /users`.

O `webserver` também emite um aviso se `Recovery` não for o primeiro middleware global, porque ele deve envolver os demais.

## JSON

O pacote `internal/helpers` tem helpers para JSON:

- `EncodeJSON`: define `Content-Type`, status code e serializa a resposta.
- `DecodeJSON[T]`: usa generics para decodificar request bodies em structs tipadas.

O decode também:

- limita o body a 1 MB;
- rejeita campos desconhecidos;
- rejeita múltiplos valores JSON no mesmo body.

## Bootstrap

O `main` foi mantido como entrypoint:

- configura o logger;
- carrega config;
- cria a aplicação;
- inicia o servidor;
- encerra recursos no shutdown.

O pacote `internal/bootstrap` prepara a aplicação:

- monta o `App`;
- cria o `WebServer`;
- conecta rotas e middlewares;
- carrega configurações por ambiente;
- prepara pontos opcionais para DB, cache e fila.

Fluxo atual:

```go
ctx := context.Background()

app, err := bootstrap.NewApp(ctx, bootstrap.LoadConfig())
if err != nil {
	slog.Error("failed to bootstrap app", "error", err)
	os.Exit(1)
}
defer app.Shutdown(context.Background())

if err := app.Run(); err != nil {
	slog.Error("server failed", "error", err)
	os.Exit(1)
}
```

## Integrações futuras

Banco, cache e fila ainda não foram implementados, mas já existe um desenho para ativá-los de forma opcional.

Por padrão, tudo fica desligado. No futuro, as integrações poderão ser habilitadas assim:

```text
DATABASE_ENABLED=true
DATABASE_URL=postgres://localhost/app

CACHE_ENABLED=true
CACHE_ADDR=localhost:6379

QUEUE_ENABLED=true
AWS_REGION=us-east-1
QUEUE_URL=https://sqs.us-east-1.amazonaws.com/123456789012/app-queue
```

Enquanto a implementação real não existir, habilitar uma integração retorna um erro explícito no startup. Isso evita uma configuração ligada acidentalmente sem efeito real.

Arquivos preparados:

- `internal/bootstrap/database.go`: futuro `database/sql` com PostgreSQL.
- `internal/bootstrap/cache.go`: futuro Redis ou outro cache.
- `internal/bootstrap/queue.go`: futuro AWS SQS/SNS e workers.

## Testes

Para rodar a suíte:

```sh
go test ./...
```

O projeto já tem testes cobrindo:

- handlers;
- helpers de rotas;
- middlewares globais;
- configuração do web server;
- graceful shutdown com contexto;
- bootstrap com recursos opcionais desligados.

## Roadmap de estudos

- `net/http`: concluído como base do servidor.
- Middlewares: concluído com global e por rota.
- `context.Context`: usado em handler e shutdown.
- JSON APIs: helpers implementados.
- Graceful shutdown: implementado no web server.
- Bootstrap: implementado com `App`, `Config` e recursos opcionais.
- Banco de dados: próximo passo com `database/sql` e PostgreSQL.
- Cache: próximo passo com Redis.
- Filas: próximo passo com AWS SQS/SNS e workers.
- Goroutines e channels: aprofundar com workers e processamento assíncrono.
- Observabilidade: evoluir `slog`, métricas e tracing.
