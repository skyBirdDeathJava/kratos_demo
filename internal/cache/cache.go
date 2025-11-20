package cache

import "github.com/google/wire"

// 依赖注入cache包下的所有实例
var ProviderSet = wire.NewSet(NewClient, NewStudentCache)
