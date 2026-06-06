package business

import (
	"amper-datastore/common/structs"
	"amper-datastore/data/database"
	"amper-datastore/properties/application"
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"sync"
)

var lock = &sync.Mutex{}

var amperId *int64

func AmperId() *int64 {
	if amperId == nil {
		lock.Lock()
		defer lock.Unlock()
		if amperId == nil {
			config, errAP := application.Get()
			if errAP == nil {
				identifier := config.GetString("amper.id", "")
				if len(identifier) > 0 {
					identifierInt, errAI := strconv.ParseInt(identifier, 10, 64)
					if errAI == nil {
						amperId = &identifierInt
					} else {
						log.Print(fmt.Errorf("make sure the amper.id property is integer value in the application.properties file"))
					}
				} else {
					log.Print(fmt.Errorf("make sure the amper.id property is configured in the application.properties file"))
				}
			} else {
				log.Print(fmt.Errorf("make sure application.properties file exists in luncher directory"))
			}

		}
	}

	return amperId
}

var amperLoack = &sync.Mutex{}
var amperInstances map[int64]*structs.Amper = make(map[int64]*structs.Amper)

func GetAmperInstance(instanceId int64) *structs.Amper {
	if amperInstances[instanceId] == nil {
		amperLoack.Lock()
		defer amperLoack.Unlock()
		if amperInstances[instanceId] == nil {
			instance, errI := database.GetInstance(&instanceId, true)
			if errI == nil {
				amperInstances[instanceId] = instance
			} else {
				log.Print(fmt.Errorf("not able to query the amper instance from database with identifier: %d", instanceId))
			}
		}
	}
	return amperInstances[instanceId]
}

func InvalidateAmperCache() {
	if amperInstances != nil {
		amperLoack.Lock()
		defer amperLoack.Unlock()
		if amperInstances != nil {
			amperInstances = make(map[int64]*structs.Amper)
		}
	}
}

func SystemDirectory() string {
	ex, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	return filepath.Join(path.Dir(ex), "amper", "system")
}
