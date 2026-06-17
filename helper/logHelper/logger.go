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

// ########################################### LOG METHOD WITH CTX##################################
func (rc *RequestContext) With(key, val string) *RequestContext {
	isFound := false
	keyAlias := Alias(key)
	keys := make(map[string]struct{}, 0)
	if keyAlias == requestStatusAlias || keyAlias == processingStatusAlias {
		keys[requestStatusAlias] = struct{}{}
		keys[processingStatusAlias] = struct{}{}
	} else {
		keys[keyAlias] = struct{}{}
	}
	for i, field := range rc.fields {
		if _, ok := keys[field.Key]; ok {
			rc.fields[i].String = val
			delete(keys, field.Key)
			isFound = true
		}
		if len(keys) == 0 {
			break
		}
	}
	if !isFound && (keyAlias == requestStatusAlias || keyAlias == processingStatusAlias) {
		rc.fields = append(rc.fields, zap.String(processingStatusAlias, val))
		rc.fields = append(rc.fields, zap.String(requestStatusAlias, val))
	} else if !isFound {
		rc.fields = append(rc.fields, zap.String(keyAlias, val))
	}
	return rc
}

func Info(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	msg, fields = maskLogPayload(msg, fields)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Info(msg, fields...)
}

func Debug(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	msg, fields = maskLogPayload(msg, fields)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Debug(msg, fields...)
}

func Error(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	msg, fields = maskLogPayload(msg, fields)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Error(msg, fields...)
}

func Trace(reqCtx *RequestContext, values ...interface{}) {
	if strings.ToUpper(common.GetLogLevel()) == constants.TRACE && zap.L().Level() == -1 {
		msg, fields := getZapFieldsWithMsg(reqCtx, values...)
		msg, fields = maskLogPayload(msg, fields)
		fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
		log.Debug(msg, fields...)
	}
}

func Warn(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	msg, fields = maskLogPayload(msg, fields)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Warn(msg, fields...)
}

func Fatal(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	msg, fields = maskLogPayload(msg, fields)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Fatal(msg, fields...)
}

type Inline struct {
	fields []zapcore.Field
}

// ########################################### LOG METHOD WITH INLINE##################################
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
	msg, fields = maskLogPayload(msg, fields)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Info(msg, fields...)
}

func (i *Inline) Debug(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	fields = append(fields, i.fields...)
	msg, fields = maskLogPayload(msg, fields)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Debug(msg, fields...)
}

func (i *Inline) Error(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	fields = append(fields, i.fields...)
	msg, fields = maskLogPayload(msg, fields)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Error(msg, fields...)
}

func (i *Inline) Trace(reqCtx *RequestContext, values ...interface{}) {
	if strings.ToUpper(common.GetLogLevel()) == constants.TRACE && zap.L().Level() == -1 {
		msg, fields := getZapFieldsWithMsg(reqCtx, values...)
		fields = append(fields, i.fields...)
		msg, fields = maskLogPayload(msg, fields)
		fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
		log.Debug(msg, fields...)
	}
}

func (i *Inline) Warn(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	fields = append(fields, i.fields...)
	msg, fields = maskLogPayload(msg, fields)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Warn(msg, fields...)
}

func (i *Inline) Fatal(reqCtx *RequestContext, values ...interface{}) {
	msg, fields := getZapFieldsWithMsg(reqCtx, values...)
	fields = append(fields, i.fields...)
	msg, fields = maskLogPayload(msg, fields)
	fields = append(fields, zap.String(messageIdentifierAlias, common.GetUUID()))
	log.Fatal(msg, fields...)
}

// ########################################### UTILS##################################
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

	return msg, reqCtx.fields
}
