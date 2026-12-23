# Rao Core backend. `make pasang` sebagai root: build, pasang unit, lalu restart.
# Restart memutus semua login Terminal/File.
export GOTOOLCHAIN=local

build:
	go vet ./...
	go build -trimpath -ldflags='-s -w' -o ../bin/raocore ./cmd/raocore

pasang: build
	install -m 644 deploy/*.service deploy/*.target /etc/systemd/system/
	systemctl daemon-reload
	systemctl enable raocore-pengumpul raocore-terminal raocore.target
	systemctl restart raocore.target
