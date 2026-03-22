set GOOS=linux
set GOARCH=amd64
go env -w CGO_ENABLED=0
go build -ldflags="-w" -o wechat_offical

go env -w CGO_ENABLED=1