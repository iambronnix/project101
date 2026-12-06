package delete

import (
	"fmt"
	"log"
	"net/http"
	dltTable "project101/backend/database/post/table/delete"
)

func DeleteTable()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {


		//if "true" param is parsed then proceed to DeleteTable
		if r.URL.RawQuery == "true"{
			err, result := dltTable.Delete()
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