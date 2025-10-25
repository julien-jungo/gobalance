# GoBalance

## Example Usage

### Start Backends

```bash
go run example/main.go
```

### Start Load Balancer

```bash
export BACKENDS=http://localhost:8081
export BACKENDS=$BACKENDS,http://localhost:8082
export BACKENDS=$BACKENDS,http://localhost:8083
export BACKENDS=$BACKENDS,http://localhost:8084
export BACKENDS=$BACKENDS,http://localhost:8085
go run main.go -backends=$BACKENDS
```

### Make Requests

```bash
curl http://localhost:8080
```
