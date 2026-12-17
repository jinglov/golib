package driver

import (
	"testing"
	"time"
)

func TestRegisterRedisUsesPoolConfig(t *testing.T) {
	const name = 987654
	cfg := &RedisConfig{
		DbName:            9,
		DbMaxIdleConns:    7,
		DbConnMaxLifeTime: 30,
	}
	if err := RegisterRedis(name, cfg); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if driver := Rds[name]; driver != nil && driver.Pool != nil {
			driver.Pool.Close()
		}
		delete(Rds, name)
	}()

	if cfg.DbName != 9 {
		t.Fatalf("RegisterRedis modified caller config DbName to %d", cfg.DbName)
	}
	driver := Rds[name]
	driver.Connect()
	if got := driver.Pool.MaxIdle; got != 7 {
		t.Fatalf("MaxIdle = %d, want 7", got)
	}
	if got := driver.Pool.MaxConnLifetime; got != 30*time.Second {
		t.Fatalf("MaxConnLifetime = %v, want %v", got, 30*time.Second)
	}
}
