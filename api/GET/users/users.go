package users

import (
	"encoding/json"
	"fmt"
	"net/http"
	gtusers "project101/database/get/users"

)

func Users()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery == "true"{
			err, details := gtusers.QueryUsers()
			if err != nil{
				http.Error(w,fmt.Sprintln(err),http.StatusInternalServerError)
				return 
			}
        
         for _,j := range details{
            if err := json.NewEncoder(w).Encode(j);err != nil{
               http.Error(w, fmt.Sprintln(err), http.StatusInternalServerError)
              return  
            }
         }			
		}	
	    http.Error(w,fmt.Sprintln(r.URL.RawQuery),http.StatusInternalServerError)	
	},
	)
}