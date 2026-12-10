package create

import (
	"database/sql"
	"log"
	"backend/internal/common"
	
)
type User struct{
	UserName,
	UserHash string
}

//inserts new user into the db
func (usr User)InsertUser()(error,sql.Result){
    mydb,error := common.Config()
    if error != nil{
    return error,nil
    }
    defer mydb.Close()
    //handle crypographic flow
    cipherText := common.HashFunction(usr.UserName,usr.UserHash)
    
    //handler database operations    
	query, err := mydb.Prepare("INSERT INTO USERS(username, userhash) VALUES($1,$2) ")
	 if err != nil{
			log.Println(err)
			return err,nil
			
		}
    
		result, err := query.Exec(usr.UserName,cipherText)
		if err != nil{
			return err,nil
		}

		return nil,result
	
}