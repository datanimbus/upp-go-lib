package common

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func Getenv(envVariableName string, defaultValue string) string {
	if value := os.Getenv(envVariableName); value == "" {
		return defaultValue
	} else {
		return value
	}
}

func GetIntEnv(envVariableName string, defaultValue string) int {
	if val, err := strconv.Atoi(Getenv(envVariableName, defaultValue)); err != nil {
		log.Error(" Error while reading env Error: ", err)
		return 0
	} else {
		return val
	}
}

func GetBoolEnv(envVariableName string, defaultValue bool) bool {
	if val, err := strconv.ParseBool(os.Getenv(envVariableName)); err != nil {
		log.Error(" Error while reading env Error: ", err)
		return defaultValue
	} else {
		return val
	}
}

func GetHostname() string {
	return Getenv("HOSTNAME", "")
}

func GetHTTP_TIMEOUT() int64 {
	value := Getenv("HTTP_TIMEOUT", "5")
	if val, err := strconv.Atoi(value); err == nil {
		return int64(val)
	}
	return 5
}

func GetLogLevel() string {
	return Getenv("LOG_LEVEL", "INFO")
}

func GetMongoConnectionString() string {
	return Getenv("MONGO_URL", "mongodb://localhost:27017")
}

func GetMongoDBName() string {
	return Getenv("MONGO_DB_NAME", "xcro6-db")
}

func GetNameSpace() string {
	return Getenv("XCRO_NS", "appveen")
}

func GetUUID() string {
	return uuid.New().String()
}

func ObjectIDToString(id primitive.ObjectID) string {
	return strings.Split(id.String(), "\"")[1]
}

func StringToObjectID(id string) primitive.ObjectID {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		log.Error("StringToObjectID Conversion Error : ", err)
	}
	return objID
}

func ToString(data interface{}) string {
	return fmt.Sprintf("%v", data)
}

func CopyBson(data bson.M) bson.M {
	newBson := bson.M{}
	bsonBytes, _ := bson.Marshal(data)
	err := bson.Unmarshal(bsonBytes, newBson)
	if err != nil {
		return newBson
	}
	return newBson
}

func MatchDates(d1 time.Time, d2 time.Time) bool {
	if d1.Year() == d2.Year() && d1.Month() == d2.Month() && d1.Day() == d2.Day() {
		return true
	}
	return false
}

func UpdateDataToMap(data interface{}, key string, value interface{}) interface{} {
	x := data.(map[string]interface{})
	for k := range x {
		if k == key {
			x[k] = value
		}
	}
	return x
}
