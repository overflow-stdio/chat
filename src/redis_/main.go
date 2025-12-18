package main

import (
	"context"
	"fmt"
	"github.com/go-redis/redis/v8"
)

func main() {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "127.0.0.1:6379",
		Password: "123456",
		DB:       0,
	})
	// 创建上下文
	ctx := context.Background()

	// 测试连接
	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		panic(err)
	}
	fmt.Println("连接成功:", pong)

	//// 设置键值
	//err = rdb.Set(ctx, "key", "value", 0).Err()
	//if err != nil {
	//	panic(err)
	//}

	// 获取键值
	val, err := rdb.Get(ctx, "key").Result()
	if err != nil {
		panic(err)
	}
	fmt.Println("key:", val)

	// HSET - 设置单个字段
	err = rdb.HSet(ctx, "user:1000", "name", "John Doe").Err()
	if err != nil {
		panic(err)
	}

	// HGET - 获取单个字段
	name, err := rdb.HGet(ctx, "user:1000", "name").Result()
	if err != nil {
		panic(err)
	}
	fmt.Println("Name:", name) // 输出: John Doe

	// 关闭连接（在程序退出时）
	defer rdb.Close()
}
