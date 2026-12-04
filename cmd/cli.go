package cmd

import (
	"os"
	"regexp"
	"strconv"

	"github.com/soulteary/cli-kit/configutil"
	"github.com/soulteary/cli-kit/flagutil"
	version "github.com/soulteary/version-kit/v4"
	flags "github.com/spf13/pflag"

	"github.com/soulteary/flare/config/define"
	"github.com/soulteary/flare/config/model"
	"github.com/soulteary/flare/internal/logger"
)

var flagsMapTrimValue = regexp.MustCompile(`=.*`)

func GetCliFlags() (*model.Flags, *flags.FlagSet) {
	var cliFlags = new(model.Flags)
	options := flags.NewFlagSet("appFlags", flags.ContinueOnError)
	options.SortFlags = false

	// port
	options.IntVarP(&cliFlags.Port, _KEY_PORT, _KEY_PORT_SHORT, define.DEFAULT_PORT, "指定监听端口")
	options.StringVar(&cliFlags.AccessLog, _KEY_ACCESS_LOG, define.DEFAULT_ACCESS_LOG, "访问日志模式：errors（仅失败请求）、all（保留健康检查和静态资源过滤）、off（关闭）")
	options.StringVar(&cliFlags.Compression, _KEY_COMPRESSION, define.DEFAULT_COMPRESSION, "响应压缩：gzip（gzip 与 deflate）、all（另加 Brotli 与 Zstandard，占用更多内存）、off（关闭）")
	// guide
	boolVarP(options, &cliFlags.EnableGuide, _KEY_ENABLE_GUIDE, _KEY_ENABLE_GUIDE_SHORT, define.DEFAULT_ENABLE_GUIDE, "启用应用向导")
	// visibility
	options.StringVarP(&cliFlags.Visibility, _KEY_VISIBILITY, _KEY_VISIBILITY_SHORT, define.DEFAULT_VISIBILITY, "调整网站整体可见性")
	// mini_request
	boolVarP(options, &cliFlags.EnableMinimumRequest, _KEY_MINI_REQUEST, _KEY_MINI_REQUEST_SHORT, define.DEFAULT_ENABLE_MINI_REQUEST, "使用请求最小化模式")
	boolVarP(options, &cliFlags.EnableMinimumRequest, _KEY_MINI_REQUEST_OLD, "", define.DEFAULT_ENABLE_MINI_REQUEST, "使用请求最小化模式")
	_ = options.MarkDeprecated(_KEY_MINI_REQUEST_OLD, "please use --"+_KEY_MINI_REQUEST+" instead")
	// offline
	boolVarP(options, &cliFlags.EnableOfflineMode, _KEY_ENABLE_OFFLINE, _KEY_ENABLE_OFFLINE_SHORT, define.DEFAULT_ENABLE_OFFLINE, "启用离线模式")
	// disable_login
	boolVarP(options, &cliFlags.DisableLoginMode, _KEY_DISABLE_LOGIN, _KEY_DISABLE_LOGIN_SHORT, define.DEFAULT_DISABLE_LOGIN, "禁用账号登陆")
	boolVarP(options, &cliFlags.DisableLoginMode, _KEY_DISABLE_LOGIN_OLD, "", define.DEFAULT_DISABLE_LOGIN, "禁用账号登陆")
	_ = options.MarkDeprecated(_KEY_DISABLE_LOGIN_OLD, "please use --"+_KEY_DISABLE_LOGIN+" instead")
	// 启用废弃日志警告
	boolVarP(options, &cliFlags.EnableDeprecatedNotice, _KEY_ENABLE_DEPRECATED_NOTICE, _KEY_ENABLE_DEPRECATED_NOTICE_SHORT, define.DEFAULT_ENABLE_DEPRECATED_NOTICE, "启用废弃日志警告")
	boolVarP(options, &cliFlags.EnableEditor, _KEY_ENABLE_EDITOR, _KEY_ENABLE_EDITOR_SHORT, define.DEFAULT_ENABLE_EDITOR, "启用编辑器")
	// 禁用 CSP
	boolVarP(options, &cliFlags.DisableCSP, _KEY_DISABLE_CSP, _KEY_DISABLE_CSP_SHORT, define.DEFAULT_DISABLE_CSP, "禁用CSP")
	// 主题安全模式
	boolVarP(options, &cliFlags.ThemeSafeMode, _KEY_THEME_SAFE_MODE, "", define.DEFAULT_THEME_SAFE_MODE, "主题安全模式：不读取 themes 目录里的主题")
	// 其他
	options.BoolVarP(&cliFlags.ShowVersion, "version", "v", false, "显示应用版本号")
	options.BoolVarP(&cliFlags.ShowHelp, "help", "h", false, "显示帮助")
	// Cookie
	options.StringVarP(&cliFlags.CookieName, _KEY_COOKIE_NAME, _KEY_COOKIE_NAME_SHORT, define.DEFAULT_COOKIE_NAME, "调整 Cookie 字段名称")
	options.StringVarP(&cliFlags.CookieSecret, _KEY_COOKIE_SECRET, _KEY_COOKIE_SECRET_SHORT, define.DEFAULT_COOKIE_SECRET, "设置 Cookie 密钥（建议使用至少 32 字节的随机值；缺省或过短时自动初始化）")
	boolVarP(options, &cliFlags.CookieSecure, _KEY_COOKIE_SECURE, "", define.DEFAULT_COOKIE_SECURE, "强制会话 Cookie 仅通过 HTTPS 发送（TLS 直连自动启用）")

	if err := options.Parse(os.Args); err != nil {
		cliFlags.ConfigError = describeFlagError(err)
	}

	return cliFlags, options
}

// GetFlagsMaps returns a set of flag names that appear in os.Args (supports -x, --x, -x=val, --x=val).
// Used by tests. For unregistered flags (e.g. debug) use flagutil.HasFlagInOSArgs.
func GetFlagsMaps() map[string]bool {
	keys := make(map[string]bool)
	if len(os.Args) <= 1 {
		return keys
	}
	for _, key := range os.Args[1:] {
		var name string
		if len(key) >= 2 && key[:2] == "--" {
			name = flagsMapTrimValue.ReplaceAllString(key[2:], "")
		} else if len(key) >= 1 && key[:1] == "-" {
			name = flagsMapTrimValue.ReplaceAllString(key[1:], "")
		}
		if name != "" {
			keys[name] = true
		}
	}
	return keys
}

// CheckFlagsExists returns true if any of keys is present in dict.
// Returns false if dict is nil.
func CheckFlagsExists(dict map[string]bool, keys []string) bool {
	if dict == nil {
		return false
	}
	for _, key := range keys {
		if dict[key] {
			return true
		}
	}
	return false
}

func parseCLI(baseFlags model.Flags) model.Flags {
	cliFlags, fs := GetCliFlags()
	if cliFlags.ConfigError != "" {
		baseFlags.ConfigError = cliFlags.ConfigError
	}
	recordRuntimeLoginFlags(&baseFlags, cliFlags, fs)
	exit := ExecuteCLI(cliFlags, fs)
	if exit {
		os.Exit(0)
	}
	GetVersion(true)

	// Resolve from CLI when flag is set, else keep base (env + envfile). Empty envKey = no env re-read.
	port, err := configutil.ResolvePortPflag(fs, _KEY_PORT, "", baseFlags.Port)
	if err != nil {
		port = define.DEFAULT_PORT
	}
	baseFlags.Port = port
	if fs.Changed(_KEY_ACCESS_LOG) {
		baseFlags.AccessLog = normalizeAccessLog(cliFlags.AccessLog, "--"+_KEY_ACCESS_LOG)
	}
	if fs.Changed(_KEY_COMPRESSION) {
		baseFlags.Compression = normalizeCompression(cliFlags.Compression, "--"+_KEY_COMPRESSION)
	}

	// Canonical/deprecated spellings share a pflag destination. Use its final
	// value whenever either name was explicitly set: last occurrence wins across
	// both spellings and shorthands, and an alias alone overrides env/.env too.
	if fs.Changed(_KEY_MINI_REQUEST) || fs.Changed(_KEY_MINI_REQUEST_OLD) {
		baseFlags.EnableMinimumRequest = cliFlags.EnableMinimumRequest
	}
	if fs.Changed(_KEY_DISABLE_LOGIN) || fs.Changed(_KEY_DISABLE_LOGIN_OLD) {
		baseFlags.DisableLoginMode = cliFlags.DisableLoginMode
	}
	baseFlags.DisableCSP = configutil.ResolveBoolPflag(fs, _KEY_DISABLE_CSP, "", baseFlags.DisableCSP)
	baseFlags.ThemeSafeMode = configutil.ResolveBoolPflag(fs, _KEY_THEME_SAFE_MODE, "", baseFlags.ThemeSafeMode)

	applyVisibilityFlag(&baseFlags, cliFlags.Visibility, fs.Changed(_KEY_VISIBILITY))

	baseFlags.EnableOfflineMode = configutil.ResolveBoolPflag(fs, _KEY_ENABLE_OFFLINE, "", baseFlags.EnableOfflineMode)
	baseFlags.EnableDeprecatedNotice = configutil.ResolveBoolPflag(fs, _KEY_ENABLE_DEPRECATED_NOTICE, "", baseFlags.EnableDeprecatedNotice)
	baseFlags.EnableGuide = configutil.ResolveBoolPflag(fs, _KEY_ENABLE_GUIDE, "", baseFlags.EnableGuide)
	baseFlags.EnableEditor = configutil.ResolveBoolPflag(fs, _KEY_ENABLE_EDITOR, "", baseFlags.EnableEditor)

	baseFlags.CookieName = configutil.ResolveStringPflag(fs, _KEY_COOKIE_NAME, "", baseFlags.CookieName, true)
	baseFlags.CookieSecret = configutil.ResolveStringPflag(fs, _KEY_COOKIE_SECRET, "", baseFlags.CookieSecret, true)
	baseFlags.CookieSecure = configutil.ResolveBoolPflag(fs, _KEY_COOKIE_SECURE, "", baseFlags.CookieSecure)

	// Forcibly disable debug mode in non-development mode
	if !version.Default().IsDev() {
		baseFlags.DebugMode = false
	} else {
		baseFlags.DebugMode = flagutil.HasFlagInOSArgs("D") || flagutil.HasFlagInOSArgs("debug")
	}

	return baseFlags
}

func recordRuntimeLoginFlags(baseFlags, cliFlags *model.Flags, fs *flags.FlagSet) {
	if baseFlags.RuntimeInputs != nil {
		for _, entry := range []struct{ flag, legacy, key string }{
			{_KEY_DISABLE_LOGIN, _KEY_DISABLE_LOGIN_OLD, "FLARE_DISABLE_LOGIN"},
			{_KEY_VISIBILITY, "", "FLARE_VISIBILITY"},
		} {
			if fs.Changed(entry.flag) || (entry.legacy != "" && fs.Changed(entry.legacy)) {
				value := cliFlags.Visibility
				if entry.key == "FLARE_DISABLE_LOGIN" {
					value = strconv.FormatBool(cliFlags.DisableLoginMode)
				}
				baseFlags.RuntimeInputs[entry.key] = value
				baseFlags.InputSources[entry.key] = "CLI"
			}
		}
	}
}

func applyVisibilityFlag(baseFlags *model.Flags, cliVisibility string, explicitlySet bool) {
	visibility := baseFlags.Visibility
	if explicitlySet {
		visibility = cliVisibility
	}
	visibility = normalizeVisibility(visibility)
	switch visibility {
	case "DEFAULT", "PRIVATE":
	default:
		logger.GetLogger().Warn("Invalid visibility; using PRIVATE with login enabled. Allowed values: DEFAULT, PRIVATE")
		visibility = "PRIVATE"
		baseFlags.DisableLoginMode = false
	}
	baseFlags.Visibility = visibility

}
