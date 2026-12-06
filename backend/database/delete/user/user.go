package usr

import (
	"bytes"
	"database/sql"
	"encoding/json"
	db "project101/database/dbInit"
	cipher "project101/handler/hash"
)

type User struct{
	UserName, 
	UserHash string
}


func Delete(buf bytes.Buffer)(error, sql.Result){
	mydb, error := db.Config()
	if error != nil{
		return error, nil
	}
	defer mydb.Close()

	//encode user credentials into user struct
	user := &User{}
	if err := json.NewEncoder(&buf).Encode(user);err !=nil{
		return err,nil
	}
	//handle cryptographic flow
	cipherText := cipher.HashFunction(user.UserName,user.UserHash)	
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

