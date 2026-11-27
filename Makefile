# Versão da ferramenta de migrations.
GOOSE_VERSION ?= v3.30.1
# Executável do Goose disponível no PATH.
GOOSE ?= goose
# Arquivo de ambiente lido pelo próprio Goose.
GOOSE_ENV ?= .env

.PHONY: fmt vet test check run goose-install goose-help goose-create goose-validate goose-status goose-version goose-up goose-up-by-one goose-up-to goose-down goose-down-to goose-redo

# Formata os arquivos Go.
fmt:
	go fmt ./...

# Executa a análise estática.
vet:
	go vet ./...

# Executa os testes automatizados.
test:
	go test ./...

# Reúne somente as verificações Go.
check: fmt vet test

run:
	@go run ./cmd/api

# Instala a versão definida do Goose.
goose-install:
	go install github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION)

# Exibe a ajuda da ferramenta.
goose-help:
	$(GOOSE) -h

# Gera uma migration SQL com numeração sequencial.
goose-create:
	@test -n "$(NAME)" || { echo "Informe NAME"; exit 1; }
	$(GOOSE) -env="$(GOOSE_ENV)" -s create "$(NAME)" sql

# Valida os arquivos sem aplicar migrations.
goose-validate:
	$(GOOSE) -env="$(GOOSE_ENV)" validate

# Consulta as migrations e suas situações.
goose-status:
	$(GOOSE) -env="$(GOOSE_ENV)" status

# Consulta a versão atual do banco.
goose-version:
	$(GOOSE) -env="$(GOOSE_ENV)" version

# Aplica todas as migrations pendentes.
goose-up:
	$(GOOSE) -env="$(GOOSE_ENV)" up

# Aplica somente a próxima migration pendente.
goose-up-by-one:
	$(GOOSE) -env="$(GOOSE_ENV)" up-by-one

# Aplica migrations até a versão informada.
goose-up-to:
	@test -n "$(VERSION)" || { echo "Informe VERSION"; exit 1; }
	$(GOOSE) -env="$(GOOSE_ENV)" up-to "$(VERSION)"

# Reverte a última migration aplicada.
goose-down:
	$(GOOSE) -env="$(GOOSE_ENV)" down

# Reverte migrations até a versão informada.
goose-down-to:
	@test -n "$(VERSION)" || { echo "Informe VERSION"; exit 1; }
	$(GOOSE) -env="$(GOOSE_ENV)" down-to "$(VERSION)"

# Reverte e reaplica a última migration.
goose-redo:
	$(GOOSE) -env="$(GOOSE_ENV)" redo
