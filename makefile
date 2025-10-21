APP           ?= cinema
BUILD_DIR     ?= bin
PORT          ?= 8080
IMAGE         ?= $(APP):latest

SPEC_FILE     ?= api/openapi.yaml
GEN_CONFIG    ?= api/oapi-codegen.yaml

CA_DIR        ?= ca
CA_CERT       ?= $(CA_DIR)/ca.crt
CA_KEY        ?= $(CA_DIR)/ca.key


	@echo ""
	@echo "Make targets for $(APP)"
	@echo "----------------------------------------"
	@echo "  regen          Generate code from OpenAPI and format"
	@echo "  gen            Generate server code from OpenAPI (oapi-codegen)"
	@echo "  tidy           go mod tidy"
	@echo "  fmt / vet      go fmt / go vet"
	@echo "  lint           golangci-lint run (if installed)"
	@echo "  build          Build binary into ./$(BUILD_DIR)/$(APP)"
	@echo "  run            Build and run locally on :$(PORT)"
	@echo "  run-ca         Run locally with CA env (uses $(CA_CERT), $(CA_KEY))"
	@echo "  test           Run go tests (set GOFLAGS=-race for race detector)"
	@echo "  cover          Coverage report -> coverage.html"
	@echo "  k6             Run k6 script (K6_SCRIPT=$(K6_SCRIPT), BASE_URL=$(BASE_URL))"
	@echo "  docker-build   Build Docker image ($(IMAGE))"
	@echo "  docker-run     Run Docker image, map host :$(PORT) -> container :8080"
	@echo "  docker-run-ca  Run Docker image with mounted CA and env"
	@echo "  ca-init        Create RSA CA (4096) into $(CA_DIR)/"
	@echo "  ca-clean       Remove $(CA_DIR)/"
	@echo "  clean          Remove build artifacts"
	@echo ""


regen: gen fmt

gen:
	@echo "==> Generating code from $(SPEC_FILE) using $(GEN_CONFIG)"
	oapi-codegen -config $(GEN_CONFIG) $(SPEC_FILE)

tidy:
	go mod tidy

fmt:
	go fmt ./...

vet:
	go vet ./...

lint:
	@command -v golangci-lint >/dev/null 2>&1 && golangci-lint run || { echo "golangci-lint not installed (skipping)"; true; }

build: regen tidy
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 go build $(GOFLAGS) -trimpath -ldflags="$(LDFLAGS)" -o $(BUILD_DIR)/$(APP) ./cmd/api

run: build
	PORT=$(PORT) ./$(BUILD_DIR)/$(APP)

test:
	go test $(GOFLAGS) ./...

cover:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "=> coverage.html"


docker-build:
	docker build -t $(IMAGE) .

docker-run:
	docker run --rm -p $(PORT):8080 $(IMAGE)

docker-run-ca:
	docker run --rm -p $(PORT):8080 \
		-v $$PWD/$(CA_DIR):/ca:ro \
		-e CA_CERT_PATH=/ca/ca.crt \
		-e CA_KEY_PATH=/ca/ca.key \
		$(IMAGE)

ca-init:
	mkdir -p $(CA_DIR)
	openssl genrsa -out $(CA_KEY) 4096
	openssl req -x509 -new -key $(CA_KEY) -out $(CA_CERT) -days 3650 -subj "/CN=Cinema Root CA"
	@echo "=> CA created: $(CA_CERT) (cert), $(CA_KEY) (key)"

ca-clean:
	rm -rf $(CA_DIR)


clean:
	rm -rf $(BUILD_DIR) coverage.out coverage.html
