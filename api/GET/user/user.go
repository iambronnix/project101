package user

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"path"
	gtUser "project101/database/get/user"
	cipher "project101/handler/hash"
	"strconv"
	"strings"
)


func User()http.Handler{
  return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      //first decode request
   params := strings.Split(path.Clean(r.URL.RawQuery),"=")
   if len(params) < 2 {
      http.Error(w,"Bad request",http.StatusBadRequest)
      return
   }   
     //persisting to the database
     cipherText := cipher.HashFunction(params[0],params[1])
     
     err,details := gtUser.QueryUser(cipherText) 
     if err != nil{
      http.Error(w,fmt.Sprintln(err),http.StatusInternalServerError)
      return 
     }
     
     wrt := csv.NewWriter(w)
     defer wrt.Flush()
     if err := wrt.Write([]string{strconv.Itoa(details.UserId),details.UserName});err!=nil{
       http.Error(w,fmt.Sprintln(err),http.StatusInternalServerError)
       return 
     }
     
   },
   )
	
}