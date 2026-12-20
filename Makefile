CASDOOR_UPSTREAM ?= https://github.com/casdoor/casdoor.git
CASDOOR_REF      ?= master
IMAGE            ?= go-plat-auth/casdoor
TAG              ?= dev
PLATFORM         ?= linux/amd64

.PHONY: casdoor-sync casdoor-image sdk-check

casdoor-sync:
	git subtree pull --prefix=casdoor $(CASDOOR_UPSTREAM) $(CASDOOR_REF) --squash

casdoor-image:
	docker buildx build --target STANDARD --platform $(PLATFORM) -f casdoor/Dockerfile -t $(IMAGE):$(TAG) --load casdoor

sdk-check:
	cd sdk && test -z "$$(gofmt -l .)" || (gofmt -l .; echo 'gofmt: 以上文件需要格式化'; exit 1)
	cd sdk && GOWORK=off go vet ./... && GOWORK=off go build ./... && GOWORK=off go test ./...
