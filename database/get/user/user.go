package user

import (
	"log"
	db "project101/database/dbInit"
)
type User struct{
	UserId int
	UserName string
}


func QueryUser(userHash string)(error,User){ 
	log.SetFlags(log.Llongfile)
	mydb, error := db.Config()
	user := &User{}
	if error != nil{
		log.Fatalf("%v",error)
		return error,*user
	}
	defer mydb.Close()
	
	scanner, prepErr := mydb.Prepare("SELECT UserName,ID FROM users WHERE UserHash=$1")
	if prepErr != nil{
		return prepErr,*user
	}	
 	if scanErr := scanner.QueryRow(userHash).Scan(&user.UserName,&user.UserId); scanErr!=nil{
     return scanErr,*user
  }
  err := scanner.Close()
	if err != nil{
		return err,*user
	}
    return nil, *user
	
}