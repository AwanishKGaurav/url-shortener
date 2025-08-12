package cache

import (
    "context"
    "github.com/redis/go-redis/v9"
    "log"
)

var Rdb *redis.Client
var ctx = context.Background()

func InitRedis() {
    Rdb = redis.NewClient(&redis.Options{
        Addr:     "localhost:6379", 
        Password: "",               
        DB:       0,                
    })


    if err := Rdb.Ping(ctx).Err(); err != nil {
        log.Fatalf("Could not connect to Redis: %v", err)
    }
    log.Println("Connected to Redis")
}
