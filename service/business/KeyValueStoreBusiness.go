package business

import (
	"amper-datastore/cache/business"
	"amper-datastore/common/structs"
	"amper-datastore/common/util"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

func GetRootDirectory(userId *int64) (result *string, err error) {
	instance := business.GetAmperInstance(*business.AmperId())
	rootDriveDirectory := instance.Directory
	if rootDriveDirectory == nil || len(*rootDriveDirectory) < 1 {
		return result, fmt.Errorf("empty directory found, amper instance %d is not configured for a directory", *business.AmperId())
	}
	result = util.PointerString(filepath.Join(*rootDriveDirectory, strconv.FormatInt(*userId, 10)))
	errUD := os.MkdirAll(*result, os.ModePerm)
	if errUD != nil && !errors.Is(err, os.ErrExist) {
		util.Loggify(errUD)
		return result, fmt.Errorf("not able to locate the user's active directory in drive '%s', please contect the support", *result)
	}
	return result, nil
}

func Update(userId int64, key *string, value *[]byte, directory *string) (result bool, resultRendition *structs.Rendition, err error) {
	fileKey, errK := structs.ParseId(key)
	if errK != nil {
		util.Loggify(errK)
		return false, nil, fmt.Errorf("update failed, not able to parse the file key: %s", *key)
	}
	rootDirectory, errRD := GetRootDirectory(&fileKey.UserId)
	if errRD != nil {
		util.Loggify(errRD)
		return false, nil, fmt.Errorf("update failed, amper instance %d has no configuration for directory", *business.AmperId())
	}
	fileDirectory := filepath.Join(*rootDirectory, strconv.Itoa(fileKey.Year), strconv.Itoa(fileKey.Month), strconv.Itoa(fileKey.Day), *fileKey.UUID)
	errRA := os.RemoveAll(fileDirectory)
	if errRA != nil {
		util.Loggify(errRA)
		return false, nil, fmt.Errorf("update failed, not able to remove existing files with path: %s", fileDirectory)
	}
	errMA := os.MkdirAll(fileDirectory, os.ModePerm)
	if errMA != nil {
		util.Loggify(errMA)
		return false, nil, fmt.Errorf("update failed, not able to create directories with path: %s", fileDirectory)
	}
	filePath := filepath.Join(fileDirectory, "file")
	file, errF := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if errF != nil {
		util.Loggify(errF)
		return false, nil, fmt.Errorf("update failed, not able to append the data to a file, contact the support")
	}

	number, errWrF := file.Write(*value)
	if errWrF != nil || number != len(*value) {
		file.Close()
		util.Loggify(errF)
		errProg := os.RemoveAll(fileDirectory)
		if errProg != nil {
			util.Loggify(errProg)
			return false, nil, fmt.Errorf("update failed, not able to write the file removing it, contact the support")
		}
		return false, nil, fmt.Errorf("update failed,not able to append the data to a file, contact the support")
	}
	thumbnail, rendition, processing, viewable, fileType, renditionType := ProcessRendition(&filePath, &fileDirectory, false, key, directory)
	resultRendition = &structs.Rendition{
		Thumbnail:     thumbnail,
		Rendition:     rendition,
		Processing:    processing,
		Viewable:      viewable,
		FileType:      fileType,
		RenditionType: renditionType,
	}
	return true, resultRendition, nil
}

func Put(userId int64, key *string, value *[]byte, size int64, directory *string) (result bool, resultRendition *structs.Rendition, err error) {
	fileKey, errK := structs.ParseId(key)
	if errK != nil {
		util.Loggify(errK)
		return false, nil, fmt.Errorf("not able to parse the file key: %s", *key)
	}
	rootDirectory, errRD := GetRootDirectory(&fileKey.UserId)
	if errRD != nil {
		util.Loggify(errRD)
		return false, nil, fmt.Errorf("amper instance %d has no configuration for directory", *business.AmperId())
	}

	fileDirectory := filepath.Join(*rootDirectory, strconv.Itoa(fileKey.Year), strconv.Itoa(fileKey.Month), strconv.Itoa(fileKey.Day), *fileKey.UUID)
	errMA := os.MkdirAll(fileDirectory, os.ModePerm)
	if errMA != nil {
		util.Loggify(errMA)
		return false, nil, fmt.Errorf("not able to create directories with path: %s", fileDirectory)
	}
	//First name the file 'progress' to later have a reference on
	//unfinished files, once the file writing is complete rename it to 'file'
	filePath := filepath.Join(fileDirectory, "progress")
	file, errF := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if errF != nil {
		util.Loggify(errF)
		return false, nil, fmt.Errorf("not able to append the data to a file, contact the support")
	}

	fileInfo, errStat := file.Stat()
	if errStat != nil {
		file.Close()
		util.Loggify(errStat)
		return false, nil, fmt.Errorf("not able to gather stats for the file, contact the support")
	}
	if fileInfo.Size() >= int64(size) {
		file.Close()
		errProg := os.RemoveAll(fileDirectory)
		if errProg != nil {
			util.Loggify(errProg)
			return false, nil, fmt.Errorf("not able to finalize the file, contact the support")
		}
		return false, nil, fmt.Errorf("try uploading file '%s' again, this time it failed", *key)
	}

	number, errWrF := file.Write(*value)
	if errWrF != nil || number != len(*value) {
		file.Close()
		util.Loggify(errF)
		errProg := os.RemoveAll(fileDirectory)
		if errProg != nil {
			util.Loggify(errProg)
			return false, nil, fmt.Errorf("not able to write the file removing it, contact the support")
		}
		return false, nil, fmt.Errorf("not able to append the data to a file, contact the support")
	}

	fileInfo, errStat = file.Stat()
	if errStat != nil {
		file.Close()
		util.Loggify(errStat)
		errProg := os.RemoveAll(fileDirectory)
		if errProg != nil {
			util.Loggify(errProg)
			return false, nil, fmt.Errorf("not able to retrieve the file stat removing it, contact the support")
		}
		return false, nil, fmt.Errorf("not able to gather stats for the file, contact the support")
	}

	if size == fileInfo.Size() {
		fianlPath := filepath.Join(fileDirectory, "file")
		errRen := os.Rename(filePath, fianlPath)
		if errRen != nil {
			util.Loggify(errRen)
			return false, nil, fmt.Errorf("not able to upversion the file, contact the support")
		}
		thumbnail, rendition, processing, viewable, fileType, renditionType := ProcessRendition(&fianlPath, &fileDirectory, false, key, directory)
		resultRendition = &structs.Rendition{
			Thumbnail:     thumbnail,
			Rendition:     rendition,
			Processing:    processing,
			Viewable:      viewable,
			FileType:      fileType,
			RenditionType: renditionType,
		}
	}
	return true, resultRendition, nil
}

func Get(userId *int64, key *string, rendition bool) (result *os.File, err error) {
	fileKey, errK := structs.ParseId(key)
	if errK != nil {
		util.Loggify(errK)
		return nil, fmt.Errorf("failed to get file, not able to parse the file key: %s", *key)
	}
	rootDirectory, errRD := GetRootDirectory(&fileKey.UserId)
	if errRD != nil {
		util.Loggify(errRD)
		return nil, fmt.Errorf("failed to get file, amper instance %d has no configuration for directory", *business.AmperId())
	}
	fileDirectory := filepath.Join(*rootDirectory, strconv.Itoa(fileKey.Year), strconv.Itoa(fileKey.Month), strconv.Itoa(fileKey.Day), *fileKey.UUID)
	fileName := "file"
	if rendition {
		fileName = "rendition"
	}
	file, errF := os.Open(filepath.Join(fileDirectory, fileName))
	if errF != nil {
		util.Loggify(errF)
		err = fmt.Errorf("failed to get file, the file you are try to download does not exist")
		return nil, err
	}
	return file, nil
}

func UpdateRemoteMetadata(id *string, directory *string, Thumbnail bool, Rendition bool, RenditionType *string, Viewable bool, Processing bool) {
	fileKey, errK := structs.ParseId(id)
	if errK != nil {
		util.Loggify(errK)
	}
	sourceInstance := business.GetAmperInstance(fileKey.SourceInstanceId)
	instance := business.GetAmperInstance(*business.AmperId())
	sessionId := GenerateSessionId(instance.Identifier, instance.Key, util.PointerString("app"))
	DedicatedCallWithRetry(util.PointerInt64(1), &sessionId, map[string]string{
		"amperInstance": "files-v1/updateMetadata",
	}, map[string]interface{}{
		"id":            *id,
		"directory":     *directory,
		"Thumbnail":     Thumbnail,
		"Rendition":     Rendition,
		"RenditionType": *RenditionType,
		"Viewable":      Viewable,
		"Processing":    Processing,
	}, sourceInstance)
}

func Delete(userId *int64, key *string) (result bool, err error) {
	fileKey, errK := structs.ParseId(key)
	if errK != nil {
		util.Loggify(errK)
		return false, fmt.Errorf("not able to parse the file key: %s", *key)
	}
	rootDirectory, errRD := GetRootDirectory(&fileKey.UserId)
	if errRD != nil {
		util.Loggify(errRD)
		return false, fmt.Errorf("amper instance %d has no configuration for directory", *business.AmperId())
	}

	fileDirectory := filepath.Join(*rootDirectory, strconv.Itoa(fileKey.Year), strconv.Itoa(fileKey.Month), strconv.Itoa(fileKey.Day), *fileKey.UUID)
	errR := os.RemoveAll(fileDirectory)
	if errR != nil {
		result = false
		util.Loggify(errR)
		return false, fmt.Errorf("not able to remove file directory %s", *key)
	}
	return true, nil
}

func GetThumbnails(userId *int64, Ids []string) (result map[string]*string, err error) {
	result = make(map[string]*string)
	for _, id := range Ids {
		fileKey, errK := structs.ParseId(&id)
		if errK != nil {
			util.Loggify(errK)
			continue
		}
		rootDirectory, errRD := GetRootDirectory(&fileKey.UserId)
		if errRD != nil {
			util.Loggify(errRD)
			continue
		}

		fileDirectory := filepath.Join(*rootDirectory, strconv.Itoa(fileKey.Year), strconv.Itoa(fileKey.Month), strconv.Itoa(fileKey.Day), *fileKey.UUID)
		bytes, errT := os.ReadFile(filepath.Join(fileDirectory, "thumbnail"))
		if errT != nil {
			util.Loggify(errT)
			continue
		}
		result[id] = util.PointerString(base64.StdEncoding.EncodeToString(bytes))
	}
	return result, nil
}
