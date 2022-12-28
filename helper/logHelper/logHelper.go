package logHelper

import (
	"strings"

	"bitbucket.org/appveen/upp-go-lib/utils/common"
	log "github.com/sirupsen/logrus"
)

func SetLogger() {
	logLevel := strings.ToUpper(common.GetLogLevel())
	switch logLevel {
	case "INFO":
		log.SetLevel(log.InfoLevel)
	case "TRACE":
		log.SetLevel(log.TraceLevel)
	case "DEBUG":
		log.SetLevel(log.DebugLevel)
	case "WARN":
		log.SetLevel(log.WarnLevel)
	case "ERROR":
		log.SetLevel(log.ErrorLevel)
	default:
		log.SetLevel(log.InfoLevel)
	}
	log.SetFormatter(&log.TextFormatter{ForceColors: true, FullTimestamp: true})
}
