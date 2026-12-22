// Package config 负责应用配置的加载、校验与热更新。
//
// 优先级（后者覆盖前者）：内置默认值 < TOML 配置文件 < VUE_ADMIN_ 前缀的环境变量。
package config

import (
	"fmt"
	"log/slog"
	"strings"

	koanftoml "github.com/knadh/koanf/parsers/toml/v2"
	koanfenv "github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

const (
	// delim 为 koanf 的 key 路径分隔符，例如 postgres.host。
	delim = "."
	// envPrefix 为环境变量前缀，只有带该前缀的变量才会被读取并覆盖配置文件。
	envPrefix = "VUE_ADMIN_"
	// minJwtSecretLen 为 JWT 密钥的建议最小长度，低于该值只告警不阻断。
	minJwtSecretLen = 16
)

type AppConfig struct {
	Name      string         `koanf:"name"`
	Mode      string         `koanf:"mode"`
	Port      int            `koanf:"port"`
	Log       LogConfig      `koanf:"log"`
	Postgres  PostgresConfig `koanf:"postgres"`
	SnowFlake SnowFlake      `koanf:"snowflake"`
	Static    Static         `koanf:"static"`
	Pprof     PprofConfig    `koanf:"pprof"`
	Auth      AuthConfig     `koanf:"auth"`
}

type AuthConfig struct {
	JwtSecret string `koanf:"jwt_secret"`
	JwtExpire int    `koanf:"jwt_expire"`
}

// PprofConfig 控制独立的 pprof 调试端口。
// 采用独立端口 + 仅绑定 localhost 的方案，常驻但零额外暴露面，
// 主业务端口（port）不会暴露 /debug/pprof。
type PprofConfig struct {
	Enabled bool `koanf:"enabled"` // 是否开启 pprof 调试 server，默认 false
	Port    int  `koanf:"port"`    // 调试端口，默认 6060；仅绑定 127.0.0.1
}

type Static struct {
	Host string `koanf:"host"`
	Path string `koanf:"path"`
}

type SnowFlake struct {
	MachineID int64 `koanf:"machine_id"`
}

type LogConfig struct {
	Level      string `koanf:"level"`
	Output     string `koanf:"output"` // file | stdout | both（默认 file）
	Filename   string `koanf:"filename"`
	MaxSize    int    `koanf:"max_size"`
	MaxAge     int    `koanf:"max_age"`
	MaxBackups int    `koanf:"max_backups"`
}

type PostgresConfig struct {
	Host         string `koanf:"host"`
	User         string `koanf:"user"`
	Password     string `koanf:"password"`
	DbName       string `koanf:"dbname"`
	Port         int    `koanf:"port"`
	SearchPath   string `koanf:"search_path"`
	MaxOpenConns int    `koanf:"max_open_conns"`
	MaxIdleConns int    `koanf:"max_idle_conns"`
}

// defaultConfig 返回带默认值的配置，优先级最低。
// 必填项（name / postgres.host 等）故意留空，交给 validate 在启动期 Fail Fast。
func defaultConfig() AppConfig {
	return AppConfig{
		Mode:      "dev",
		Port:      9000,
		Static:    Static{Host: "127.0.0.1", Path: "./static"},
		SnowFlake: SnowFlake{MachineID: 1},
		Pprof:     PprofConfig{Port: 6060},
		Auth:      AuthConfig{JwtExpire: 8760},
		Log:       LogConfig{Output: "file", MaxSize: 200, MaxAge: 30, MaxBackups: 7},
		Postgres:  PostgresConfig{Port: 5432, SearchPath: "app,public", MaxOpenConns: 50, MaxIdleConns: 10},
	}
}

// changeHooks 保存配置热更新时回调的钩子（如日志等级热更新）。
// 采用注册机制而非直接调用具体包，是为了避免 config 反向依赖下游包造成循环引用。
// 钩子只在启动期注册、运行期只读，故无需加锁。
var changeHooks []func(*AppConfig)

// OnChange 注册一个配置变更钩子，配置热更新触发时会传入最新的 *AppConfig。
func OnChange(h func(*AppConfig)) {
	changeHooks = append(changeHooks, h)
}

// Init 加载配置并启动文件监听，返回对外只读的配置指针。
// 该指针在整个进程生命周期内保持稳定，热更新时原地覆盖其字段值，
// 因此 main / router 持有的指针无需替换即可看到最新配置。
func Init(configPath string) (*AppConfig, error) {
	conf := new(AppConfig)
	if err := load(configPath, conf); err != nil {
		fmt.Printf("init config failed, err:%v\n", err)
		return nil, err
	}

	fp := file.Provider(configPath)
	if err := fp.Watch(func(_ any, err error) {
		if err != nil {
			slog.Error("watch config file failed", "file", configPath, "error", err)
			return
		}
		slog.Info("配置文件修改了...", "file", configPath)
		if err := load(configPath, conf); err != nil {
			// 热更新失败继续沿用旧配置，避免一次误改把进程打挂
			slog.Error("reload config failed, keep the previous config", "error", err)
			return
		}
		for _, h := range changeHooks {
			h(conf)
		}
	}); err != nil {
		// 监听失败不阻断启动：配置已经可用，只是少了热更新能力
		slog.Warn("watch config file failed, hot reload disabled", "file", configPath, "error", err)
	}
	return conf, nil
}

// load 跑一遍「配置文件 → 环境变量」，校验通过后才写回 conf。
// 每次都新建 koanf 实例：koanf 的 Load 是合并语义，
// 复用旧实例会让「配置文件里删掉的 key」以旧值残留下来。
func load(path string, conf *AppConfig) error {
	k := koanf.New(delim)
	if err := k.Load(file.Provider(path), koanftoml.Parser()); err != nil {
		return fmt.Errorf("load config file %q failed: %w", path, err)
	}
	if err := k.Load(koanfenv.Provider(delim, koanfenv.Opt{
		Prefix: envPrefix,
		TransformFunc: func(key, v string) (string, any) {
			return envKey(key), v
		},
	}), nil); err != nil {
		return fmt.Errorf("load config env failed: %w", err)
	}

	// 先用默认值打底，再让配置覆盖：mapstructure 不会清掉输入里不存在的 key（含嵌套结构体）。
	// Unmarshal 默认使用 koanf tag，且默认开启 WeaklyTypedInput，
	// 使环境变量里的字符串（如 VUE_ADMIN_POSTGRES_PORT="5432"）能落到 int 字段。
	next := defaultConfig()
	if err := k.Unmarshal("", &next); err != nil {
		return fmt.Errorf("unmarshal config failed: %w", err)
	}
	if err := validate(&next); err != nil {
		return err
	}

	*conf = next
	return nil
}

// envKey 把环境变量名映射为 koanf 的 key path：
//
//	VUE_ADMIN_PORT            -> port
//	VUE_ADMIN_POSTGRES_HOST   -> postgres.host
//	VUE_ADMIN_AUTH_JWT_SECRET -> auth.jwt_secret
//
// 只把第一段当配置段名，其余下划线原样保留：若把所有 _ 都替换成 .，
// jwt_secret 会被拆成 auth.jwt.secret 而失效。
func envKey(key string) string {
	key = strings.ToLower(strings.TrimPrefix(key, envPrefix))
	parts := strings.Split(key, "_")
	if len(parts) == 1 {
		return key
	}
	return parts[0] + delim + strings.Join(parts[1:], "_")
}

// validate 校验关键必填配置，缺失即返回错误以触发 Fail Fast。
func validate(c *AppConfig) error {
	required := []struct{ key, val string }{
		{"app.name", c.Name},
		{"log.level", c.Log.Level},
		{"log.filename", c.Log.Filename},
		{"postgres.host", c.Postgres.Host},
		{"postgres.user", c.Postgres.User},
		{"postgres.dbname", c.Postgres.DbName},
		{"auth.jwt_secret", c.Auth.JwtSecret},
	}
	for _, r := range required {
		if r.val == "" {
			return fmt.Errorf("config: %s is required", r.key)
		}
	}

	// 弱密钥只告警：本地开发与 CI 用的示例配置不该因此起不来，
	// 但生产环境必须换成强随机密钥。
	if len(c.Auth.JwtSecret) < minJwtSecretLen {
		slog.Warn("config: auth.jwt_secret is too short, use a strong random secret in production")
	}
	return nil
}
