package drop

import (
	"fmt"
	"log"
	"net/http"
	dltTable "project101/backend/database/post/table/drop"
)

func Drop()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		
		if r.URL.RawQuery =="true"{
			err, result := dltTable.DropTable()
			 if err != nil{
					log.Println(err)
					w.WriteHeader(http.StatusInternalServerError)
					w.Write([]byte("Internal Server Error"))
					return 
				}

				w.Header().Add(fmt.Sprintln(result),http.StatusText(http.StatusContinue))
		}
		w.Header().Add(fmt.Sprintln(r.URL.RawQuery),http.StatusText(http.StatusBadRequest))
	})
}