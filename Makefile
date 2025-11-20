GOHOSTOS:=$(shell go env GOHOSTOS) #获取当前操作系统类型
GOPATH:=$(shell go env GOPATH) #获取当前 GOPATH
VERSION=$(shell git describe --tags --always) #获取当前版本


#根据操作系统类型设置不同的文件查找方式
ifeq ($(GOHOSTOS), windows)
	#the `find.exe` is different from `find` in bash/shell.
	#to see https://docs.microsoft.com/en-us/windows-server/administration/windows-commands/find.
	#changed to use git-bash.exe to run find cli or other cli friendly, caused of every developer has a Git.
	#Git_Bash= $(subst cmd\,bin\bash.exe,$(dir $(shell where git)))
	Git_Bash=$(subst \,/,$(subst cmd\,bin\bash.exe,$(dir $(shell where git))))
	INTERNAL_PROTO_FILES=$(shell $(Git_Bash) -c "find internal -name *.proto")
	API_PROTO_FILES=$(shell $(Git_Bash) -c "find api -name *.proto")
else
	INTERNAL_PROTO_FILES=$(shell find internal -name *.proto)
	API_PROTO_FILES=$(shell find api -name *.proto)
endif

.PHONY: init
# init env：安装项目依赖的各种 Go 工具
init:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest  # protoc-gen-go
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest # protoc-gen-go-grpc
	go install github.com/go-kratos/kratos/cmd/kratos/v2@latest     # kratos
	go install github.com/go-kratos/kratos/cmd/protoc-gen-go-http/v2@latest # protoc-gen-go-http
	go install github.com/google/gnostic/cmd/protoc-gen-openapi@latest # protoc-gen-openapi
	go install github.com/google/wire/cmd/wire@latest # wire

.PHONY: config
# generate internal proto  生成internal/conf/conf.proto配置的conf.proto.go代码
config:
	protoc --proto_path=./internal \      #搜索路径,internal包下的所有proto文件
	       --proto_path=./third_party \   #搜索路径,第三方库
 	       --go_out=paths=source_relative:./internal \   #生成 Protobuf Go 代码到 internal
	       $(INTERNAL_PROTO_FILES)

.PHONY: api
# generate api proto
api:                  #生成 API 相关的 proto 代码，默认生成 http 和 grpc
	protoc --proto_path=./api \   #搜索路径,api包下的所有proto文件
	       --proto_path=./third_party \    #搜索路径,第三方库
 	       --go_out=paths=source_relative:./api \       #生成 Protobuf Go 代码
 	       --go-http_out=paths=source_relative:./api \  #生成 http.pb.go
 	       --go-grpc_out=paths=source_relative:./api \  #生成 grpc.pb.go
	       --openapi_out=fq_schema_naming=true,default_response=false:. \  #生成 openapi.pb.go
	       $(API_PROTO_FILES)

.PHONY: build
# build
build:  #构建项目-创建 bin 目录，编译所有包，将版本信息嵌入二进制文件,输出到 bin 目录
	mkdir -p bin/ && go build -ldflags "-X main.Version=$(VERSION)" -o ./bin/ ./...

.PHONY: generate
# generate  代码生成
generate: #执行所有 go generate 命令；整理 go.mod 文件 在 Go 源文件中包含特殊的 //go:generate 注释；运行 go generate ./... 时，工具会扫描这些注释并执行相应的命令

	go generate ./...
	go mod tidy

.PHONY: all
# generate all
all: #依次执行 API 生成、配置生成和代码生成
	make api;
	make config;
	make generate;

# show help
help:
	@echo ''
	@echo 'Usage:'
	@echo ' make [target]'
	@echo ''
	@echo 'Targets:'
	@awk '/^[a-zA-Z\-\_0-9]+:/ { \
	helpMessage = match(lastLine, /^# (.*)/); \
		if (helpMessage) { \
			helpCommand = substr($$1, 0, index($$1, ":")); \
			helpMessage = substr(lastLine, RSTART + 2, RLENGTH); \
			printf "\033[36m%-22s\033[0m %s\n", helpCommand,helpMessage; \
		} \
	} \
	{ lastLine = $$0 }' $(MAKEFILE_LIST)

.DEFAULT_GOAL := help
