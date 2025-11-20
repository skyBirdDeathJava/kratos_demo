//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"student/internal/biz"
	"student/internal/cache"
	"student/internal/conf"
	"student/internal/data"
	"student/internal/server"
	"student/internal/service"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

// wireApp init kratos application.
func wireApp(*conf.Server, *conf.Data, log.Logger) (*kratos.App, func(), error) {
	panic(
		// 构建所有模块中的 ProviderSet，用于生成 wire_gen.go 自动依赖注入文件
		wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, cache.ProviderSet, newApp))
}
