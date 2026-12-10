package retrieve

import (
	"log"
	"backend/internal/common"

)
type User struct{
  UserName,
  UserHash string
}
type Details struct{
	UserId int
	UserName string
}


func (usr User)QueryUser()(error,Details){ 
	log.SetFlags(log.Llongfile)
	mydb, error := common.Config()
	if error != nil{
		log.Fatalf("%v",error)
		return error,Details{}
	}
	defer mydb.Close()

	//handle cryptographic flow
	cipherText := common.HashFunction(usr.UserName,usr.UserHash)
	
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