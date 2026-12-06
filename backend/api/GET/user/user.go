package user

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	gtUser "project101/backend/database/get/user"
)


func User()http.Handler{
  return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      //first decode request
      buf := new(bytes.Buffer)
      if err := json.NewDecoder(r.Body).Decode(buf);err!=nil{
        http.Error(w,fmt.Sprintln(err),http.StatusInternalServerError)
        return 
      }
    
     //persisting to the database     
     err,details := gtUser.QueryUser(*buf) 
     if err != nil{
     log.Println(err)
     w.WriteHeader(http.StatusInternalServerError)
	 w.Write([]byte("Internal Server Error")) 
      return 
     }

     if err := json.NewEncoder(w).Encode(details);err!=nil{
        http.Error(w,fmt.Sprintln(err),http.StatusInternalServerError)
        return
     }     
   },
   )
	
}