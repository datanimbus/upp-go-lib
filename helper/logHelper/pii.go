package logHelper

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"bitbucket.org/appveen/upp-go-lib/v2/helper/mongoHelper"
	"bitbucket.org/appveen/upp-go-lib/v2/utils/common"
	"go.mongodb.org/mongo-driver/bson"
	"go.uber.org/zap/zapcore"
)

const (
	piiEnumCollection = "mdm.enums"
	piiEnumID         = "PII_Data"
)

type piiFieldConfig struct {
	Start       int
	End         int
	Mode        string
	ReplaceWith string
}

type piiPatternConfig struct {
	ID          string
	Regex       *regexp.Regexp
	TargetGroup int
	Start       int
	End         int
	Mode        string
	ReplaceWith string
	Priority    int
}

type piiEnumItem struct {
	Kind        string `bson:"kind"`
	FieldName   string `bson:"fieldName"`
	ID          string `bson:"id"`
	Pattern     string `bson:"pattern"`
	Flags       string `bson:"flags"`
	Key         string `bson:"key"`
	Start       int    `bson:"start"`
	End         int    `bson:"end"`
	Mode        string `bson:"mode"`
	ReplaceWith string `bson:"replaceWith"`
	Priority    int    `bson:"priority"`
	Enabled     *bool  `bson:"enabled"`
}

type piiEnumDocument struct {
	ID        string        `bson:"_id"`
	EnumItems []piiEnumItem `bson:"enumItems"`
}

var piiState = struct {
	enabled   bool
	fields    map[string]piiFieldConfig
	patterns  []piiPatternConfig
	safeKeys  map[string]struct{}
	loadError []string
}{
	fields:   map[string]piiFieldConfig{},
	patterns: []piiPatternConfig{},
	safeKeys: map[string]struct{}{},
}

// InitPIIMasking - eager-init entry point; safe to call once at startup before any goroutines spawn.
func InitPIIMasking() {
	loadPIIConfig()
}

func loadPIIConfig() {
	if common.Getenv("PII_LOG_MASK_ENABLED", "false") != "true" {
		setPIIState(false, map[string]piiFieldConfig{}, nil, map[string]struct{}{}, nil)
		return
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			setPIIState(true, map[string]piiFieldConfig{}, nil, map[string]struct{}{}, []string{"panic"})
			log.Warn(fmt.Sprintf("[pii-logger] init failed; continuing without masking: %v", recovered))
		}
	}()

	doc := piiEnumDocument{}
	result, err := mongoHelper.UseMongoDb().QueryOne(piiEnumCollection, bson.M{"_id": piiEnumID}, nil)
	if err != nil {
		setPIIState(true, map[string]piiFieldConfig{}, nil, map[string]struct{}{}, []string{err.Error()})
		log.Warn(fmt.Sprintf("[pii-logger] failed to read %s.%s: %v", piiEnumCollection, piiEnumID, err))
		return
	}
	if result == nil {
		setPIIState(true, map[string]piiFieldConfig{}, nil, map[string]struct{}{}, []string{"not found"})
		log.Warn(fmt.Sprintf("[pii-logger] %s.%s not found; masking dictionary empty", piiEnumCollection, piiEnumID))
		return
	}
	if err := result.Decode(&doc); err != nil {
		setPIIState(true, map[string]piiFieldConfig{}, nil, map[string]struct{}{}, []string{err.Error()})
		log.Warn(fmt.Sprintf("[pii-logger] failed to decode %s.%s: %v", piiEnumCollection, piiEnumID, err))
		return
	}

	nextFields := map[string]piiFieldConfig{}
	nextSafe := map[string]struct{}{}
	nextPatterns := []piiPatternConfig{}
	loadErrors := []string{}

	for _, item := range doc.EnumItems {
		switch item.Kind {
		case "field":
			if item.FieldName == "" {
				continue
			}
			nextFields[normalizePIIKey(item.FieldName)] = piiFieldConfig{
				Start:       item.Start,
				End:         item.End,
				Mode:        item.Mode,
				ReplaceWith: item.ReplaceWith,
			}
		case "pattern":
			if item.Enabled != nil && !*item.Enabled {
				continue
			}
			if item.Pattern == "" {
				continue
			}
			pattern, err := compilePIIPattern(item)
			if err != nil {
				id := item.ID
				if id == "" {
					id = "(unnamed)"
				}
				loadErrors = append(loadErrors, id+": "+err.Error())
				continue
			}
			nextPatterns = append(nextPatterns, pattern)
		case "allow":
			if item.Key != "" {
				nextSafe[normalizePIIKey(item.Key)] = struct{}{}
			}
		}
	}

	sort.Slice(nextPatterns, func(left, right int) bool {
		return nextPatterns[left].Priority < nextPatterns[right].Priority
	})

	setPIIState(true, nextFields, nextPatterns, nextSafe, loadErrors)
	log.Info(fmt.Sprintf("[pii-logger] dictionary loaded from %s.%s: %d fields, %d patterns, %d safe keys, errors: %d",
		piiEnumCollection, piiEnumID, len(nextFields), len(nextPatterns), len(nextSafe), len(loadErrors)))
}

func setPIIState(enabled bool, fields map[string]piiFieldConfig, patterns []piiPatternConfig, safeKeys map[string]struct{}, loadErrors []string) {
	piiState.enabled = enabled
	piiState.fields = fields
	piiState.patterns = patterns
	piiState.safeKeys = safeKeys
	piiState.loadError = loadErrors
}

func compilePIIPattern(item piiEnumItem) (piiPatternConfig, error) {
	expr := addGoRegexFlags(item.Pattern, item.Flags)
	targetGroup := 0

	if convertedExpr, ok := convertLookaroundPattern(item.Pattern); ok {
		expr = addGoRegexFlags(convertedExpr, item.Flags)
		targetGroup = 1
	}

	regex, err := regexp.Compile(expr)
	if err != nil {
		return piiPatternConfig{}, err
	}
	priority := item.Priority
	if priority == 0 {
		priority = 100
	}
	id := item.ID
	if id == "" {
		id = "(unnamed)"
	}
	return piiPatternConfig{
		ID:          id,
		Regex:       regex,
		TargetGroup: targetGroup,
		Start:       item.Start,
		End:         item.End,
		Mode:        item.Mode,
		ReplaceWith: item.ReplaceWith,
		Priority:    priority,
	}, nil
}

func addGoRegexFlags(pattern string, flags string) string {
	modes := ""
	for _, flag := range flags {
		switch flag {
		case 'i':
			if !strings.Contains(modes, "i") {
				modes += "i"
			}
		case 'm':
			if !strings.Contains(modes, "m") {
				modes += "m"
			}
		case 's':
			if !strings.Contains(modes, "s") {
				modes += "s"
			}
		}
	}
	if modes == "" {
		return pattern
	}
	return "(?" + modes + ")" + pattern
}

func convertLookaroundPattern(pattern string) (string, bool) {
	if !strings.HasPrefix(pattern, "(?<=") {
		return "", false
	}
	closeLookbehind := strings.Index(pattern, ")")
	if closeLookbehind < 0 {
		return "", false
	}

	prefix := pattern[len("(?<="):closeLookbehind]
	body := pattern[closeLookbehind+1:]
	suffix := ""

	if lookaheadIndex := strings.LastIndex(body, "(?="); lookaheadIndex >= 0 && strings.HasSuffix(body, ")") {
		suffix = body[lookaheadIndex+len("(?=") : len(body)-1]
		body = body[:lookaheadIndex]
	}

	if body == "" {
		return "", false
	}
	return prefix + "(" + body + ")" + suffix, true
}

func maskLogPayload(message string, fields []zapcore.Field) (string, []zapcore.Field) {
	if !piiState.enabled {
		return message, fields
	}
	return maskPIIString(message, ""), maskPIIFields(fields)
}

func maskPIIFields(fields []zapcore.Field) []zapcore.Field {
	maskedFields := make([]zapcore.Field, len(fields))
	copy(maskedFields, fields)

	for index := range maskedFields {
		switch maskedFields[index].Type {
		case zapcore.StringType:
			maskedFields[index].String = maskPIIString(maskedFields[index].String, maskedFields[index].Key)
		case zapcore.ErrorType:
			if err, ok := maskedFields[index].Interface.(error); ok && err != nil {
				maskedFields[index].Interface = errors.New(maskPIIString(err.Error(), maskedFields[index].Key))
			}
		}
	}

	return maskedFields
}

func maskPIIString(value string, fieldName string) string {
	if !piiState.enabled {
		return value
	}

	if fieldConfig, ok := getPIIField(fieldName); ok {
		return maskMatchedPIIValue(value, fieldConfig, fieldName)
	}

	return layer2MaskPIIString(value, fieldName)
}

func layer2MaskPIIString(value string, parentKey string) string {
	if !isLayer2Enabled(parentKey) {
		return value
	}

	if looksLikeJSON(value) {
		var parsed interface{}
		if err := json.Unmarshal([]byte(value), &parsed); err == nil {
			maskedValue := maskPIIValueRecursive(parsed, "", 0)
			if marshalled, err := json.Marshal(maskedValue); err == nil {
				return string(marshalled)
			}
		}
	}

	maskedValue := value
	for _, pattern := range piiState.patterns {
		maskedValue = pattern.mask(maskedValue)
	}
	return maskedValue
}

func (pattern piiPatternConfig) mask(value string) string {
	matches := pattern.Regex.FindAllStringSubmatchIndex(value, -1)
	if len(matches) == 0 {
		return value
	}

	var builder strings.Builder
	lastIndex := 0
	for _, match := range matches {
		targetStart, targetEnd := match[0], match[1]
		if pattern.TargetGroup > 0 {
			groupIndex := pattern.TargetGroup * 2
			if groupIndex+1 >= len(match) || match[groupIndex] < 0 || match[groupIndex+1] < 0 {
				continue
			}
			targetStart, targetEnd = match[groupIndex], match[groupIndex+1]
		}
		if targetStart < lastIndex {
			continue
		}
		builder.WriteString(value[lastIndex:targetStart])
		builder.WriteString(maskMatchedPIIValue(value[targetStart:targetEnd], piiFieldConfig{
			Start:       pattern.Start,
			End:         pattern.End,
			Mode:        pattern.Mode,
			ReplaceWith: pattern.ReplaceWith,
		}, pattern.ID))
		lastIndex = targetEnd
	}
	builder.WriteString(value[lastIndex:])
	return builder.String()
}

func maskPIIValueRecursive(value interface{}, parentKey string, depth int) interface{} {
	if depth > 8 || value == nil {
		return value
	}

	switch typedValue := value.(type) {
	case map[string]interface{}:
		masked := map[string]interface{}{}
		for key, nestedValue := range typedValue {
			if fieldConfig, ok := getPIIField(key); ok {
				masked[key] = maskPIIFieldValue(nestedValue, fieldConfig, key, depth+1)
			} else {
				masked[key] = maskPIIValueRecursive(nestedValue, key, depth+1)
			}
		}
		return masked
	case []interface{}:
		masked := make([]interface{}, len(typedValue))
		for index, nestedValue := range typedValue {
			masked[index] = maskPIIValueRecursive(nestedValue, parentKey, depth+1)
		}
		return masked
	case string:
		return layer2MaskPIIString(typedValue, parentKey)
	default:
		return typedValue
	}
}

func maskPIIFieldValue(value interface{}, fieldConfig piiFieldConfig, fieldName string, depth int) interface{} {
	if depth > 8 || value == nil {
		return value
	}

	switch typedValue := value.(type) {
	case string:
		return maskMatchedPIIValue(typedValue, fieldConfig, fieldName)
	case []interface{}:
		masked := make([]interface{}, len(typedValue))
		for index, nestedValue := range typedValue {
			masked[index] = maskPIIFieldValue(nestedValue, fieldConfig, fieldName, depth+1)
		}
		return masked
	case map[string]interface{}:
		masked := map[string]interface{}{}
		for key, nestedValue := range typedValue {
			masked[key] = maskPIIFieldValue(nestedValue, fieldConfig, fieldName, depth+1)
		}
		return masked
	default:
		return typedValue
	}
}

func maskMatchedPIIValue(value string, fieldConfig piiFieldConfig, fieldName string) string {
	if fieldConfig.ReplaceWith != "" {
		return fieldConfig.ReplaceWith
	}
	if fieldConfig.Mode == "email" || (fieldConfig.Mode == "" && isEmailField(fieldName)) {
		return maskPIIEmail(value, fieldConfig)
	}
	return applyPIIStartEndMask(value, fieldConfig)
}

func applyPIIStartEndMask(value string, fieldConfig piiFieldConfig) string {
	runes := []rune(value)
	keepStart := fieldConfig.Start
	keepEnd := fieldConfig.End
	if keepStart < 0 {
		keepStart = 0
	}
	if keepEnd < 0 {
		keepEnd = 0
	}
	if len(runes) <= keepStart+keepEnd {
		return value
	}
	return string(runes[:keepStart]) +
		strings.Repeat(maskCharacter(), len(runes)-keepStart-keepEnd) +
		string(runes[len(runes)-keepEnd:])
}

func maskPIIEmail(value string, fieldConfig piiFieldConfig) string {
	atIndex := strings.Index(value, "@")
	if atIndex < 0 {
		return applyPIIStartEndMask(value, fieldConfig)
	}
	return applyPIIStartEndMask(value[:atIndex], fieldConfig) + "@" + applyPIIStartEndMask(value[atIndex+1:], fieldConfig)
}

func looksLikeJSON(value string) bool {
	trimmed := strings.TrimLeft(value, " \t\r\n")
	if len(trimmed) < 2 {
		return false
	}
	return trimmed[0] == '{' || trimmed[0] == '['
}

func getPIIField(fieldName string) (piiFieldConfig, bool) {
	if fieldName == "" {
		return piiFieldConfig{}, false
	}
	field, ok := piiState.fields[normalizePIIKey(fieldName)]
	return field, ok
}

func isLayer2Enabled(parentKey string) bool {
	if !piiState.enabled {
		return false
	}
	if parentKey == "" {
		return true
	}
	_, safe := piiState.safeKeys[normalizePIIKey(parentKey)]
	return !safe
}

func isEmailField(fieldName string) bool {
	normalizedFieldName := normalizePIIKey(fieldName)
	return strings.Contains(normalizedFieldName, "email") || normalizedFieldName == "mailid" || normalizedFieldName == "mail"
}

func normalizePIIKey(key string) string {
	return strings.ToLower(strings.Join(strings.Fields(key), ""))
}

func maskCharacter() string {
	mask := common.Getenv("MASK_CHARACTER", "X")
	if mask == "" {
		return "X"
	}
	return mask
}
