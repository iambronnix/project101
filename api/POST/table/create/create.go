package create

import (
	"fmt"
	"net/http"
	"path"
	crtTable "project101/database/post/table/create"
	"strings"
)

func Create()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		param := strings.Split(path.Clean(r.URL.RawQuery),"=")	
	    if param[1] == "true"{
						err,result := crtTable.NewTable()
						if err != nil{
					http.Error(w,fmt.Sprintln(err,result),http.StatusInternalServerError)
					return 
						}
						w.Header().Add(result,http.StatusText(http.StatusContinue))
			}
			
				w.Header().Add(param[1],http.StatusText(http.StatusBadRequest))	
	})
}