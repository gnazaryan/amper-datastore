package controller

import (
	"amper-datastore/auth/authorization"
	"amper-datastore/common/structs"
	"amper-datastore/common/util"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
)

func KeyValueStoreController(userID *int64, w *http.ResponseWriter, r *http.Request) (result string) {
	pathSplit := strings.Split(r.URL.Path, "/")
	var resultStruct interface{}
	if len(pathSplit) > 2 {
		switch pathSplit[2] {
		case "put":
			resultStruct = put(userID, w, r)
		case "get":
			get(userID, w, r)
			return
		case "update":
			resultStruct = update(userID, w, r)
		case "delete":
			resultStruct = delete(userID, w, r)
		case "tumbnails":
			resultStruct = tumbnails(userID, w, r)
		default:
		}
		marshaled, _ := json.Marshal(resultStruct)
		result = string(marshaled)
	}
	return
}

func put(userID *int64, w *http.ResponseWriter, r *http.Request) (result structs.KeyValueStoreResult) {
	file, _, errF := r.FormFile("value")
	if errF != nil || file == nil {
		util.Loggify(errF)
		result.Success = false
		result.Error = "no blob file recevied through http post method 'chunk' parameter"
		return
	}
	defer file.Close()
	var buf bytes.Buffer
	io.Copy(&buf, file)
	value := buf.Bytes()
	key := r.FormValue("key")
	sizeString := r.FormValue("size")
	size, errS := strconv.ParseInt(sizeString, 10, 64)
	if errS != nil {
		util.Loggify(errS)
		result.Success = false
		result.Error = "size is a requiered parameter, make sure it is sent along form data"
		return
	}
	directory := r.FormValue("directory")
	userIdString := r.FormValue("userId")
	userId, errUI := strconv.ParseInt(userIdString, 10, 64)
	if errUI != nil {
		util.Loggify(errUI)
		result.Success = false
		result.Error = "size is a requiered parameter, make sure it is sent along form data"
		return
	}
	success, rendition, errP := authorization.Put(userId, &key, &value, size, &directory)
	if errP == nil {
		result.Success = success
		result.Rendition = rendition
	} else {
		result.Success = false
		result.Error = errP.Error()
	}
	return
}

func get(userID *int64, w *http.ResponseWriter, r *http.Request) {
	var parameters struct {
		Key       *string
		Rendition bool
	}
	json.NewDecoder(r.Body).Decode(&parameters)
	file, errF := authorization.Get(userID, parameters.Key, parameters.Rendition)
	if errF == nil {
		io.Copy((*w), file)
	}
}

func update(userID *int64, w *http.ResponseWriter, r *http.Request) (result structs.KeyValueStoreResult) {
	file, _, errF := r.FormFile("value")
	if errF != nil || file == nil {
		util.Loggify(errF)
		result.Success = false
		result.Error = "no blob file recevied through http post method 'value' parameter"
		return
	}
	defer file.Close()
	var buf bytes.Buffer
	io.Copy(&buf, file)
	value := buf.Bytes()
	key := r.FormValue("key")
	directory := r.FormValue("directory")
	userIdString := r.FormValue("userId")
	userId, errUI := strconv.ParseInt(userIdString, 10, 64)
	if errUI != nil {
		util.Loggify(errUI)
		result.Success = false
		result.Error = "size is a requiered parameter, make sure it is sent along form data"
		return
	}
	success, rendition, errP := authorization.Update(userId, &key, &value, &directory)
	if errP == nil {
		result.Success = success
		result.Rendition = rendition
	} else {
		result.Success = false
		result.Error = errP.Error()
	}
	return
}

func delete(userID *int64, w *http.ResponseWriter, r *http.Request) (result structs.ThumbnailsResult) {
	var parameters struct {
		Key *string
	}
	json.NewDecoder(r.Body).Decode(&parameters)
	success, errT := authorization.Delete(userID, parameters.Key)
	if errT == nil {
		result.Success = success
	} else {
		result.Success = false
	}

	return result
}

func tumbnails(userID *int64, w *http.ResponseWriter, r *http.Request) (result structs.ThumbnailsResult) {
	var parameters struct {
		Ids []string
	}
	json.NewDecoder(r.Body).Decode(&parameters)
	thumbnails, errT := authorization.GetThumbnails(userID, parameters.Ids)
	if errT == nil {
		result.Success = true
		result.Data = thumbnails
	} else {
		result.Success = false
	}

	return result
}
