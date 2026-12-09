package drop

import (
	"database/sql"
	db "api"
)

func DropTable()(error, sql.Result){
	mydb, error := db.Config()
      if error != nil{
      return error, nil
      }	
      defer mydb.Close()

      result, dropErr := mydb.Exec("DROP TABLE users")
      if dropErr != nil{
       return dropErr,nil
      }
      return nil, result
}

