package driver

import (
	"errors"
	"github.com/garyburd/redigo/redis"
	"sync"
	"time"
)

var (
	rdsMu sync.Mutex
	Rds   = make(map[int]*RedisDriver)
)

type RedisDriver struct {
	mu        sync.Mutex
	Connected bool
	cfg       *RedisConfig
	Pool      *redis.Pool
}

type RedisConfig struct {
	DbHost            string `yaml:"dbHost"`
	DbPwd             string `yaml:"dbPwd"`
	DbName            int    `yaml:"dbName"`
	DbMaxIdleConns    int    `yaml:"dbMaxIdleConns"`    // 连接池最大空闲连接数；0 时沿用默认值 100。
	DbConnMaxLifeTime int    `yaml:"dbConnMaxLifeTime"` // 连接最大存活时间，单位为秒；0 表示不限制。
}

func RegisterRedis(name int, cfg *RedisConfig) (err error) {
	rdsMu.Lock()
	defer rdsMu.Unlock()
	if cfg == nil {
		return errors.New("redis config is nil")
	}
	if cfg.DbMaxIdleConns < 0 {
		return errors.New("redis max idle connections cannot be negative")
	}
	if cfg.DbConnMaxLifeTime < 0 {
		return errors.New("redis max connection lifetime cannot be negative")
	}
	cfgCopy := *cfg
	cfgCopy.DbName = name
	md := new(RedisDriver)
	md.cfg = &cfgCopy
	err = md.Register(md.cfg)
	if err != nil {
		return
	}
	Rds[name] = md
	return
}

func GetRedis(name int) (conn redis.Conn) {
	rdsMu.Lock()
	md := Rds[name]
	rdsMu.Unlock()
	if md == nil {
		return
	}
	md.mu.Lock()
	if !md.Connected {
		md.connectLocked()
	}
	pool := md.Pool
	md.mu.Unlock()
	if pool == nil {
		return
	}
	conn = pool.Get()
	return
}

func (p *RedisDriver) Register(cfg *RedisConfig) (err error) {
	//todo cfg的基础判断
	p.cfg = cfg
	return
}

func (p *RedisDriver) Connect() {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.connectLocked()
}

func (p *RedisDriver) connectLocked() {
	if p.cfg == nil || p.Pool != nil {
		return
	}
	maxIdle := p.cfg.DbMaxIdleConns
	if maxIdle == 0 {
		maxIdle = 100
	}
	p.Pool = &redis.Pool{
		MaxIdle:         maxIdle,
		MaxConnLifetime: time.Duration(p.cfg.DbConnMaxLifeTime) * time.Second,
		IdleTimeout:     240 * time.Second,
		Dial: func() (redis.Conn, error) {
			c, err := redis.Dial("tcp", p.cfg.DbHost)
			if err != nil {
				return nil, err
			}
			if p.cfg.DbPwd != "" {
				if _, err := c.Do("AUTH", p.cfg.DbPwd); err != nil {
					c.Close()
					return nil, err
				}
			}
			if p.cfg.DbName > 0 {
				if _, err := c.Do("SELECT", p.cfg.DbName); err != nil {
					c.Close()
					return nil, err
				}
			}
			return c, err
		},
		TestOnBorrow: func(c redis.Conn, t time.Time) error {
			_, err := c.Do("PING")
			return err
		},
	}
	p.Connected = true
}
