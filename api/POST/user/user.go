package user

import (
	"encoding/json"
	"fmt"
	"net/http"
	pstUsr "project101/database/post/user"
)

type userDetails struct{
	userName,
	userHash string
}

func User()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := &userDetails{}
		
		if err := json.NewDecoder(r.Body).Decode(user);err != nil{
			http.Error(w,fmt.Sprintln(err),http.StatusInternalServerError)
			return 
		}

		err := pstUsr.InsertUser(user.userName,user.userHash)
		if err != nil{
			http.Error(w,fmt.Sprintln(err),http.StatusInternalServerError)
			return 
		}

		w.Header().Add("Inserted Successfully",http.StatusText(http.StatusCreated))
		
	},
	)
}