package main

import (
	"context"
	"fmt"
	"strings"

	"codeberg.org/woodpecker-plugins/go-plugin"
	"github.com/redis/go-redis/v9"
	"github.com/urfave/cli/v3"
)

type Settings struct {
	Key            string
	Value          string
	SentinelHosts  string
	SentinelMaster string
	RedisHost      string
	RedisUser      string
	RedisPass      string
	RedisDb        int
}

type Plugin struct {
	*plugin.Plugin
	Settings *Settings
}

func (p *Plugin) Flags() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:        "key",
			Usage:       "Key to set",
			Sources:     cli.EnvVars("PLUGIN_KEY"),
			Destination: &p.Settings.Key,
		},
		&cli.StringFlag{
			Name:        "value",
			Usage:       "Value to set",
			Sources:     cli.EnvVars("PLUGIN_VALUE"),
			Destination: &p.Settings.Value,
		},
		&cli.StringFlag{
			Name:        "sentinel.hosts",
			Usage:       "Comma-separated list of sentinel hosts",
			Sources:     cli.EnvVars("PLUGIN_SENTINEL_HOSTS"),
			Destination: &p.Settings.SentinelHosts,
		},
		&cli.StringFlag{
			Name:        "sentinel.master",
			Usage:       "Sentinel master name",
			Sources:     cli.EnvVars("PLUGIN_SENTINEL_MASTER"),
			Destination: &p.Settings.SentinelMaster,
		},
		&cli.StringFlag{
			Name:        "redis.host",
			Usage:       "Redis host",
			Sources:     cli.EnvVars("PLUGIN_REDIS_HOST"),
			Destination: &p.Settings.RedisHost,
		},
		&cli.IntFlag{
			Name:        "redis.db",
			Usage:       "Redis DB number",
			Sources:     cli.EnvVars("PLUGIN_REDIS_DB"),
			Destination: &p.Settings.RedisDb,
		},
		&cli.StringFlag{
			Name:        "redis.user",
			Usage:       "Redis username",
			Sources:     cli.EnvVars("PLUGIN_REDIS_USER"),
			Destination: &p.Settings.RedisUser,
		},
		&cli.StringFlag{
			Name:        "redis.pass",
			Usage:       "Redis password",
			Sources:     cli.EnvVars("PLUGIN_REDIS_PASS"),
			Destination: &p.Settings.RedisPass,
		},
	}
}

func (p *Plugin) Execute(ctx context.Context) error {
	var rdb *redis.Client

	if p.Settings.SentinelHosts != "" {
		rdb = redis.NewFailoverClient(&redis.FailoverOptions{
			SentinelAddrs: strings.Split(p.Settings.SentinelHosts, ","),
			MasterName:    p.Settings.SentinelMaster,
			Username:      p.Settings.RedisUser,
			Password:      p.Settings.RedisPass,
			DB:            p.Settings.RedisDb,
			ReplicaOnly:   false,
		})
	} else {
		rdb = redis.NewClient(&redis.Options{
			Addr:     p.Settings.RedisHost,
			Username: p.Settings.RedisUser,
			Password: p.Settings.RedisPass,
			DB:       p.Settings.RedisDb,
		})
	}
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("Failed to connect to Redis: %v", err)
	}

	if p.Settings.Value != "" {
		if err := rdb.Set(ctx, p.Settings.Key, p.Settings.Value, 0).Err(); err != nil {
			return fmt.Errorf("Failed to SET \"%s\": %v", p.Settings.Key, err)
		}
	} else {
		value, err := rdb.Get(ctx, p.Settings.Key).Result()
		if err != nil {
			return fmt.Errorf("Failed to GET \"%s\": %v", p.Settings.Key, err)
		}

		fmt.Print(value)
	}

	return nil
}

func main() {
	p := &Plugin{
		Settings: &Settings{},
	}

	p.Plugin = plugin.New(plugin.Options{
		Name:        "woodpecker-redis",
		Description: "Set redis keys",
		Flags:       p.Flags(),
		Execute:     p.Execute,
	})

	p.Run()
}
