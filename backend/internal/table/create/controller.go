package create

import (
	"log"
	"net/http"
)

func Handler()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	    //check if parameter parsed to url is true for table creation
	    if r.URL.RawQuery == "true"{
						err,result := NewTable()
						if err != nil{
					       log.Println(err)
						   http.Error(w,http.StatusText(http.StatusInternalServerError),http.StatusInternalServerError)
					        return 
						}
						log.Println(result)
						w.WriteHeader(http.StatusAccepted)
						return 
			}
		log.Println("Bad Request")
		w.WriteHeader(http.StatusBadRequest)			
	})
}