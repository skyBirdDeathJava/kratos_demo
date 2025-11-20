package data

import (
	"student/internal/conf"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-redis/redis/v8"
	"github.com/google/wire"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Data 数据管理器   data.Data
type Data struct {
	db  *gorm.DB      //gorm
	rdb *redis.Client //redis
}

var ProviderSet = wire.NewSet(
	NewData,
	NewStudentRepo,
)

// NewData 创建数据库连接实例
func NewData(c *conf.Data, logger log.Logger) (*Data, func(), error) {
	// 1.初始化数据库连接
	db, err := gorm.Open(mysql.Open(c.Database.Source), &gorm.Config{})

	if err != nil {
		return nil, nil, err
	}

	// 自动迁移（生产环境建议使用迁移工具）   //根据PO 创建表 表名为PO名加复数
	if err := db.AutoMigrate(&StudentPO{}); err != nil {
		return nil, nil, err
	}

	// 获取通用数据库对象 sql.DB，用于数据库连接池设置
	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, err
	}

	// 设置数据库连接池
	sqlDB.SetMaxIdleConns(10)           // 最大空闲连接数
	sqlDB.SetMaxOpenConns(100)          // 最大打开连接数
	sqlDB.SetConnMaxLifetime(time.Hour) // 连接最大存活时间

	////2.初始化redis连接
	//redisOpt := &redis.Options{
	//	Addr:         c.Redis.Addr,
	//	ReadTimeout:  c.Redis.ReadTimeout.AsDuration(),
	//	WriteTimeout: c.Redis.WriteTimeout.AsDuration(),
	//}
	//
	//if c.Redis.Network != "" {
	//	redisOpt.Network = c.Redis.Network
	//}
	//
	////创建redis客户端实例
	//rdb := redis.NewClient(redisOpt)

	d := &Data{
		db: db,
		//rdb: rdb,
	} //用data封装数据库连接db,redis客户端

	cleanup := func() {
		log.NewHelper(logger).Info("closing the data resources")
		// 关闭数据库连接
		if err := sqlDB.Close(); err != nil {
			log.NewHelper(logger).Error("close db error: ", err)
		}
		//// 关闭 Redis 连接
		//if err := rdb.Close(); err != nil {
		//	log.NewHelper(logger).Error("close redis error: ", err)
		//}
	}

	// 返回清理函数
	return d, cleanup, nil
}

func (d *Data) GetDB() *gorm.DB {

	return d.db

}

//func (d *Data) GetRedis() *redis.Client {
//	return d.rdb
//}
