package auditer

import (
	"context"
	"log"
	"reflect"
	"strings"
	"time"

	"gorm.io/gorm"
)

// global callback funcs

func RegisterAllGlobalCallbacks(db *gorm.DB) {
	RegisterGlobalCreateCallback(db)
	RegisterGlobalUpdateCallback(db)
	RegisterGlobalDeleteCallback(db)
}

func createAuditer(db *gorm.DB) {
	zlog.Debugln("CREATE-AUDITER")
	if IsPreChecksFailed(db) {
		zlog.Errorln("[AUDITER] => pre-checks failed in after-create callback")
		return
	}

	table := GetTable(db)

	changes := GetChanges(db)

	audits := PrepareAuditsData(changes, INSERT_DML, 0, table, nil)

	zlog.Debugln("audits : ", audits)

	if pushToAuditLogMS {
		AsyncPushAuditLogs(audits)
	}
}

func RegisterGlobalCreateCallback(db *gorm.DB) {
	if db == nil {
		return
	}

	db.Callback().Create().After("gorm:create").Register("auditer:globalCreateCallBack", createAuditer)
}

func updateAuditer(db *gorm.DB) {
	zlog.Debugln("UPDATE-AUDITER")
	if IsPreChecksFailed(db) {
		log.Println("[AUDITER] => pre-checks failed in after-update callback")
		return
	}

	table := GetTable(db)

	changes := GetChangesForUpdate(db)

	if len(changes) == 0 {
		return
	}

	audits := PrepareAuditsData(changes, UPDATE_DML, 0, table, nil)

	zlog.Debugln("audits : ", audits)

	if pushToAuditLogMS {
		AsyncPushAuditLogs(audits)
	}
}

func RegisterGlobalUpdateCallback(db *gorm.DB) {
	if db == nil {
		return
	}

	db.Callback().Update().After("gorm:update").Register("auditer:globalUpdateCallBack", updateAuditer)
}

func deleteAuditer(db *gorm.DB) {
	zlog.Debugln("DELETE-AUDITER")
	if IsPreChecksFailed(db) {
		log.Println("[AUDITER] => pre-checks failed in before-delete callback")
		return
	}

	table := GetTable(db)

	changes := GetRecordsBeingDeleted(db)

	audits := PrepareAuditsData(changes, DELETE_DML, 0, table, nil)

	zlog.Debugln("audits : ", audits)

	if pushToAuditLogMS {
		AsyncPushAuditLogs(audits)
	}
}

func RegisterGlobalDeleteCallback(db *gorm.DB) {
	if db == nil {
		return
	}

	db.Callback().Delete().Before("gorm:delete").Register("auditer:globalDeleteCallBack", deleteAuditer)
}

// txn callback funcs
func (Txn *Txn) RegisterAllCallbacks() {
	Txn.RegisterCreateCallback()
	Txn.RegisterUpdateCallback()
	Txn.RegisterDeleteCallback()
	// Txn.RegisterRawBeforeCallback
	// Txn.RegisterRawAfterCallback
}

func (Txn *Txn) RegisterRawBeforeCallback() {
	tx := Txn.Tx
	if tx == nil {
		return
	}

	tx.Callback().Raw().Before("gorm:raw").Register("auditer:rawBeforeCallback", func(tx *gorm.DB) {
		zlog.Debugln("IN RAW BEFORE CALLBACK")
	})
}

func (Txn *Txn) RegisterRawAfterCallback() {
	tx := Txn.Tx
	if tx == nil {
		return
	}

	tx.Callback().Raw().After("gorm:raw").Register("auditer:rawAfterCallback", func(tx *gorm.DB) {
		zlog.Debugln("IN RAW AFTER CALLBACK ")
	})
}

func (Txn *Txn) RegisterCreateCallback() {
	tx := Txn.Tx
	if tx == nil {
		return
	}

	tx.Callback().Create().After("gorm:create").Register("auditer:createCallBack", func(tx *gorm.DB) {
		zlog.Debugln("IN TXN CreateCallback")
		if IsPreChecksFailed(tx) {
			zlog.Errorln("[AUDITER] => pre-checks failed in after-create callback")
			return
		}

		table := GetTable(tx)

		changes := GetChanges(tx)

		audits := PrepareAuditsData(changes, INSERT_DML, Txn.UserId, table, Txn.MetaData)

		PutAuditsInCtx(Txn.Context, audits)
	})
}

func (Txn *Txn) RegisterUpdateCallback() {
	tx := Txn.Tx
	if tx == nil {
		return
	}

	tx.Callback().Update().After("gorm:update").Register("auditer:updateCallBack", func(tx *gorm.DB) {
		if IsPreChecksFailed(tx) {
			zlog.Debugln("[AUDITER] => pre-checks failed in after-update callback")
			return
		}

		table := GetTable(tx)

		changes := GetChangesForUpdate(tx)

		if len(changes) == 0 {
			return
		}

		audits := PrepareAuditsData(changes, UPDATE_DML, Txn.UserId, table, Txn.MetaData)

		PutAuditsInCtx(Txn.Context, audits)
	})
}

func (Txn *Txn) RegisterDeleteCallback() {
	tx := Txn.Tx
	if tx == nil {
		return
	}

	tx.Callback().Delete().Before("gorm:delete").Register("auditer:deleteCallBack", func(tx *gorm.DB) {
		if IsPreChecksFailed(tx) {
			zlog.Errorln("[AUDITER] => pre-checks failed in before-delete callback")
			return
		}

		table := GetTable(tx)

		changes := GetRecordsBeingDeleted(tx)

		audits := PrepareAuditsData(changes, DELETE_DML, Txn.UserId, table, Txn.MetaData)

		PutAuditsInCtx(Txn.Context, audits)
	})
}

// Fetch funcs
func GetRecordsBeingDeleted(tx *gorm.DB) []map[string]interface{} {
	// Init New Tx
	tx1 := tx.Session(&gorm.Session{NewDB: true})

	// Construct Delete SQL
	constructDeleteSql(tx1)

	preparedSql := tx1.Statement.SQL.String()
	zlog.Debugln("prepared Delete SQL : ", preparedSql)
	vars := tx1.Statement.Vars
	zlog.Debugln("vars : ", vars)
	dSql := qDeleteToSelectAll(preparedSql)
	zlog.Debugln("converted Delete SQL : ", dSql)

	m := execSelectQuery(tx1, dSql, vars)

	return m
}

func execSelectQuery(tx *gorm.DB, query string, vars []interface{}) []map[string]interface{} {
	var results []map[string]interface{}

	err := tx.Raw(query, vars...).Find(&results).Error
	if err != nil {
		zlog.Errorln("err in execSelectQuery : ", err.Error())
	}

	return results
}

// check funcs
func IsPreChecksFailed(tx *gorm.DB) bool {
	if tx.Error != nil {
		zlog.Errorln("err not nil in tx. Err : ", tx.Error)
		return true
	}

	if tx.Statement == nil {
		zlog.Errorln("statement is nil")
		return true
	}

	if tx.DryRun {
		zlog.Errorln("dry running db")
		return true
	}

	return false
}

// helper funcs
func GetTable(tx *gorm.DB) string {
	return tx.Statement.Table
}

func PrepareAuditsData(changes []map[string]interface{}, event string, userId int, table string, metaData map[string]interface{}) []AuditLog {
	audits := []AuditLog{}

	for _, change := range changes {
		audit := AuditLog{
			Service: Service,
			RecordChanges: map[string]interface{}{
				table: change,
			},
			ResourceID: GetResourceID(change),
			Resource:   table,
			Event:      event,
			Record:     map[string]interface{}{},
			User: User{
				ID: userId,
			},
			Timestamp: time.Now(),
			MetaData:  metaData,
		}

		audits = append(audits, audit)
	}

	return audits
}

func GetResourceID(change map[string]interface{}) int {
	for _, idKey := range IdKeys {
		switch id := change[idKey].(type) {
		case uint:
			return int(id)
		case uint32:
			return int(id)
		case uint64:
			return int(id)
		case int:
			return id
		case int32:
			return int(id)
		case int64:
			return int(id)
		default:
		}
	}
	return 0
}

func GetIdsForDelete(tx *gorm.DB) []map[string]interface{} {
	var changes []map[string]interface{}

	vars := tx.Statement.Vars

	for _, v := range vars {
		switch v.(type) {
		case int, uint64:
			changes = append(changes, map[string]interface{}{"ID": v})
		default:
		}
	}

	return changes
}

func GetChanges(tx *gorm.DB) []map[string]interface{} {
	var changes []map[string]interface{}

	value := tx.Statement.ReflectValue
	zlog.Debugln("value : ", value)

	switch value.Kind() {
	case reflect.Struct:
		changes = append(changes, handleStruct(value))
	case reflect.Slice:
		changes = append(changes, handleSlice(value)...)
	}

	return changes
}

func GetChangesForUpdate(tx *gorm.DB) []map[string]interface{} {
	var changes []map[string]interface{}

	value := tx.Statement.ReflectValue

	switch value.Kind() {
	case reflect.Struct:
		changes = append(changes, handleStruct(value))
	case reflect.Slice:
		changes = append(changes, handleSlice(value)...)
	default:
		if !useQueryConversionLogic {
			return changes
		}
		changes, _ = TryToGetRecordsUpdated(tx)
	}

	return changes
}

func TryToGetRecordsUpdated(tx *gorm.DB) ([]map[string]interface{}, error) {
	// Init New Tx
	tx1 := tx.Session(&gorm.Session{NewDB: true})

	updateSql := tx1.Statement.SQL.String()
	zlog.Debugln("prepared Update SQL : ", updateSql)
	vars := tx1.Statement.Vars
	zlog.Debugln("vars : ", vars)
	updateSql = replacePlaceHolderWithVars(updateSql, "?", vars)
	zlog.Debugln("var added Delete SQL : ", updateSql)
	selectSql, err := qUpdateToSelectAll(updateSql)
	if err != nil {
		zlog.Debugln("Error in qUpdateToSelectAll : ", err.Error())
		return nil, err
	}
	zlog.Debugln("converted UpdateSQL to SelectSQL : ", selectSql)

	m := execSelectQuery(tx1, selectSql, nil)

	return m, nil
}

func GetDbAction(tx *gorm.DB) string {
	sql := tx.Statement.SQL.String()

	if strings.Contains(sql, INSERT_DML) {
		return INSERT_DML
	} else if strings.Contains(sql, UPDATE_DML) {
		return UPDATE_DML
	} else if strings.Contains(sql, DELETE_DML) {
		return DELETE_DML
	}

	return "UNKNOWN"
}

func handleStruct(value reflect.Value) map[string]interface{} {
	objMap := map[string]interface{}{}
	for i := 0; i < value.NumField(); i++ {
		field := value.Type().Field(i).Name
		fieldValue := value.Field(i).Interface()
		objMap[field] = fieldValue
	}
	return objMap
}

func handleSlice(value reflect.Value) []map[string]interface{} {
	result := []map[string]interface{}{}
	for i := 0; i < value.Len(); i++ {
		result = append(result, handleStruct(value.Index(i)))
	}
	return result
}

// Get & Put Audits in ctx funcs
func PutAuditsInCtx(ctx *context.Context, audits []AuditLog) {
	if *ctx == nil {
		return
	}

	if ctxAudits, ok := (*ctx).Value(AUDITS).([]AuditLog); ok {
		audits = append(ctxAudits, audits...)
	}

	// save
	*ctx = context.WithValue(*ctx, AUDITS, audits)

	if !enableDebugLogs {
		return
	}

	zlog.Debugln("-------- audits ------- ")
	for _, change := range audits {
		zlog.Debugln(change)
	}
	zlog.Debugln("----------------------- ")
}

func GetAuditsFromCtx(ctx *context.Context) []AuditLog {
	audits := []AuditLog{}

	if *ctx == nil {
		return audits
	}

	if ctxAudits, ok := (*ctx).Value(AUDITS).([]AuditLog); ok {
		audits = append(audits, ctxAudits...)
	}

	return audits
}

// Push Audits funcs
func PushAuditLogs(audits []AuditLog) {
	for _, audit := range audits {
		if audit.ResourceID == 0 {
			continue
		}

		alcKafkaQueuer.PushAuditLog(audit, alcTopic)
	}
}

func AsyncPushAuditLogs(audits []AuditLog) {
	go PushAuditLogs(audits)
}

func PushAudits(ctx *context.Context) {
	audits := GetAuditsFromCtx(ctx)

	PushAuditLogs(audits)
}

func AsyncPushAudits(ctx *context.Context) {
	go PushAudits(ctx)
}
