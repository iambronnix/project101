package delete

import (
	"fmt"
	"net/http"
	"path"
	dltTable "project101/database/post/table/delete"
	"strings"
)

func DeleteTable()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		param := strings.Split(path.Clean(r.URL.RawQuery),"=")

		//if "true" param is parsed then proceed to DeleteTable
		if param[1] == "true"{
			err, result := dltTable.Delete()
			if err != nil{
				http.Error(w,fmt.Sprintln(err),http.StatusInternalServerError)
				return 
			}

			w.Header().Add(fmt.Sprintln(result),http.StatusText(http.StatusContinue))
		}

		w.Header().Add("false",http.StatusText(http.StatusBadRequest))
		
	})
}