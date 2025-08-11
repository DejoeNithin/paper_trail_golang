package auditer

import (
	"context"

	"gorm.io/gorm"
)

type Txn struct {
	Tx           *gorm.DB
	Context      *context.Context
	UserId       int
	MetaData     map[string]interface{}
	IsRollbacked bool
	IsCommitted  bool
}

func (Txn *Txn) SetUserId(id int) {
	Txn.UserId = id
}

func (Txn *Txn) AddMetaData(key string, value interface{}) {
	if IsTestEnv {
		return
	}

	Txn.MetaData[key] = value
}

func Begin() (*Txn, *gorm.DB) {
	if IsTestEnv {
		return &Txn{Tx: &gorm.DB{}}, &gorm.DB{}
	}
	ctx := context.Background()

	tx := TxnDB.Begin()

	Txn := Txn{
		Tx:       tx,
		Context:  &ctx,
		MetaData: make(map[string]interface{}),
	}

	Txn.RegisterAllCallbacks()

	return &Txn, tx
}

func (Txn *Txn) Rollback() error {
	if IsTestEnv {
		return nil
	}

	tx := Txn.Tx

	if tx == nil {
		return ErrTxNotSet
	}

	err := tx.Rollback().Error
	if err != nil {
		return err
	}

	Txn.IsRollbacked = true

	return nil
}

func (Txn *Txn) Commit() error {
	if IsTestEnv {
		return nil
	}

	tx := Txn.Tx

	if tx == nil {
		return ErrTxNotSet
	}

	err := tx.Commit().Error
	if err != nil {
		return err
	}

	Txn.IsCommitted = true

	if pushToAuditLogMS {
		AsyncPushAudits(Txn.Context)
	}

	// To Do : Improvment
	// if pushVersionInDB {
	// 	Log("PaperTrail not implemented")
	// }

	return nil
}

func (Txn *Txn) HandleTransaction() {
	if IsTestEnv {
		return
	}

	if r := recover(); r != nil {
		Txn.Rollback()
	} else if !Txn.IsCommitted && !Txn.IsRollbacked {
		zlog.Debugln("Inside HandleTransaction commit")
		Txn.Commit()
	}
}
