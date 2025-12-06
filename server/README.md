assuming working in /server as root repo

To build:

```
go build -o bin/server
```

which will create a 'server' object on linux and a 'server.exe' on windows. you can directly run this by running

```
bin/server
```

To compile and run:

```
go run main.go
```

To lint:

```
go fmt
go vet
```
