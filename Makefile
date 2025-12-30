BINARY_NAME=url-fuzzer

.PHONY: build run clean

# 构建二进制文件
build:
	@echo "构建 $(BINARY_NAME)..."
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 GOPRIVATE=* go build -ldflags="-s -w" -o "./bin/${BINARY_NAME}" main.go

# 运行程序
run:
	@echo "运行 $(BINARY_NAME)..."
	go run main.go

# 清理构建文件
clean:
	@echo "清理构建文件..."
	rm -rf ./bin

# 安装依赖
deps:
	@echo "安装依赖..."
	go mod tidy

# 创建go.mod文件
init:
	@echo "初始化Go模块..."
	go mod init url-fuzzer
	go mod tidy

# 默认目标
all: clean deps build