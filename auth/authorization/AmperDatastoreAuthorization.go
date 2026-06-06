package authorization

import (
	"amper-datastore/common/argument"
	"amper-datastore/common/structs"
	"amper-datastore/service/business"
)

func FetchStatus(userID *int64, amper structs.Amper) (*structs.Amper, error) {
	err := argument.Validate(map[string]interface{}{"userID": userID, "directory": amper.Directory})
	if err != nil {
		return nil, err
	}
	info, err := business.FetchStatus(userID, amper)
	return info, err
}

func InvalidateCache(userID *int64, Name *string) (bool, error) {
	err := argument.Validate(map[string]interface{}{"userID": userID, "name": Name})
	if err != nil {
		return false, err
	}
	success, err := business.InvalidateCache(userID, Name)
	return success, err
}

func Authorize(userID *int64, InstanceId *int64, SessionId *string) (bool, error) {
	err := argument.Validate(map[string]interface{}{"userID": userID, "instanceId": InstanceId, "sessionId": SessionId})
	if err != nil {
		return false, err
	}
	success, err := business.Authorize(userID, InstanceId, SessionId)
	return success, err
}
