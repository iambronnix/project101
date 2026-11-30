package user

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	gtUser "project101/database/get/user"
	cipher "project101/handler/hash"
	"strconv"
)

type User struct{
	UserName,
	Password string
}

func UserDetails()http.Handler{

  user := &User{}
   return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
   //param := r.URL.RawQuery
     //first decode request
    if err := json.NewDecoder(r.Body).Decode(user); err != nil{
      http.Error(w,fmt.Sprintln(err),http.StatusInternalServerError)
      return 
     }
     //persisting to the database
     cipherText := cipher.HashFunction(user.UserName,user.Password)
     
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