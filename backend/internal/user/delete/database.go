package delete

import (
	"database/sql"
	"backend/internal/common"
	
)

type User struct{
	UserName, 
	UserHash string
}


func (usr User)Delete()(error, sql.Result){
	mydb, error := common.Config()
	if error != nil{
		return error, nil
	}
	defer mydb.Close()

	//handle cryptographic flow
	cipherText := common.HashFunction(usr.UserName,usr.UserHash)	
	statement, err := mydb.Prepare("DELETE  FROM users WHERE userHash = $1")
	if err != nil{
		return err, nil
	}
     result , err := statement.Exec(cipherText)
	if err != nil{
		return err, nil
	}
	return nil, result
 
}

