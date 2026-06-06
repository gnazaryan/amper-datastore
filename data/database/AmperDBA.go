package database

import (
	databasecache "amper-datastore/cache/database"
	"amper-datastore/common/structs"
	"database/sql"
	"errors"
	"fmt"
	"log"
)

const editLastUpdateDate = "UPDATE amper.amper_sys SET state_update_date='%s' WHERE identifier=%d"

func EditLastUpdateTime(userID *int64, identifier *int64, dateTime string) (success bool, err error) {
	var pool *sql.DB = databasecache.Pool()
	query := fmt.Sprintf(editLastUpdateDate, dateTime, *identifier)
	_, errW := pool.Exec(query)
	if errW != nil {
		log.Print(errW.Error(), errW)
		return false, fmt.Errorf("unable to edit last update date of amper instance with specified parameters: identifier - %d", *identifier)
	}
	return true, nil
}

const getAmperInstanceQuery = "SELECT * FROM amper.amper_sys WHERE identifier=%d"

func GetInstance(identifier *int64, includeKey bool) (result *structs.Amper, err error) {
	var pool *sql.DB = databasecache.Pool()
	query := fmt.Sprintf(getAmperInstanceQuery, *identifier)
	rows, errQ := pool.Query(query)
	if errQ == nil {
		for rows.Next() {
			var amper structs.Amper
			rows.Scan(&amper.Id, &amper.Identifier, &amper.Name, &amper.Type, &amper.Address, &amper.Port, &amper.State, &amper.StateUpdateDate, &amper.Usage, &amper.Limit, &amper.Directory, &amper.Key)
			if !includeKey {
				amper.Key = nil
			}
			result = &amper
			break
		}
	} else {
		err = errors.New("unable to run query against database to get amper instances")
		log.Print(errQ.Error(), errQ)
	}
	rows.Close()
	return result, err
}

const getAmperInstancesQuery = "SELECT * FROM amper.amper_sys"

func GetInstances(userID *int64, Type *string, includeKey bool) (instances []structs.Amper, err error) {
	var pool *sql.DB = databasecache.Pool()
	var query = getAmperInstancesQuery
	if Type != nil {
		query = query + " WHERE type='" + *Type + "'"
	}

	rows, errQ := pool.Query(query)
	if errQ == nil {
		for rows.Next() {
			var amper structs.Amper
			rows.Scan(&amper.Id, &amper.Identifier, &amper.Name, &amper.Type, &amper.Address, &amper.Port, &amper.State, &amper.StateUpdateDate, &amper.Usage, &amper.Limit, &amper.Directory, &amper.Key)
			if !includeKey {
				amper.Key = nil
			}
			instances = append(instances, amper)
		}
	} else {
		err = errors.New("unable to run query against database to get amper instances")
		log.Print(errQ.Error(), errQ)
	}
	rows.Close()
	return instances, err
}
