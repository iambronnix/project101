package delete

import (
	"fmt"
	db "project101/database/dbInit"
)

func Delete()(error,string){
	mydb, err := db.Config()
	if err != nil{
		return err,fmt.Sprintln()
	}
	defer mydb.Close()
	statement := `
	DELETE FROM users`

	result, err := mydb.Exec(statement)
	if err !=nil{
		return err,fmt.Sprintln(result)
	}
	return nil,fmt.Sprintln(result)
	
}
