package user

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"log"
	db "project101/backend/database/dbInit"
	cipher "project101/backend/handler/hash"
)
type User struct{
	UserName,
	UserHash string
}

//inserts new user into the db
func InsertUser(buf bytes.Buffer)(error,sql.Result){
    mydb,error := db.Config()
    if error != nil{
    return error,nil
    }
    defer mydb.Close()
    //parse user credentials into user struct
    user := &User{}
    if err := json.NewEncoder(&buf).Encode(user);err!= nil{
     return err,nil
    }

    //handle crypographic flow
    cipherText := cipher.HashFunction(user.UserName,user.UserHash)
    
    //handler database operations    
	query, err := mydb.Prepare("INSERT INTO USERS(username, userhash) VALUES($1,$2) ")
	 if err != nil{
			log.Println(err)
			return err,nil
			
		}
    
		result, err := query.Exec(user.UserName,cipherText)
		if err != nil{
			return err,nil
		}

		return nil,result
	
}