package auditer

import (
	"go.uber.org/zap"
)

var zlog *zap.SugaredLogger

func GetLogger() *zap.SugaredLogger {
	if zlog != nil {
		InitLogger()
	}

	return zlog
}

func InitLogger() {
	var logger *zap.Logger
	if enableDebugLogs {
		logger, _ = zap.NewDevelopment()
	} else {
		logger, _ = zap.NewProduction()
	}
	defer logger.Sync() // flushes buffer, if any
	zlog = logger.Sugar()
	zlog.Infof("Initialized Logger: %s", "Suggared Logger")
}
