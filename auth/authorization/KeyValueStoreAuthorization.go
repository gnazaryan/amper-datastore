package authorization

import (
	"amper-datastore/common/argument"
	"amper-datastore/common/structs"
	"amper-datastore/service/business"
	"os"
)

func Put(userId int64, key *string, value *[]byte, size int64, directory *string) (result bool, rendition *structs.Rendition, err error) {
	err = argument.Validate(map[string]interface{}{"userId": userId, "key": key, "value": value, "size": size, "directory": *directory})
	if err != nil {
		return false, nil, err
	}
	return business.Put(userId, key, value, size, directory)
}

func Get(userId *int64, key *string, rendition bool) (result *os.File, err error) {
	err = argument.Validate(map[string]interface{}{"userId": userId, "key": key})
	if err != nil {
		return nil, err
	}
	return business.Get(userId, key, rendition)
}

func Update(userId int64, key *string, value *[]byte, directory *string) (result bool, rendition *structs.Rendition, err error) {
	err = argument.Validate(map[string]interface{}{"userId": userId, "key": key, "value": value, "directory": *directory})
	if err != nil {
		return false, nil, err
	}
	return business.Update(userId, key, value, directory)
}

func Delete(userId *int64, Key *string) (result bool, err error) {
	err = argument.Validate(map[string]interface{}{"userId": userId, "Key": Key})
	if err != nil {
		return false, err
	}
	return business.Delete(userId, Key)
}

func GetThumbnails(userId *int64, Ids []string) (result map[string]*string, err error) {
	err = argument.Validate(map[string]interface{}{"userId": userId, "Ids": Ids})
	if err != nil {
		return nil, err
	}

	return business.GetThumbnails(userId, Ids)
}
