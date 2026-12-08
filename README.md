# hearth-span

A Next.js page in front of a Go notes desk. The page posts a question. The Go process quotes a line from `api/data` or refuses.

```
cd api
go test ./...
go run . 
```

```
cd web
npm install
npm test
npm run dev
```

The page reads `NEXT_PUBLIC_HEARTH_URL` and defaults to `http://localhost:8710`. `npm test` checks the client that reads the JSON. It does not boot Next or Go.
