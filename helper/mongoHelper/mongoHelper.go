package mongoHelper

import (
	ctx "context"
	"strconv"
	"strings"

	"bitbucket.org/appveen/upp-go-lib/utils/common"
	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/x/bsonx"
)

type MongoClient struct {
	database *mongo.Database
}

type MongoMetaData struct {
	Version string `json:"version"`
	Set     string `json:"set"`
}

type Counter struct {
	ID        string `json:"_id" bson:"_id"`
	Next      int32  `json:"next" bson:"next"`
	ExpiresAt string `json:"expiresAt" bson:"expiresAt"`
}

var globalMongoClient *mongo.Client
var GlobalTnxSection bool

func SetUpMongoConnection() {
	log.Info("Checking mongo startup configuration")
	if client, err := rawConnect(common.GetMongoConnectionString()); err != nil {
		log.Fatal("Failed to setup mongo connection", err)
	} else {
		globalMongoClient = client
	}
	getMongodbInfo()
	log.Info("Successfully connected to Mongo")
}

func getMongodbInfo() {
	mongoMetaData := MongoMetaData{}
	if err := globalMongoClient.Database("test").RunCommand(ctx.TODO(), bson.D{{Key: "buildInfo", Value: bsonx.Int32(1)}}).Decode(&mongoMetaData); err != nil {
		log.Info("Error while fetch buildInfo with message ", err)
	}
	if err := globalMongoClient.Database("admin").RunCommand(ctx.TODO(), bsonx.Doc{{Key: "replSetGetStatus", Value: bsonx.Int32(1)}}).Decode(&mongoMetaData); err != nil {
		log.Info("Error while fetch replSetGetStatus with message ", err)
	}
	version, _ := strconv.ParseFloat(strings.Split(mongoMetaData.Version, ".")[0], 10)
	if mongoMetaData.Set == "" {
		GlobalTnxSection = false
		log.Info("Mongo is started without replica set, MongoDB version:: ", version, ",and TRANSACTIONS DISABLED")
	} else if version >= float64(4.0) && mongoMetaData.Set != "" {
		GlobalTnxSection = true
		log.Info("Mongo is started with replica set:: ", mongoMetaData.Set, " MongoDB version:: ", version, ",and TRANSACTIONS ENABLED")
	} else {
		GlobalTnxSection = false
		log.Info("MongoDB is started with replica set:: ", mongoMetaData.Set, " MongoDB version:: ", version, ",and TRANSACTIONS DISABLED")
	}
}

func rawConnect(url string) (*mongo.Client, error) {
	if url == "" {
		log.Fatal("mongoDB URL not found")
	}
	log.Info("Connecting to mongo db with URL: ", url)
	return mongo.Connect(ctx.TODO(), options.Client().ApplyURI(url))
}

func UseMongoDb() *MongoClient {
	return &MongoClient{database: globalMongoClient.Database(common.GetMongoDBName())}
}

func (m *MongoClient) Insert(jobId string, collectionName string, data interface{}) (string, error) {
	c := m.database.Collection(collectionName)
	if result, err := c.InsertOne(ctx.TODO(), data); err != nil {
		log.Error("Insertion Error : ", err)
		return "", err
	} else {
		return result.InsertedID.(string), nil
	}
}

func (m *MongoClient) InsertMany(jobId string, collectionName string, data []interface{}) ([]interface{}, error) {
	c := m.database.Collection(collectionName)
	if result, err := c.InsertMany(ctx.TODO(), data); err != nil {
		log.Error("Insertion Error : ", err)
		return nil, err
	} else {
		return result.InsertedIDs, nil
	}
}

func (m *MongoClient) UpdateOne(jobID string, collectionName string, updateCriteria bson.M, updateData interface{}) (int64, error) {
	c := m.database.Collection(collectionName)
	if result, err := c.UpdateOne(ctx.TODO(), updateCriteria, updateData); err != nil {
		log.Error("Update Error : ", err)
		return 0, err
	} else {
		return result.ModifiedCount, nil
	}
}

func (m *MongoClient) Update(jobID string, collectionName string, updateCriteria bson.M, updateData interface{}, opt *options.UpdateOptions) (int64, error) {
	if result, err := m.updateRecords(jobID, collectionName, updateCriteria, updateData, opt); err != nil {
		log.Error("Update Error : ", err)
		return 0, err
	} else {
		return result.ModifiedCount, nil
	}
}

func (m *MongoClient) Remove(jobID string, collectionName string, updateCriteria bson.M, opt *options.DeleteOptions) (int64, error) {
	c := m.database.Collection(collectionName)
	if result, err := c.DeleteMany(ctx.TODO(), updateCriteria, opt); err != nil {
		log.Error("Remove Error : ", err)
		return 0, err
	} else {
		return result.DeletedCount, nil
	}
}

func (m *MongoClient) FindOneAndUpdate(jobID string, collectionName string, updateCriteria interface{}, updateData interface{}, opt *options.FindOneAndUpdateOptions) (*mongo.SingleResult, error) {
	c := m.database.Collection(collectionName)
	if result := c.FindOneAndUpdate(ctx.TODO(), updateCriteria, updateData, opt); result.Err() != nil {
		return nil, result.Err()
	} else {
		return result, nil
	}
}

func (m *MongoClient) updateRecords(jobID string, collectionName string, updateCriteria interface{}, updateData interface{}, opt *options.UpdateOptions) (*mongo.UpdateResult, error) {
	c := m.database.Collection(collectionName)
	if result, err := c.UpdateMany(ctx.TODO(), updateCriteria, updateData, opt); err != nil {
		return nil, err
	} else {
		return result, nil
	}
}

func (m *MongoClient) Query(jobID string, collectionName string, query interface{}, options *options.FindOptions) (*mongo.Cursor, error) {
	c := m.database.Collection(collectionName)
	if result, err := c.Find(ctx.TODO(), query, options); err != nil {
		log.Println("Error while query Error : ", err)
		return nil, err
	} else {
		return result, nil
	}
}

func (m *MongoClient) QueryWithSelect(jobID string, collectionName string, query interface{}, selectParm interface{}) (*mongo.Cursor, error) {
	return m.Query(jobID, collectionName, query, options.Find().SetProjection(selectParm))
}

func (m *MongoClient) QueryDistinct(jobID string, collectionName string, query interface{}, fieldName string) (interface{}, error) {
	c := m.database.Collection(collectionName)
	if result, err := c.Distinct(ctx.TODO(), fieldName, query); err != nil {
		log.Println("Query Error : ", err)
		return nil, err
	} else {
		return result, nil
	}
}

func (m *MongoClient) QueryOne(jobID string, collectionName string, query interface{}, options *options.FindOneOptions) (*mongo.SingleResult, error) {
	c := m.database.Collection(collectionName)
	if result := c.FindOne(ctx.TODO(), query, options); result.Err() != nil {
		if result.Err().Error() == "mongo: no documents in result" {
			return nil, result.Err()
		}
		log.Error(jobID, " Error while quering one record : ", result.Err())
		return nil, result.Err()
	} else {
		return result, nil
	}
}

func (m *MongoClient) Count(jobID string, collectionName string, filter interface{}) (int64, error) {
	c := m.database.Collection(collectionName)
	if count, err := c.CountDocuments(ctx.TODO(), filter); err != nil {
		log.Error(jobID, " Error while counting document", err)
		return -1, err
	} else {
		return count, nil
	}
}

func (m *MongoClient) Aggregate(jobID string, collectionName string, pipeline mongo.Pipeline, opts options.AggregateOptions) (*mongo.Cursor, error) {
	c := m.database.Collection(collectionName)
	if result, err := c.Aggregate(ctx.TODO(), pipeline, &opts); err != nil {
		log.Error(jobID, " Aggregation Error : ", err)
		return nil, err
	} else {
		return result, nil
	}
}

func (m *MongoClient) IDGeneratorFromCounterWithPrefix(jobID string, counterId string, prefix string) (string, error) {
	c := m.database.Collection("counters")
	filter := bson.M{"_id": counterId}
	update := bson.M{"$inc": bson.M{"next": 1}, "$set": bson.M{"expiresAt": "32535129600000"}}
	opt := options.FindOneAndUpdateOptions{}
	opt.SetUpsert(true)
	opt.SetReturnDocument(options.After)
	if result := c.FindOneAndUpdate(ctx.TODO(), filter, update, &opt); result.Err() != nil {
		log.Error(jobID, " Error while generating ID, ", result.Err())
		return "", result.Err()
	} else {
		doc := Counter{}
		if err := result.Decode(&doc); err != nil {
			log.Error(jobID, " Error while generating ID, ", err)
			return "", err
		}
		count := strconv.FormatInt(int64(doc.Next), 10)
		if prefix == "" {
			prefix = "XCRO"
		}
		return prefix + count, nil
	}
}
