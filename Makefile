# Use the same version for the plugin, schema, and SDKs, without a leading "v".
# Example: make sdk PROVIDER_VERSION=0.1.0
PROVIDER_VERSION ?= 0.1.0
ifeq ($(shell echo $(PROVIDER_VERSION) | cut -c1),v)
$(error PROVIDER_VERSION should not start with a "v")
endif

VERSION ?= $(PROVIDER_VERSION)

PROJECT := github.com/brimble/pulumi-nobus
PROVIDER := pulumi-resource-nobus
ROOT := $(abspath .)
WORKING_DIR := $(ROOT)
BIN := $(ROOT)/bin/$(PROVIDER)
PACKDIR := sdk
TOOLS_BIN := $(abspath ../.tools/bin)
export PATH := $(TOOLS_BIN):$(abspath ../.tools/bin-pulumi):$(PATH)
export GOSUMDB ?= off
export GOTOOLCHAIN ?= local

.PHONY: build schema \
	sdk sdk-go \
	generate_nodejs build_nodejs install_nodejs_sdk sdk-nodejs \
	generate_python build_python install_python_sdk sdk-python \
	install_sdks install test tidy clean example

build:
	cd provider && go build -ldflags "-X github.com/brimble/pulumi-nobus/provider/pkg/provider.Version=$(PROVIDER_VERSION)" -o $(BIN) ./cmd/pulumi-resource-nobus

schema: build
	pulumi package get-schema $(BIN) > $(ROOT)/schema.json

sdk-go: schema
	rm -rf sdk/go/nobus
	pulumi package gen-sdk $(ROOT)/schema.json --language go --out sdk --version $(PROVIDER_VERSION)
	cp $(ROOT)/scripts/sdk-constants.go $(ROOT)/sdk/go/nobus/constants.go
	@test -f $(ROOT)/sdk/go/go.mod || printf '%s\n' 'module github.com/brimble/pulumi-nobus/sdk/go' 'go 1.22.0' 'require github.com/pulumi/pulumi/sdk/v3 v3.142.0' > $(ROOT)/sdk/go/go.mod
	cd sdk/go && go mod tidy

# Publish the compiled package from sdk/nodejs/bin. Local examples link to
# that directory too, so they use the same layout as the npm package.

generate_nodejs: schema
	rm -rf $(PACKDIR)/nodejs
	pulumi package gen-sdk $(ROOT)/schema.json --language nodejs --out sdk --version $(PROVIDER_VERSION)
	bash $(ROOT)/scripts/finish-nodejs-sdk.sh $(PROVIDER_VERSION)

build_nodejs: generate_nodejs
	cd $(PACKDIR)/nodejs && npm install
	cd $(PACKDIR)/nodejs && npm run build
	cp $(ROOT)/README.md $(ROOT)/LICENSE $(PACKDIR)/nodejs/package.json $(PACKDIR)/nodejs/bin/
	@if [ -f $(PACKDIR)/nodejs/package-lock.json ]; then cp $(PACKDIR)/nodejs/package-lock.json $(PACKDIR)/nodejs/bin/; fi
	@# At the package root, Node resolves index.js and TypeScript resolves index.d.ts.
	@python3 -c 'import json,pathlib; p=pathlib.Path("$(PACKDIR)/nodejs/bin/package.json"); d=json.loads(p.read_text()); d.pop("main",None); d.pop("types",None); p.write_text(json.dumps(d,indent=4)+"\n")'

install_nodejs_sdk: build_nodejs
	cd $(PACKDIR)/nodejs/bin && npm link

sdk-nodejs: build_nodejs

# Build distributions from sdk/python/bin to keep packaging output separate
# from generated source. Install the wheel for the SDK import smoke test.

generate_python: schema
	rm -rf $(PACKDIR)/python
	pulumi package gen-sdk $(ROOT)/schema.json --language python --out sdk --version $(PROVIDER_VERSION)
	bash $(ROOT)/scripts/finish-python-sdk.sh $(PROVIDER_VERSION)

build_python: generate_python
	cp $(ROOT)/README.md $(PACKDIR)/python/
	cd $(PACKDIR)/python && rm -rf ./bin/ ../python.bin/ && cp -R . ../python.bin && mv ../python.bin ./bin
	rm -f $(PACKDIR)/python/bin/go.mod
	cd $(PACKDIR)/python && python3 -m venv venv
	cd $(PACKDIR)/python && ./venv/bin/python -m pip install --upgrade pip build==1.2.1 --quiet
	cd $(PACKDIR)/python/bin && ../venv/bin/python -m build .
	@test -n "$$(ls -A $(PACKDIR)/python/bin/dist 2>/dev/null)" || (echo "python build produced no dist/" >&2; exit 1)

install_python_sdk: build_python
	cd $(PACKDIR)/python && ./venv/bin/python -m pip install --force-reinstall --quiet bin/dist/*.whl
	cd $(PACKDIR)/python && ./venv/bin/python -c 'import brimble_nobus as n; assert n.AvailabilityZoneNG1 == "ng1"; print("python sdk ok", n.FlavorS1Small)'

sdk-python: build_python

sdk: sdk-go sdk-nodejs sdk-python

install_sdks: install_nodejs_sdk install_python_sdk

install: build
	@mkdir -p "$(HOME)/.pulumi/plugins/resource-nobus-v$(PROVIDER_VERSION)"
	cp "$(BIN)" "$(HOME)/.pulumi/plugins/resource-nobus-v$(PROVIDER_VERSION)/$(PROVIDER)"
	@mkdir -p "$(ROOT)/.pulumi-plugins/resource-nobus-v$(PROVIDER_VERSION)"
	cp "$(BIN)" "$(ROOT)/.pulumi-plugins/resource-nobus-v$(PROVIDER_VERSION)/$(PROVIDER)"
	@echo "Installed local plugin: ~/.pulumi/plugins/resource-nobus-v$(PROVIDER_VERSION)/$(PROVIDER)"
	@echo "Or use: PULUMI_DEBUG_PROVIDERS=nobus=$(BIN)"

test:
	cd provider && go test ./pkg/...

cover:
	cd provider && go test ./pkg/... -coverprofile=coverage.out -covermode=atomic
	cd provider && go tool cover -func=coverage.out | grep total
	@echo "HTML: cd provider && go tool cover -html=coverage.out"

tidy:
	cd provider && go mod tidy
	cd sdk/go && go mod tidy

clean:
	rm -rf bin schema.json \
		sdk/nodejs/bin sdk/nodejs/node_modules \
		sdk/python/bin sdk/python/venv sdk/python/.venv \
		sdk/python/*.egg-info sdk/python/build sdk/python/dist \
		sdk/python/brimble_nobus.egg-info

example:
	@echo "Go:         cd examples/go/basic && PULUMI_DEBUG_PROVIDERS=nobus=$(BIN) pulumi up"
	@echo "TypeScript: make build_nodejs && cd examples/typescript/basic && npm install && PULUMI_DEBUG_PROVIDERS=nobus=$(BIN) pulumi up"
	@echo "Python:     make build_python && cd examples/python/basic && python3 -m venv venv && venv/bin/pip install -r requirements.txt && PULUMI_DEBUG_PROVIDERS=nobus=$(BIN) pulumi up"
	@echo "Publish:    npm publish sdk/nodejs/bin   |   twine upload sdk/python/bin/dist/*"
