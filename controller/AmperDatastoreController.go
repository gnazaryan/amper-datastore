package controller

import (
	"amper-datastore/auth/authorization"
	"amper-datastore/common/structs"
	"encoding/json"
	"net/http"
	"strings"
)

// WidgetController is responsible for dispatching requests related to
// dashboard and underlying widgets managment functionalities
func AmperDatastoreController(userID *int64, w *http.ResponseWriter, r *http.Request) (result string) {
	pathSplit := strings.Split(r.URL.Path, "/")
	var resultStruct interface{}
	if len(pathSplit) > 2 {
		switch pathSplit[2] {
		case "status":
			resultStruct = fetchStatus(userID, w, r)
		case "invalidateCache":
			resultStruct = invalidateCache(userID, w, r)
		case "authorize":
			resultStruct = authorize(userID, w, r)
		default:
		}
		marshaled, _ := json.Marshal(resultStruct)
		result = string(marshaled)
	}
	return
}

func fetchStatus(userID *int64, w *http.ResponseWriter, r *http.Request) (result structs.AmperResult) {
	var amper structs.Amper
	json.NewDecoder(r.Body).Decode(&amper)
	amperResult, errAR := authorization.FetchStatus(userID, amper)
	if errAR == nil {
		result.Success = true
		result.Data = amperResult
	} else {
		result.Success = false
		result.Error = errAR.Error()
	}
	return result
}

func invalidateCache(userID *int64, w *http.ResponseWriter, r *http.Request) (result structs.Result) {
	var parameters struct {
		Name *string
	}
	json.NewDecoder(r.Body).Decode(&parameters)

	success, errIC := authorization.InvalidateCache(userID, parameters.Name)
	if errIC == nil {
		result.Success = success
	} else {
		result.Success = false
		result.Error = errIC.Error()
	}
	return result
}

func authorize(userID *int64, w *http.ResponseWriter, r *http.Request) (result structs.Result) {
	var parameters struct {
		InstanceId *int64
		SessionId  *string
	}
	json.NewDecoder(r.Body).Decode(&parameters)
	success, errIC := authorization.Authorize(userID, parameters.InstanceId, parameters.SessionId)
	if errIC == nil {
		result.Success = success
	} else {
		result.Success = false
		result.Error = errIC.Error()
	}
	return result
}
