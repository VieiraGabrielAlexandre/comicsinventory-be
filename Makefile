APP_NAME=comicsinventory
BUILD_DIR=dist
ZIP=$(BUILD_DIR)/function.zip

.PHONY: build zip clean

build:
	mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BUILD_DIR)/bootstrap ./cmd/lambda

zip: build
	cd $(BUILD_DIR) && zip -9 -r function.zip bootstrap

clean:
	rm -rf $(BUILD_DIR)