package delete

import (
	"database/sql"
	db "backend/internal/common"
)

func Delete()(error,sql.Result){
	mydb, err := db.Config()
	if err != nil{
		return err,nil
	}
	defer mydb.Close()
	statement := `
	DELETE FROM users`

	result, err := mydb.Exec(statement)
	if err !=nil{
		return err,nil
	}
	return nil,result
	
}
