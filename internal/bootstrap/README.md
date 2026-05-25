# Bootstrap

O pacote `bootstrap` monta a aplicação sem deixar o `main` conhecer detalhes de rotas, middlewares ou recursos externos.

As integrações de banco, cache e fila já têm pontos de entrada, mas ficam desligadas por padrão. Enquanto a implementação real não existir, habilitar uma delas retorna um erro claro no startup.

## Uso atual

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

## Config opcional

```go
type Config struct {
	HTTPAddr string
	Database DatabaseConfig
	Cache    CacheConfig
	Queue    QueueConfig
}
```

Por padrão, `LoadConfig()` considera tudo desligado. Para habilitar no futuro:

```text
DATABASE_ENABLED=true
DATABASE_URL=postgres://localhost/app

CACHE_ENABLED=true
CACHE_ADDR=localhost:6379

QUEUE_ENABLED=true
AWS_REGION=us-east-1
QUEUE_URL=https://sqs.us-east-1.amazonaws.com/123456789012/app-queue
```

## Evolução esperada

Quando as integrações forem implementadas, os arquivos já separados podem receber o código real:

```text
internal/bootstrap/database.go -> sql.Open, PingContext, Close
internal/bootstrap/cache.go    -> redis.NewClient, Ping, Close
internal/bootstrap/queue.go    -> aws config, sqs client, workers
```

O `bootstrap` continua com a responsabilidade de compor infraestrutura. O pacote `routes` continua apenas com o mapeamento HTTP via `RouteProvider`.
