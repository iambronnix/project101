package user

import (
	"bytes"
	"encoding/json"
	"log"
	db "project101/backend/database/dbInit"
	cipher "project101/backend/handler/hash"

)
type User struct{
  UserName,
  UserHash string
}
type Details struct{
	UserId int
	UserName string
}


func QueryUser(buf bytes.Buffer)(error,Details){ 
	log.SetFlags(log.Llongfile)
	mydb, error := db.Config()
	if error != nil{
		log.Fatalf("%v",error)
		return error,Details{}
	}
	defer mydb.Close()
	//handle encoding
	user := &User{}
	if err := json.NewEncoder(&buf).Encode(user);err !=nil{
		return err,Details{}
	}
	//handle cryptographic flow
	cipherText := cipher.HashFunction(user.UserName,user.UserHash)
	
	scanner, prepErr := mydb.Prepare("SELECT UserName,ID FROM users WHERE UserHash=$1")
	if prepErr != nil{
		return prepErr,Details{}
	}	
	details := &Details{}
 	if scanErr := scanner.QueryRow(cipherText).Scan(details.UserName,details.UserId); scanErr!=nil{
     return scanErr,*details
  }
  err := scanner.Close()
	if err != nil{
		return err,Details{}
	}
    return nil, *details
	
}