package httpHelper

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"bitbucket.org/appveen/upp-go-lib/utils/common"
	"bitbucket.org/appveen/upp-go-lib/utils/constants"
	"github.com/go-resty/resty/v2"
	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
)

func createClient() *resty.Client {
	duration := time.Duration(common.GetHTTP_TIMEOUT())
	return resty.New().SetTimeout(time.Duration(duration * time.Minute))
}

func OK(response interface{}, w http.ResponseWriter) {
	data, _ := json.Marshal(response)
	w.Header().Set("Content-Type", "application/json")
	_, err := w.Write(data)
	if err != nil {
		log.Error("Error while sending response")
	}

}

func Error(w http.ResponseWriter, err error) {
	response := make(map[string]interface{})
	response["error"] = fmt.Sprintf("%s", err)
	data, _ := json.Marshal(response)
	w.Header().Set("Content-Type", "application/json")
	_, e := w.Write(data)
	if e != nil {
		log.Error("Error while sending response")
	}

}

func CustomError(w http.ResponseWriter, errCode string, description string) {
	response := make(map[string]interface{})
	response["errorCode"] = errCode
	response["description"] = description
	data, _ := json.Marshal(response)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_, e := w.Write(data)
	if e != nil {
		log.Error("Error while sending response")
	}
}

func PostAndForget(jobID string, url string, queryParams map[string]string, headers map[string]string, body interface{}) error {
	request := createRequest(jobID, queryParams, headers, body)
	_, err := request.Post(url)
	return err
}

func Put(jobID string, url string, queryParams map[string]string, headers map[string]string, body interface{}, response interface{}) error {
	request := createRequest(jobID, queryParams, headers, body)
	resp, err := request.Put(url)
	return processResponse(jobID, url, resp, err, response)
}
func Post(jobID string, url string, queryParams map[string]string, headers map[string]string, body interface{}, response interface{}) error {
	request := createRequest(jobID, queryParams, headers, body)
	resp, err := request.Post(url)
	return processResponse(jobID, url, resp, err, response)
}

func Get(jobID string, url string, queryParams map[string]string, headers map[string]string, response interface{}) error {
	log.Debug(jobID, "[Get] ", url, ", queryParams: ", queryParams, ", headers: ", headers)
	request := createRequest(jobID, queryParams, headers, nil)
	resp, err := request.Get(url)
	return processResponse(jobID, url, resp, err, &response)
}

func createRequest(jobID string, queryParams map[string]string, headers map[string]string, body interface{}) *resty.Request {
	request := createClient().R()
	request.SetHeader("Accept", "application/json")
	request.SetHeader("Content-Type", "application/json")
	request.SetQueryParams(queryParams)
	for key, value := range headers {
		request.SetHeader(key, value)
	}
	if body != nil {
		request.SetBody(body)
	}
	return request
}

func processResponse(jobID string, url string, resp *resty.Response, err error, response interface{}) error {
	if err != nil {
		log.Info(jobID, " Error while calling http url:"+url+"  Error: ", err)
		return err
	}

	rawResp := resp.RawResponse
	if rawResp.StatusCode != constants.SUCCESS_CODE && rawResp.StatusCode != constants.ACCEPTED_CODE {
		log.Error(jobID, " Error while calling http url "+url+"  Response code :", rawResp.StatusCode)
		return errors.New("Error with response code " + fmt.Sprintf("%v", rawResp.StatusCode))
	}
	if response == nil {
		return nil
	}
	err = json.Unmarshal(resp.Body(), response)
	if err != nil {
		log.Info(jobID, " Error while calling http url "+url+"   ", err)
		return err
	}
	return err
}

func ReadRequest(jobID string, httpReq *http.Request) (bson.M, error) {
	request := bson.M{}
	err := json.NewDecoder(httpReq.Body).Decode(&request)
	if err != nil {
		log.Error(jobID, " Request Error : ", err)
	}
	return request, err
}
