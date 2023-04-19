package logCollection

// Log Mapper Collection
type LogMapper struct {
	ID               string  `json:"_id" bson:"_id"`
	Mapping          Mapping `json:"mapping" bson:"mapping"`
	EventStatusCodes []kv    `json:"event-statusCodes,omitempty" bson:"event-statusCodes"`
}

type Mapping struct {
	Datetime          string `json:"date-time,omitempty" bson:"date-time"`
	TimeZone          string `json:"time-zone,omitempty" bson:"time-zone"`
	AppName           string `json:"app-name,omitempty" bson:"app-name"`
	RequestIdentifier string `json:"request-identifier,omitempty" bson:"request-identifier"`
	MessageIdentifier string `json:"message-identifier,omitempty" bson:"message-identifier"`
	TrackingId        string `json:"tracking-id,omitempty" bson:"tracking-id"`
	CountryCode       string `json:"country-code,omitempty" bson:"country-code"`
	Hostname          string `json:"hostname,omitempty" bson:"hostname"`
	EventName         string `json:"event-name,omitempty" bson:"event-name"`
	EventHeader       string `json:"event-header,omitempty" bson:"event-header"`
	Message           string `json:"message,omitempty" bson:"message"`
	EventStatus       string `json:"event-status,omitempty" bson:"event-status"`
	ProcessingStatus  string `json:"processing-status,omitempty" bson:"processing-status"`
	RequestStatus     string `json:"request-status,omitempty" bson:"request-status"`
	Level             string `json:"level,omitempty" bson:"level"`
	ExceptionCode     string `json:"exception-code,omitempty" bson:"exception-code"`
	Error             string `json:"error,omitempty" bson:"error"`
	Namespace         string `json:"namespace,omitempty" bson:"namespace"`
}

type kv struct {
	Status string `json:"status,omitempty" bson:"status"`
	Code   string `json:"code,omitempty" bson:"code"`
}

// Offered Fields constants
const (
	Datetime          string = "date-time"
	TimeZone          string = "time-zone"
	AppName           string = "app-name"
	RequestIdentifier string = "request-identifier"
	MessageIdentifier string = "message-identifier"
	TrackingId        string = "tracking-id"
	CountryCode       string = "country-code"
	Hostname          string = "hostname"
	EventName         string = "event-name"
	EventHeader       string = "event-header"
	Message           string = "message"
	EventStatus       string = "event-status"

	RequestStatus    string = "request-status"
	ProcessingStatus string = "processing-status"
	Level            string = "level"
	ExceptionCode    string = "exception-code"
	Error            string = "error"
	//extra
	Namespace string = "namespace"
	JobId     string = "job-id"

	// Status
	Received  string = "Received"
	Initiated string = "Initiated"
	InProcess string = "InProcess"
	Completed string = "Completed"
	Success   string = "Success"
	Failed    string = "Failed"
	Cancelled string = "Cancelled"
	Rejected  string = "Rejected"
)
