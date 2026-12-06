package users

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	gtusers "project101/backend/database/get/users"
)

func Users()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery == "true"{
			err, details := gtusers.QueryUsers()
			if err != nil{
				log.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte("Internal Server Error"))
				return 
			}
        
        
            if err := json.NewEncoder(w).Encode(details);err != nil{
               http.Error(w, fmt.Sprintln(err), http.StatusInternalServerError)
              return  
             }	
           return 		
		}	
 		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal Server Error"))	
	},
	)
}