package logger

import (
	"fmt"
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger 是全局日志句柄，所有模块通过 logger.L 访问。
var L *zap.Logger

// Options 初始化 logger 所需参数。
type Options struct {
	Level    string // debug | info | warn | error
	Encoding string // json | console
	Output   string // 日志文件路径，空则只输出到 stdout
}

// Init 根据选项构造 zap.Logger，并在必要时创建输出目录。
func Init(opts Options) error {
	level, err := parseLevel(opts.Level)
	if err != nil {
		return err
	}

	encCfg := zap.NewProductionEncoderConfig()
	encCfg.TimeKey = "ts"
	encCfg.EncodeTime = zapcore.ISO8601TimeEncoder
	encCfg.EncodeLevel = zapcore.CapitalLevelEncoder

	var encoder zapcore.Encoder
	if opts.Encoding == "console" {
		encoder = zapcore.NewConsoleEncoder(encCfg)
	} else {
		encoder = zapcore.NewJSONEncoder(encCfg)
	}

	cores := []zapcore.Core{}

	// stdout core 始终启用
	stdSyncer := zapcore.AddSync(os.Stdout)
	cores = append(cores, zapcore.NewCore(encoder, stdSyncer, level))

	// 文件 core 按需启用
	if opts.Output != "" {
		if err := os.MkdirAll(filepath.Dir(opts.Output), 0o755); err != nil {
			return fmt.Errorf("创建日志目录失败: %w", err)
		}
		f, err := os.OpenFile(opts.Output, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return fmt.Errorf("打开日志文件失败: %w", err)
		}
		cores = append(cores, zapcore.NewCore(encoder, zapcore.AddSync(f), level))
	}

	L = zap.New(zapcore.NewTee(cores...), zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	return nil
}

// parseLevel 将字符串转为 zapcore.Level。
func parseLevel(s string) (zapcore.Level, error) {
	var lvl zapcore.Level
	if err := lvl.UnmarshalText([]byte(s)); err != nil {
		return zapcore.InfoLevel, fmt.Errorf("无法解析日志级别 %q: %w", s, err)
	}
	return lvl, nil
}

// Sync 在进程退出前调用，刷新缓冲。
func Sync() {
	if L != nil {
		_ = L.Sync()
	}
}
