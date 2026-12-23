# Rao Core backend. `make pasang` sebagai root: build, pasang unit, lalu restart.
# Restart memutus semua login Terminal/File.
export GOTOOLCHAIN=local

build:
	go vet ./...
	go test ./internal/...
	go build -trimpath -ldflags='-s -w' -o ../bin/raocore ./cmd/raocore

pasang: build
	install -d -m 750 /var/log/shirao-terminal
	install -m 644 deploy/raocore.service /etc/systemd/system/
	systemctl daemon-reload
	systemctl enable raocore
	systemctl restart raocore
