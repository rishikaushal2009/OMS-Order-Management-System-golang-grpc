# OMS (Order Management Sample)

This repository contains a small example Order Management system implemented in Go with both HTTP and gRPC components.

**Quick overview**
- `orders` service: exposes HTTP on `:8000` and gRPC on `:9000`. Stores orders in an in-memory slice.
- `kitchen` service: an HTTP app (on `:1000`) that acts as a gRPC client to `orders` to create and list orders and renders an HTML page.

**Prerequisites**
- Go (1.22+) installed and on `PATH`.
- `protoc` if you need to regenerate protobuf code.

**Build**
Use the included helper to set up your environment (Windows PowerShell):

```powershell
powershell -ExecutionPolicy Bypass -File scripts/setup-go-env.ps1
```

This sets `GOPATH` (for the session) and runs `go build ./...`.

Alternatively build manually:

```powershell
go build ./...
```

**Run (development)**
You can run each service directly with `go run` or via the `Makefile` targets.

Run Orders service:

```powershell
make run-orders
# or
go run ./services/orders
```

Run Kitchen service:

```powershell
make run-kitchen
# or
go run ./services/kitchen
```

**Stop and cleanup**
If you run services in a shell, press `Ctrl+C` to stop them cleanly.

For background PowerShell jobs and leftover processes:

```powershell
Get-Job | Remove-Job -Force
Stop-Process -Name orders,kitchen -ErrorAction SilentlyContinue
Get-Process -Name orders,kitchen -ErrorAction SilentlyContinue
```

If ports remain occupied, verify and close them manually:

```powershell
netstat -ano | findstr ":8000 \|:9000 \|:1000"
```

Then resume with the normal run commands.

**Quick test commands**
- Kitchen HTML page (creates an order then lists orders):

```bash
curl http://localhost:1000/
```

- Call Orders gRPC directly with `grpcurl` (example):

```bash
grpcurl -plaintext -d '{"customerID":42}' localhost:9000 OrderService/GetOrders
```

- Create an order via the Orders HTTP POST endpoint (handler expects JSON):

```bash
curl -X POST -H "Content-Type: application/json" -d '{"customerID":24,"productID":3123,"quantity":2}' http://localhost:8000/orders
```

Notes: The JSON keys should match the generated proto struct JSON names. If you have trouble, use `grpcurl` or call via the Kitchen service.

**Protobuf generation**
To regenerate the Go protobuf files run:

```bash
protoc --proto_path=protobuf protobuf/orders.proto \
  --go_out=services/common/genproto/orders --go_opt=paths=source_relative \
  --go-grpc_out=services/common/genproto/orders --go-grpc_opt=paths=source_relative
```

**Runtime behavior & notes**
- Orders are stored in-memory (`services/orders/service/orders.go`), so data is ephemeral.
- Several handlers log fatal errors on failure (they exit the process). For production use you may want to replace `log.Fatalf` with proper error responses and graceful shutdown.

**Mind map: key files & functions**

- [services/orders/main.go](services/orders/main.go)
  - `main()` : starts HTTP server on `:8000` (goroutine) and gRPC server on `:9000` (blocking).

- [services/orders/http.go](services/orders/http.go)
  - `NewHttpServer(addr string) *httpServer` : constructs HTTP server.
  - `(*httpServer) Run() error` : sets up `http.ServeMux`, registers handlers and starts `ListenAndServe`.

- [services/orders/grpc.go](services/orders/grpc.go)
  - `NewGRPCServer(addr string) *gRPCServer` : constructs gRPC server wrapper.
  - `(*gRPCServer) Run() error` : listens on TCP, registers gRPC services and serves.

- [services/orders/service/orders.go](services/orders/service/orders.go)
  - `OrderService` struct: business logic wrapper.
  - `NewOrderService()` : constructor.
  - `(OrderService) CreateOrder(ctx, *orders.Order) error` : appends to `ordersDb` slice.
  - `(OrderService) GetOrders(ctx) []*orders.Order` : returns `ordersDb` slice.

- [services/orders/handler/orders/grpc.go](services/orders/handler/orders/grpc.go)
  - `OrdersGrpcHandler` : implements gRPC server methods.
  - `NewGrpcOrdersService(grpc *grpc.Server, ordersService types.OrderService)` : registers handler on gRPC server.
  - `GetOrders(ctx, *GetOrdersRequest) (*GetOrderResponse, error)` : returns orders from service.
  - `CreateOrder(ctx, *CreateOrderRequest) (*CreateOrderResponse, error)` : creates a static `Order` and saves via service.

- [services/orders/handler/orders/http.go](services/orders/handler/orders/http.go)
  - `OrdersHttpHandler` : HTTP wrapper for orders.
  - `RegisterRouter(router *http.ServeMux)` : registers route `/orders`.
  - `CreateOrder(w,r)` : expects POST JSON, decodes into `CreateOrderRequest`, converts to `orders.Order` and stores via service.

- [services/kitchen/http.go](services/kitchen/http.go)
  - `NewHttpServer(addr string) *httpServer` : constructs kitchen HTTP server.
  - `(*httpServer) Run() error` : creates gRPC client to `:9000`, calls `CreateOrder` and `GetOrders`, renders HTML template.

- [services/kitchen/main.go](services/kitchen/main.go)
  - `NewGRPCClient(addr string) (*grpc.ClientConn, error)` : dials gRPC server with insecure credentials.
  - `main()` : runs kitchen HTTP server on `:1000`.

- [services/common/util/util.go](services/common/util/util.go)
  - `WriteJSON`, `WriteError`, `ParseJSON` : small helpers for JSON HTTP interactions.

- [Makefile](Makefile)
  - `run-orders`, `run-kitchen` : convenience targets using `go run`.
  - `gen` : protoc command to regenerate proto Go code.

- `scripts/setup-go-env.ps1` (added)
  - Helper to set up Go env for the session and run `go build ./...`.

**Suggested next improvements**
- Implement graceful shutdown (context + signal handling) for servers.
- Replace `log.Fatalf` in handlers with proper error handling.
- Add persistent storage instead of in-memory slice.

If you want, I can: stop the running services, add a short README section for testing, or implement graceful shutdown now. Which would you like next?
