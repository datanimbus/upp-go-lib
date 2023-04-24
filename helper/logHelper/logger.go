package logHelper

import (
	"fmt"
	"net/http"
	"strings"

	"bitbucket.org/appveen/upp-go-lib/v2/utils/common"
	"bitbucket.org/appveen/upp-go-lib/v2/utils/constants"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type RequestContext struct {
	fields []zapcore.Field
}

// ########################################### LOG METHOD ##################################
func Info(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Info(msg, fields...)
}

func Debug(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Debug(msg, fields...)
}

func Error(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Error(msg, fields...)
}

func Trace(reqCtx *RequestContext, values ...interface{}) {
	if strings.ToUpper(common.GetLogLevel()) == constants.TRACE && zap.L().Level() == -1 {
		msg, fields := getZapFieldsWithMsg(reqCtx, values...)
		fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
		log.Debug(msg, fields...)
	}
}

func Warn(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Warn(msg, fields...)
}

func Fatal(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Fatal(msg, fields...)
}

// ########################################### LOG MESAGE METHOD ##################################
// func InfoMsg(messages ...string) {
// 	log.Info(concatStringMessages(messages...))
// }

// func DebugMsg(messages ...string) {
// 	log.Debug(concatStringMessages(messages...))
// }
// func ErrorMsg(messages ...string) {
// 	log.Error(concatStringMessages(messages...))
// }

// func TraceMsg(messages ...string) {
// 	if strings.ToUpper(common.GetLogLevel()) == constants.TRACE && zap.L().Level() == -1 {
// 		log.Debug(concatStringMessages(messages...))
// 	}
// }

// func WarnMsg(messages ...string) {
// 	log.Warn(concatStringMessages(messages...))
// }

// func FatalMsg(messages ...string) {
// 	log.Fatal(concatStringMessages(messages...))
// }

// ########################################### WITH ##################################

type Inline struct {
	fields []zapcore.Field
}

func (l *Inline) With(key string, val string) *Inline {
	l.fields = append(l.fields, zap.String(Alias(key), val))
	return l
}

func With(key string, val string) *Inline {
	return &Inline{fields: []zapcore.Field{zap.String(Alias(key), val)}}
}

func (i *Inline) Info(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	fields = append(fields, i.fields...)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Info(msg, fields...)
}

func (i *Inline) Debug(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	fields = append(fields, i.fields...)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Debug(msg, fields...)
}

func (i *Inline) Error(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	fields = append(fields, i.fields...)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Error(msg, fields...)
}

func (i *Inline) Trace(reqCtx *RequestContext, values ...interface{}) {
	if strings.ToUpper(common.GetLogLevel()) == constants.TRACE && zap.L().Level() == -1 {
		msg, fields := getZapFieldsWithMsg(reqCtx, values...)
		fields = append(fields, i.fields...)
		fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
		log.Debug(msg, fields...)
	}
}

func (i *Inline) Warn(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	fields = append(fields, i.fields...)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Warn(msg, fields...)
}

func (i *Inline) Fatal(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	fields = append(fields, i.fields...)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Fatal(msg, fields...)
}

// func concatStringMessages(messages ...string) string {
// 	var q strings.Builder
// 	for _, v := range messages {
// 		q.WriteString(v + " ")
// 	}
// 	return q.String()
// }

// func concatStringMessages(messages ...string) string {
// 	if len(messages) == 0 {
// 		return ""
// 	}
// 	var q strings.Builder
// 	q.Grow(len(messages) * (len(messages[0]) + 1)) // pre-allocate capacity
// 	q.WriteString(messages[0])
// 	for _, v := range messages[1:] {
// 		q.WriteByte(' ')
// 		q.WriteString(v)
// 	}
// 	return q.String()
// }

// func (rc *RequestContext) WithField(key, val string) *RequestContext {
// 	if key == logCollection.RequestStatus {
// 		rc.inlineFields = append(rc.inlineFields, zap.String(processingStatusAlias, val))
// 	}
// 	rc.inlineFields = append(rc.inlineFields, zap.String(Alias(key), val))
// 	return rc
// }

func (rc *RequestContext) With(key, val string) *RequestContext {
	found := false
	keyAlias := Alias(key)
	for i, field := range rc.fields {
		if keyAlias == requestStatusAlias && (rc.fields[i].Key == processingStatusAlias || rc.fields[i].Key == requestStatusAlias) {
			rc.fields[i].String = val
		} else if field.Key == keyAlias {
			rc.fields[i].String = val
			found = true
			break
		}
	}
	if !found && keyAlias == requestStatusAlias {
		rc.fields = append(rc.fields, zap.String(processingStatusAlias, val))
		rc.fields = append(rc.fields, zap.String(requestStatusAlias, val))
	} else if !found {
		rc.fields = append(rc.fields, zap.String(keyAlias, val))
	}
	return rc
}

// func (rc *RequestContext) With(key, val string) *RequestContext {
// 	if key == logCollection.RequestStatus || key == logCollection.EventStatus || key == logCollection.EventName || key == logCollection.JobId {
// 		reqStatusFound := false
// 		eventNameOrStatusFound := false
// 		for i := 0; i < len(rc.fields); i++ {
// 			if key == logCollection.RequestStatus &&
// 				(rc.fields[i].Key == processingStatusAlias || rc.fields[i].Key == requestStatusAlias) {
// 				reqStatusFound = true
// 				rc.fields[i].String = val
// 			}
// 			if (key == logCollection.EventStatus && rc.fields[i].Key == eventStatusAlias) ||
// 				(key == logCollection.EventName && rc.fields[i].Key == eventNameAlias) ||
// 				key == logCollection.JobId {
// 				eventNameOrStatusFound = true
// 				rc.fields[i].String = val
// 			}
// 		}
// 		if key == logCollection.RequestStatus && !reqStatusFound {
// 			rc.fields = append(rc.fields, zap.String(processingStatusAlias, val))
// 			rc.fields = append(rc.fields, zap.String(requestStatusAlias, val))
// 		} else if (key == logCollection.EventStatus || key == logCollection.EventName ||
// 			key == logCollection.JobId) && !eventNameOrStatusFound {
// 			rc.fields = append(rc.fields, zap.String(Alias(key), val))
// 		}
// 	} else {
// 		rc.fields = append(rc.fields, zap.String(Alias(key), val))
// 	}
// 	return rc
// }

// get mapped key alias if present
func Alias(field string) string {
	value := fieldAliasMap[field]
	if value != "" {
		return value
	}
	return field
}

func GetCtxFromRequest(req *http.Request) *RequestContext {
	reqCtx := req.Context().Value("reqCtx")
	if reqCtx == nil {
		return &RequestContext{}
	}
	var r RequestContext = reqCtx.(RequestContext)
	return &r
}

// // return zap fields with message
// func concatAnyMessages(values ...interface{}) string {
// 	var msgB strings.Builder
// 	for _, val := range values {
// 		if err, ok := val.(error); ok {
// 			msgB.WriteString(err.Error() + " ")
// 		} else {
// 			zf := zap.Any("message", val)
// 			msgB.WriteString(zf.String + " ")
// 		}
// 	}
// 	return msgB.String()
// }

// return zap fields with message
func getZapFieldsWithMsg(reqCtx *RequestContext, values ...interface{}) (string, []zapcore.Field) {
	if reqCtx == nil {
		reqCtx = &RequestContext{}
	}
	var msg string
	for _, val := range values {
		switch v := val.(type) {
		case error:
			reqCtx.fields = append(reqCtx.fields, zap.NamedError(errorAlias, v))
		default:
			msg += fmt.Sprint(v) + " "
		}
	}
	// reqCtx.fields = append(reqCtx.fields, reqCtx.inlineFields...)
	// reqCtx.inlineFields = append(reqCtx.inlineFields, zap.String(messageIdentifierAlias, config.GetUUID()))
	// reqCtx.inlineFields = reqCtx.inlineFields[:0] // clear the slice for future use
	return msg, reqCtx.fields
}

// func getZapFieldsWithMsg(reqCtx *RequestContext, values ...interface{}) (string, []zapcore.Field) {
// 	if reqCtx == nil {
// 		reqCtx = &RequestContext{}
// 	}

// 	var msgB bytes.Buffer
// 	fields := make([]zapcore.Field, 0, len(values)+len(reqCtx.inlineFields))

// 	// add UUID in each msg
// 	fields = append(fields, zap.String(logCollection.MessageIdentifier, config.GetUUID()))

// 	for _, val := range values {
// 		switch v := val.(type) {
// 		case error:
// 			fields = append(fields, zap.NamedError(logCollection.Error, v))
// 		default:
// 			msgB.WriteString(fmt.Sprintf("%+v ", v))
// 		}
// 	}

// 	fields = append(fields, reqCtx.inlineFields...)
// 	reqCtx.inlineFields = reqCtx.inlineFields[:0] // clear the slice for future use

// 	return msgB.String(), fields
// }

// // get mapped key alias if present
// func getLoggerMappingFields(field string) string {
// 	value, ok := logFieldMaperConfig[field]
// 	if ok {
// 		return value
// 	}
// 	return field
// }

// // add fields to the context
// func WithField(ctx context.Context, key, value string) context.Context {
// 	ctxFields := getContextFields(ctx)
// 	mappedKey := getLoggerMappingFields(key)
// 	ctxFields = append(ctxFields, zap.Any(mappedKey, value))
// 	ctx = context.WithValue(ctx, logFields, ctxFields)
// 	return ctx
// }
