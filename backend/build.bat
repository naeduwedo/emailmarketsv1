set CGO_ENABLED=0
go mod tidy
go build -o api.exe .