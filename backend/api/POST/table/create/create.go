package create

import (
	"fmt"
	"log"
	"net/http"

	crtTable "project101/backend/database/post/table/create"
)

func Create()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	    //check if parameter parsed to url is true for table creation
	    if r.URL.RawQuery == "true"{
						err,result := crtTable.NewTable()
						if err != nil{
					       log.Println(err)
						   w.WriteHeader(http.StatusInternalServerError)
						   w.Write([]byte("Internal Server Error"))
					        return 
						}
						w.Header().Add(fmt.Sprintln(result),http.StatusText(http.StatusCreated))
			}
			
			w.Header().Add(fmt.Sprintln(r.URL.RawQuery),http.StatusText(http.StatusBadRequest))	
	})
}