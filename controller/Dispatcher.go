package controller

import (
	"amper-datastore/common/structs"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// Dispatch comment
func Dispatch(w *http.ResponseWriter, r *http.Request) {
	result := "Welcome to Amper"
	if len(r.URL.Path) > 0 {

		success, userID := itercept(w, r)
		if !success {
			unAuthenticatedResult, _ := json.Marshal(structs.Result{
				Success:       false,
				Error:         "We prefere authenticated users",
				Authenticated: -1,
			})
			(*w).Write([]byte(unAuthenticatedResult))
			return
		}

		controllerName := strings.Split(r.URL.Path, "/")[1]
		switch controllerName {
		case "/":
		case "amper-datastore":
			result = AmperDatastoreController(&userID, w, r)
		case "key-value-store":
			result = KeyValueStoreController(&userID, w, r)
		default:
		}
	}
	if len(result) > 0 {
		(*w).Write([]byte(result))
	}
}

func itercept(w *http.ResponseWriter, r *http.Request) (success bool, userId int64) {
	userIdString := r.Header.Get("userId")
	if len(userIdString) > 0 {
		userId, errC := strconv.ParseInt(userIdString, 10, 64)
		if errC == nil {
			return true, userId
		}
	}
	return false, -1
}
