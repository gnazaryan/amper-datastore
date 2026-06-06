package business

import (
	"amper-datastore/cache/business"
	"amper-datastore/common/crypto"
	"amper-datastore/common/structs"
	"amper-datastore/common/util"
	"amper-datastore/common/util/ampstrings"
	"amper-datastore/common/util/arrays"
	"amper-datastore/common/util/datetime"
	"amper-datastore/data/database"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"
)

func init() {
	EditLastUpdateTime()
}

func EditLastUpdateTime() {
	time.AfterFunc(5*time.Minute, func() {
		database.EditLastUpdateTime(nil, business.AmperId(), datetime.GetDateTimeFormatted())
		EditLastUpdateTime()
	})
}

func FetchStatus(userID *int64, amper structs.Amper) (result *structs.Amper, err error) {
	result = &structs.Amper{}
	_, errS := os.Stat(*amper.Directory)
	if errS == nil {
		result.State = util.PointerInt(1)
	} else {
		result.State = util.PointerInt(0)
		err = fmt.Errorf("the suplied directory doesn't exist, try something different")
	}
	result.Type = util.PointerString("amperDatastoreInstance")
	result.Identifier = business.AmperId()
	return result, err
}

func InvalidateCache(userID *int64, Name *string) (success bool, err error) {
	switch *Name {
	case "amper":
		business.InvalidateAmperCache()
		success = true
	}
	return success, err
}

func Authorize(userID *int64, InstanceId *int64, SessionId *string) (bool, error) {
	return true, nil
}

// The function is designed to make a http request to the specified amper instance with a retry attempts
// !!!ATTENTION!!! The same copy of code is used inside the datastore repository, if this method is changed or fixed
// Consider making the changes or fixing the issues in the datastore repo too
func DedicatedCallWithRetry(userID *int64, sessionId *string, api map[string]string, parameters map[string]interface{}, instance *structs.Amper) (success bool, err error) {
	success = true
	for i := 0; i < retryAttempts; i++ {
		partialSuccess, retry, errD := DedicatedCall(userID, sessionId, api, parameters, instance)
		util.Loggify(errD)
		if partialSuccess || !retry {
			success = partialSuccess
			break
		}
		if i+1 == retryAttempts {
			success = false
		}
	}
	return success, err
}

// The function is designed to make a http request to the specified amper instance
// !!!ATTENTION!!! The same copy of code is used inside the datastore repository, if this method is changed or fixed
// Consider making the changes or fixing the issues in the datastore repo too
func DedicatedCall(userID *int64, sessionId *string, api map[string]string, parameters map[string]interface{}, instance *structs.Amper) (success bool, retry bool, err error) {
	parametersString, _ := json.Marshal(parameters)
	body := []byte(parametersString)

	url := fmt.Sprintf("http://%s:%s/%s", *instance.Address, *instance.Port, api[*instance.Type])
	r, errNR := http.NewRequest("POST", url, bytes.NewBuffer(body))
	retry = true
	if errNR == nil {
		r.Header.Add("userId", strconv.FormatInt(*userID, 10))
		if sessionId != nil {
			r.Header.Add("sessionId", *sessionId)
		}

		client := &http.Client{}
		res, errDo := client.Do(r)
		if errDo == nil {
			defer res.Body.Close()
			post := &structs.Result{}
			errD := json.NewDecoder(res.Body).Decode(post)
			if errD == nil {
				if post.Success {
					success = true
				} else {
					err = fmt.Errorf("node `%s` received failed internal responce with error: %s", url, post.Error)
					retry = false
				}
			} else {
				util.Loggify(errD)
				err = fmt.Errorf("node `%s` failed: not able to decode the response from the amper instance, try a different address or port", url)
			}
		} else {
			util.Loggify(errDo)
			err = fmt.Errorf("node `%s` failed: not able to reach the amper instance, try a different address or port", url)
		}
	} else {
		util.Loggify(errNR)
		err = fmt.Errorf("node `%s` failed: not able to reach the amper instance, please try again with different address and port or reach the support", url)
	}

	return success, retry, err
}

var retryAttempts int = 3

// The function is designed to make a federated http request across all nodes with a retry
// !!!ATTENTION!!! The same copy of code is used inside the datastore repository, if this method is changed or fixed
// Consider making the changes or fixing the issues in the datastore repo too
func FederatedCall(userID *int64, sessionId *string, api map[string]string, parameters map[string]interface{}, nodeTypes *[]string) (success bool, err error) {
	instances, errI := database.GetInstances(userID, nil, false)
	if errI != nil {
		util.Loggify(errI)
		return false, fmt.Errorf("not able to fetch instances for federated call")
	}
	success = true
	for i := 0; i < len(instances); i++ {
		if !arrays.ContainsS(*nodeTypes, *instances[i].Type) {
			continue
		}
		partialSuccess := true
		for l := 0; l < retryAttempts; l++ {
			dedicatedSuccess, retry, errI := DedicatedCall(userID, sessionId, api, parameters, &instances[i])
			util.Loggify(errI)
			if dedicatedSuccess || !retry {
				partialSuccess = dedicatedSuccess
				break
			}
			if l+1 == retryAttempts {
				partialSuccess = false
			}
		}
		if !partialSuccess {
			success = false
		}
	}

	return success, err
}

// The function is used to generate session id
// !!!ATTENTION!!! The same copy of code is used inside the datastore repository, if this method is changed or fixed
// Consider making the changes or fixing the issues in the datastore repo too
func GenerateSessionId(id *int64, passphrase *string, Type *string) string {
	result := fmt.Sprintf("%s%s%d", datetime.GetDateTimeFormatted(), ampstrings.SEPERATOR, *id)
	result = string(crypto.Encrypt([]byte(result), *passphrase))
	result = fmt.Sprintf("%s%s%d%s%s", result, ampstrings.SEPERATOR, *id, ampstrings.SEPERATOR, *Type)
	result = string(crypto.Encrypt([]byte(result), crypto.Passphrase))
	result = base64.StdEncoding.EncodeToString([]byte(result))
	return result
}
