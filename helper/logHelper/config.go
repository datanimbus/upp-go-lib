package logHelper

import (
	sysLog "log"
	"strings"
	"time"

	"github.com/datanimbus/upp-go-lib/v2/helper/mongoHelper"
	"github.com/datanimbus/upp-go-lib/v2/logCollection"
	"github.com/datanimbus/upp-go-lib/v2/utils/common"
	"github.com/datanimbus/upp-go-lib/v2/utils/constants"
	"go.mongodb.org/mongo-driver/bson"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	log *zap.Logger
	// stores aliass for offered fields
	fieldAliasMap        = map[string]string{}
	dateTimeFormatLayout = common.Getenv("DATE_TIME_FORMAT_GO", "")
	countryCode          = common.Getenv("COUNTRY_CODE", "")
	appName              = common.Getenv("APP_NAME", "UPP")
	timeZone             = getTimeZone()
	namespace            = common.GetNameSpace()
	hostname             = common.GetHostname()
)

func SetLogger() {
	if log != nil {
		return
	}
	loadFieldAliases(common.Getenv(constants.CLIENT_LOG_MAP_IDENTIFIER, "DEFAULT"))

	zapConfig := getZapConfig()
	switch strings.ToUpper(common.GetLogLevel()) {
	case constants.INFO:
		zapConfig.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	case constants.TRACE, constants.DEBUG:
		zapConfig.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	case constants.WARN:
		zapConfig.Level = zap.NewAtomicLevelAt(zap.WarnLevel)
	case constants.ERROR:
		zapConfig.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		zapConfig.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	loggingFormat := strings.ToUpper(common.Getenv(constants.LOG_FORMAT, constants.TEXT))
	switch loggingFormat {
	case constants.JSON:
		zapConfig.Encoding = strings.ToLower(constants.JSON)
	case constants.TEXT:
		zapConfig.Encoding = constants.CONSOLE
	default:
		zapConfig.Encoding = constants.CONSOLE
	}
	log = zap.Must(zapConfig.Build(zap.AddCallerSkip(1)))
	defer log.Sync()
	loadPIIConfig()
}

// get default zap config
func getZapConfig() zap.Config {

	zapConfig := zap.Config{}
	zapConfig.EncoderConfig.EncodeTime = customeTimeEncoder
	zapConfig.EncoderConfig.TimeKey = datetimeAlias
	zapConfig.EncoderConfig.LevelKey = levelAlias
	zapConfig.EncoderConfig.MessageKey = messageAlias
	zapConfig.EncoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	zapConfig.EncoderConfig.CallerKey = eventHeaderAlias
	zapConfig.EncoderConfig.EncodeCaller = zapcore.FullCallerEncoder
	zapConfig.OutputPaths = []string{"stdout"}
	zapConfig.ErrorOutputPaths = []string{"stderr"}
	zapConfig.DisableCaller = false
	logFieldsMap := map[string]interface{}{
		hostnameAlias:    hostname,
		namespaceAlias:   namespace,
		appNameAlias:     appName,
		timeZoneAlias:    timeZone,
		countryCodeAlias: countryCode,
	}

	zapConfig.InitialFields = logFieldsMap
	return zapConfig
}

func customeTimeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	if dateTimeFormatLayout != "" {
		enc.AppendString(t.Format(dateTimeFormatLayout))
	} else {
		enc.AppendString(t.Format(time.RFC3339))
	}
}

func getTimeZone() string {
	return time.Now().Format("-07:00")
}

// load mapper field aliase config from db
func loadFieldAliases(identifier string) {
	if identifier == "" || identifier == "DEFAULT" {
		return
	}
	sysLog.Println("Fetching log config :" + identifier)
	result, err := mongoHelper.UseMongoDb().QueryOne("logs.mapper", bson.M{"_id": identifier}, nil)
	if err != nil {
		if err.Error() == "mongo: no documents in result" {
			return
		}
		sysLog.Println("Error occured while getting data from  log.mapper Error:" + err.Error())
		return
	}
	if result == nil {
		sysLog.Println("No Log Mapper Config Found For :" + identifier)
		return
	}
	logMapperCollection := logCollection.LogMapper{}
	err = result.Decode(&logMapperCollection)
	if err != nil {
		sysLog.Println("Error while loading mapper config for :" + identifier)
		return
	}
	fieldAliasMap[logCollection.Datetime] = logMapperCollection.Mapping.Datetime
	fieldAliasMap[logCollection.TimeZone] = logMapperCollection.Mapping.TimeZone
	fieldAliasMap[logCollection.AppName] = logMapperCollection.Mapping.AppName
	fieldAliasMap[logCollection.RequestIdentifier] = logMapperCollection.Mapping.RequestIdentifier
	fieldAliasMap[logCollection.MessageIdentifier] = logMapperCollection.Mapping.MessageIdentifier
	fieldAliasMap[logCollection.TrackingId] = logMapperCollection.Mapping.TrackingId
	fieldAliasMap[logCollection.CountryCode] = logMapperCollection.Mapping.CountryCode
	fieldAliasMap[logCollection.Hostname] = logMapperCollection.Mapping.Hostname
	fieldAliasMap[logCollection.EventName] = logMapperCollection.Mapping.EventName
	fieldAliasMap[logCollection.EventHeader] = logMapperCollection.Mapping.EventHeader
	fieldAliasMap[logCollection.Message] = logMapperCollection.Mapping.Message
	fieldAliasMap[logCollection.EventStatus] = logMapperCollection.Mapping.EventStatus
	fieldAliasMap[logCollection.ProcessingStatus] = logMapperCollection.Mapping.ProcessingStatus
	fieldAliasMap[logCollection.RequestStatus] = logMapperCollection.Mapping.RequestStatus
	fieldAliasMap[logCollection.Level] = logMapperCollection.Mapping.Level
	fieldAliasMap[logCollection.ExceptionCode] = logMapperCollection.Mapping.ExceptionCode
	fieldAliasMap[logCollection.Error] = logMapperCollection.Mapping.Error
	fieldAliasMap[logCollection.Namespace] = logMapperCollection.Mapping.Namespace

	assignIfPresent(&namespaceAlias, logMapperCollection.Mapping.Namespace)
	assignIfPresent(&hostnameAlias, logMapperCollection.Mapping.Hostname)
	assignIfPresent(&datetimeAlias, logMapperCollection.Mapping.Datetime)
	assignIfPresent(&timeZoneAlias, logMapperCollection.Mapping.TimeZone)
	assignIfPresent(&appNameAlias, logMapperCollection.Mapping.AppName)
	assignIfPresent(&messageAlias, logMapperCollection.Mapping.Message)
	assignIfPresent(&levelAlias, logMapperCollection.Mapping.Level)
	assignIfPresent(&countryCodeAlias, logMapperCollection.Mapping.CountryCode)
	assignIfPresent(&eventHeaderAlias, logMapperCollection.Mapping.EventHeader)
	assignIfPresent(&errorAlias, logMapperCollection.Mapping.Error)
	assignIfPresent(&messageIdentifierAlias, logMapperCollection.Mapping.MessageIdentifier)
	assignIfPresent(&processingStatusAlias, logMapperCollection.Mapping.ProcessingStatus)
	assignIfPresent(&requestStatusAlias, logMapperCollection.Mapping.RequestStatus)
	assignIfPresent(&eventStatusAlias, logMapperCollection.Mapping.EventStatus)
	assignIfPresent(&eventNameAlias, logMapperCollection.Mapping.EventName)

	sysLog.Println("Log mapper config loaded succesfully for :" + identifier)
}
func assignIfPresent(value *string, val string) {
	if val != "" {
		*value = val
	}
}
