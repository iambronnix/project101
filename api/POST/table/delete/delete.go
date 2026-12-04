package delete

import (
	"fmt"
	"net/http"
	dltTable "project101/database/post/table/delete"

)

func DeleteTable()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {


		//if "true" param is parsed then proceed to DeleteTable
		if r.URL.RawQuery == "true"{
			err, result := dltTable.Delete()
			if err != nil{
				http.Error(w,fmt.Sprintln(err),http.StatusInternalServerError)
				return 
			}

			w.Header().Add(fmt.Sprintln(result),http.StatusText(http.StatusCreated))
		}

		w.Header().Add(fmt.Sprintln(r.URL.RawQuery),http.StatusText(http.StatusBadRequest))
		
	})
}