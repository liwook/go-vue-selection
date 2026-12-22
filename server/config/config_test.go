package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// validConfig 是一份能通过 validate 的最小可用 TOML 配置。
// 故意不写 log.output / postgres.port 等可选项，用于同时验证内置默认值是否生效。
const validConfig = `
name = "vue_admin"
port = 9001

[log]
level = "debug"
filename = "app.log"

[postgres]
host = "127.0.0.1"
user = "postgres"
password = "postgres"
dbname = "vue_admin"

[auth]
jwt_secret = "a-strong-random-secret"
jwt_expire = 100
`

// configOverridingDefaults 在必填项之外，显式覆盖了 log.max_size，其余可选项仍留空。
const configOverridingDefaults = `
name = "vue_admin"

[log]
level = "debug"
filename = "app.log"
max_size = 1

[postgres]
host = "127.0.0.1"
user = "postgres"
dbname = "vue_admin"

[auth]
jwt_secret = "a-strong-random-secret"
`

// writeConfig 把配置内容写入临时文件并返回其路径。
func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config file failed: %v", err)
	}
	return path
}

// loadFile 写入配置内容并加载，失败即终止用例。
func loadFile(t *testing.T, content string) *AppConfig {
	t.Helper()
	conf := new(AppConfig)
	if err := load(writeConfig(t, content), conf); err != nil {
		t.Fatalf("load config failed: %v", err)
	}
	return conf
}

func TestLoadFromFile(t *testing.T) {
	c := loadFile(t, validConfig)

	if c.Name != "vue_admin" || c.Port != 9001 {
		t.Errorf("name/port mismatch: got %q/%d", c.Name, c.Port)
	}
	if c.Log.Level != "debug" || c.Log.Filename != "app.log" {
		t.Errorf("log mismatch: got %q/%q", c.Log.Level, c.Log.Filename)
	}
	if c.Auth.JwtSecret != "a-strong-random-secret" || c.Auth.JwtExpire != 100 {
		t.Errorf("auth mismatch: got %q/%d", c.Auth.JwtSecret, c.Auth.JwtExpire)
	}
	if c.Static.Host != "127.0.0.1" || c.SnowFlake.MachineID != 1 {
		t.Errorf("defaults not applied: %+v / %+v", c.Static, c.SnowFlake)
	}
}

func TestDefaultsAppliedAndOverridable(t *testing.T) {
	// 配置文件里没出现的可选项回落到默认值
	c := loadFile(t, validConfig)
	if c.Log.Output != "file" || c.Log.MaxSize != 200 || c.Log.MaxBackups != 7 {
		t.Errorf("log defaults not applied: %+v", c.Log)
	}
	if c.Postgres.Port != 5432 || c.Postgres.SearchPath != "app,public" || c.Postgres.MaxOpenConns != 50 {
		t.Errorf("postgres defaults not applied: %+v", c.Postgres)
	}
	if c.Pprof.Port != 6060 || c.Pprof.Enabled {
		t.Errorf("pprof defaults not applied: %+v", c.Pprof)
	}

	// 显式配置的值覆盖默认值，同段内未配置的相邻字段仍是默认值
	o := loadFile(t, configOverridingDefaults)
	if o.Log.MaxSize != 1 {
		t.Errorf("log.max_size should be overridden, got %d", o.Log.MaxSize)
	}
	if o.Log.MaxAge != 30 {
		t.Errorf("log.max_age should keep the default, got %d", o.Log.MaxAge)
	}
}

func TestEnvOverridesFile(t *testing.T) {
	// 覆盖：顶级 key、嵌套 key、自带下划线的 key，以及字符串数值落到 int 字段
	t.Setenv("VUE_ADMIN_PORT", "9100")
	t.Setenv("VUE_ADMIN_POSTGRES_HOST", "pg")
	t.Setenv("VUE_ADMIN_POSTGRES_PORT", "6000")
	t.Setenv("VUE_ADMIN_AUTH_JWT_SECRET", "secret-from-env-1234567890")
	// 无前缀的环境变量不应被读取
	t.Setenv("POSTGRES_HOST", "should-be-ignored")

	c := loadFile(t, validConfig)

	if c.Port != 9100 {
		t.Errorf("port not overridden by env: got %d", c.Port)
	}
	if c.Postgres.Host != "pg" {
		t.Errorf("postgres.host not overridden by env: got %q", c.Postgres.Host)
	}
	// 环境变量取到的都是字符串，靠 WeaklyTypedInput 落到 int 字段
	if c.Postgres.Port != 6000 {
		t.Errorf("postgres.port not overridden by env: got %d", c.Postgres.Port)
	}
	if c.Auth.JwtSecret != "secret-from-env-1234567890" {
		t.Errorf("auth.jwt_secret not overridden by env: got %q", c.Auth.JwtSecret)
	}
}

func TestValidateMissingRequired(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{
			name: "missing name",
			content: `
[log]
level = "info"
filename = "app.log"
[postgres]
host = "127.0.0.1"
user = "postgres"
dbname = "vue_admin"
[auth]
jwt_secret = "a-strong-random-secret"
`,
			wantErr: "app.name",
		},
		{
			name: "missing postgres host",
			content: `
name = "vue_admin"
[log]
level = "info"
filename = "app.log"
[postgres]
user = "postgres"
dbname = "vue_admin"
[auth]
jwt_secret = "a-strong-random-secret"
`,
			wantErr: "postgres.host",
		},
		{
			name: "missing jwt secret",
			content: `
name = "vue_admin"
[log]
level = "info"
filename = "app.log"
[postgres]
host = "127.0.0.1"
user = "postgres"
dbname = "vue_admin"
`,
			wantErr: "auth.jwt_secret",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := load(writeConfig(t, tt.content), new(AppConfig))
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error %q should contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestInitFileNotExist(t *testing.T) {
	// 配置文件缺失必须 Fail Fast，而不是带着零值配置继续跑
	if _, err := Init(filepath.Join(t.TempDir(), "not-exist.toml")); err == nil {
		t.Fatal("expected error when config file does not exist")
	}
}

func TestReloadUpdatesConfigInPlace(t *testing.T) {
	path := writeConfig(t, validConfig)
	// 外部（main / router）持有的是这个指针，热更新必须原地覆盖而不是换新指针
	conf := new(AppConfig)
	if err := load(path, conf); err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if conf.Static.Host != "127.0.0.1" {
		t.Fatalf("static.host should fall back to default, got %q", conf.Static.Host)
	}

	changed := validConfig + "\n[static]\nhost = \"10.0.0.1\"\n"
	if err := os.WriteFile(path, []byte(changed), 0o600); err != nil {
		t.Fatalf("rewrite config failed: %v", err)
	}
	if err := load(path, conf); err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if conf.Static.Host != "10.0.0.1" {
		t.Errorf("static.host not updated in place: got %q", conf.Static.Host)
	}

	// 把 static 段从文件里删掉后，旧值不应残留（koanf 的 Load 是合并语义，
	// 因此 load 每次都新建实例，而不是往旧实例上合并）
	if err := os.WriteFile(path, []byte(validConfig), 0o600); err != nil {
		t.Fatalf("rewrite config failed: %v", err)
	}
	if err := load(path, conf); err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if conf.Static.Host != "127.0.0.1" {
		t.Errorf("removed key should fall back to default, got %q", conf.Static.Host)
	}
}

func TestEnvKey(t *testing.T) {
	tests := []struct {
		env  string
		want string
	}{
		{"VUE_ADMIN_PORT", "port"},
		{"VUE_ADMIN_POSTGRES_HOST", "postgres.host"},
		// jwt_secret 自带下划线，不能被拆成 auth.jwt.secret
		{"VUE_ADMIN_AUTH_JWT_SECRET", "auth.jwt_secret"},
		{"VUE_ADMIN_LOG_MAX_SIZE", "log.max_size"},
		{"VUE_ADMIN_", ""}, // 空 key 会被 provider 忽略
	}

	for _, tt := range tests {
		t.Run(tt.env, func(t *testing.T) {
			if got := envKey(tt.env); got != tt.want {
				t.Errorf("envKey(%q) = %q, want %q", tt.env, got, tt.want)
			}
		})
	}
}
