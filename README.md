# http-server-tcp

HTTP/1.1 server built from scratch on raw TCP using Go's `net` package — no `net/http`.

Listens on `:8080`, accepts connections concurrently, reads the request line, and returns a static HTML response.

## Run

```bash
go run main.go
```

Then visit `http://localhost:8080`.
