package svc

import (
	"comment/conf"
	"comment/model"
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type ServiceContext struct {
	DB  *gorm.DB
	RDB *redis.Client
	Ctx context.Context
}

func NewServiceContext() *ServiceContext {
	return &ServiceContext{
		DB:  MysqlConn(),
		RDB: RedisConn(),
		Ctx: context.Background(),
	}
}

func RedisConn() *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:         conf.Config.Redis.Addr,
		Password:     conf.Config.Redis.Password,
		DB:           0,
		PoolSize:     50,               // 连接池大小
		MinIdleConns: 10,               // 最小空闲连接数
		MaxIdleConns: 30,               // 最大空闲连接数
		PoolTimeout:  30 * time.Second, // 获取连接的超时时间
	})
	if err := client.Ping(context.Background()).Err(); err != nil {
		model.Logger.Fatal("redis connect fail", zap.Error(err))
	}
	return client
}

func MysqlConn() *gorm.DB {
	DB, err := gorm.Open(mysql.Open(fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8&parseTime=True&loc=Local", conf.Config.Mysql.Username, conf.Config.Mysql.Password, conf.Config.Mysql.Addr, conf.Config.Mysql.Database)))
	if err != nil {
		model.Logger.Fatal("Mysql Conn Failed", zap.String("err", err.Error()))
	}
	DB.AutoMigrate(&model.User{}, &model.Comment{})
	db, err := DB.DB()
	if err != nil {
		model.Logger.Fatal("Mysql uplevel Failed", zap.String("err", err.Error()))
		return nil
	}
	db.SetMaxOpenConns(100)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(time.Hour)
	db.SetConnMaxIdleTime(30 * time.Minute)
	return DB
}
