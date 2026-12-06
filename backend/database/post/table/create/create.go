package create

import (
	"database/sql"
	db "project101/backend/database/dbInit"
)

func NewTable()(error, sql.Result){//changed oids
	mydb, err := db.Config()
	if err != nil {
		return err, nil
	}
	defer mydb.Close()
	createStatement := `
	CREATE TABLE users(	
                        ID int GENERATED ALWAYS AS IDENTITY	,
						UserName text NOT NULL,
					    UserHash text NOT NULL,
									PRIMARY KEY(ID),
									UNIQUE(UserHash));
									`


result, createErr := mydb.Exec(createStatement)
//return query result
if createErr!=nil{
	return createErr, nil
}
return nil,result
}


// 
//  ID integer NOT NULL PRIMARY KEY GENERATED ALWAYS AS IDENTITY,