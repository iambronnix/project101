package users

import (
	"encoding/json"
	"log"
	"net/http"
)

func Handler()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery == "true"{
			err, details := QueryUsers()
			if err != nil{
				log.Println(err)
				http.Error(w,http.StatusText(http.StatusInternalServerError),http.StatusInternalServerError)
				return 
			}
        
        
            if err := json.NewEncoder(w).Encode(details);err != nil{
              log.Println(err)
              http.Error(w,http.StatusText(http.StatusInternalServerError),http.StatusInternalServerError)
              return  
             }
            w.WriteHeader(http.StatusAccepted)	
           return 		
		}	
		log.Println("Bad Request")
 		w.WriteHeader(http.StatusBadRequest)
		},
	)
}