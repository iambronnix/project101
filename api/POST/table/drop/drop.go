package drop

import (
	"fmt"
	"net/http"
	dltTable "project101/database/post/table/drop"

)

func Drop()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		
		if r.URL.RawQuery =="true"{
			err, result := dltTable.DropTable()
			 if err != nil{
					http.Error(w,fmt.Sprintln(err),http.StatusInternalServerError)
					return 
				}

				w.Header().Add(fmt.Sprintln(result),http.StatusText(http.StatusContinue))
		}
		w.Header().Add(fmt.Sprintln(r.URL.RawQuery),http.StatusText(http.StatusBadRequest))
	})
}