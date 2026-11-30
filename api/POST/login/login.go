package login

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	ins "project101/database/users/insert"
	cipher "project101/handler/hash"
)

type User struct{
	userName,
	passWord string
}
func ReturnUser(r *http.Request)User{
	user := &User{}
	if err := json.NewDecoder(r.Body).Decode(user); err != nil{
		log.Println(err)
	}   	
	return User{
		userName: user.userName,
		passWord: user.passWord,
		
	}
}

func (user *User)InsertUser()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cipherText := cipher.HashFunction(user.userName,user.passWord)
		err := ins.InsertUser(user.userName,cipherText)
		if err != nil{
			http.Error(w, fmt.Sprintln(err),http.StatusInternalServerError)
			return 
		}

		w.WriteHeader(http.StatusCreated)
		
	})
	
	
}