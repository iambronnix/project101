package create

import (
	"fmt"
	"net/http"

	crtTable "project101/database/post/table/create"

)

func Create()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	
	    if r.URL.RawQuery == "true"{
						err,result := crtTable.NewTable()
						if err != nil{
					http.Error(w,fmt.Sprintln(err,result),http.StatusInternalServerError)
					return 
						}
						w.Header().Add(result,http.StatusText(http.StatusContinue))
			}
			
				w.Header().Add("false",http.StatusText(http.StatusBadRequest))	
	})
}