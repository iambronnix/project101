package update

import (
	"backend/internal/common"
	"database/sql"
)

type User struct{
	UserName,
	UserHash string
}


func (usr User)UpdatetUser()(error,sql.Result){
    mydb,error := common.Config()
    if error != nil{
    return error,nil
    }
    defer mydb.Close()
    cipherText := common.HashFunction(usr.UserName,usr.UserHash)
	query, prepErr := mydb.Prepare("UPDATE users SET UserHash=$1 WHERE UserName=$2")
	 if prepErr != nil{
			return prepErr,nil
		}

		result, queryErr := query.Exec(cipherText,usr.UserName)
		if queryErr!= nil{
			return queryErr,nil
		}

		return nil,result
	
}