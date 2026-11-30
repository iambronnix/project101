package users

import (
	"encoding/csv"
	"fmt"
	"net/http"
	gtusers "project101/database/get/users"
	"strconv"
)

func UsersDetails()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err, details := gtusers.QueryUsers()
		if err != nil{
			http.Error(w,"Internal Server Error",http.StatusInternalServerError)
			return 
		}
	  wrt := csv.NewWriter(w)
		defer wrt.Flush()
	  for _, usr := range details{
				if err := wrt.Write([]string{strconv.Itoa(usr.UserID),usr.Username,usr.Userhash});err != nil{
             http.Error(w, fmt.Sprintln(err), http.StatusInternalServerError)
             return 
             } 	
		}
		
	},
	)
}