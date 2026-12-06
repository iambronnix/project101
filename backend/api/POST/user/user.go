package user

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	pstUsr "project101/backend/database/post/user"
)

func User()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//decode user creds into a buffer
		buf := new(bytes.Buffer)		
		if err := json.NewDecoder(r.Body).Decode(buf);err != nil{
			http.Error(w,fmt.Sprintln(err),http.StatusInternalServerError)
			return 
		}

		//parse user Creds to database end
		err,result := pstUsr.InsertUser(*buf)
		if err != nil{
			log.Println(err)
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("Internal Server Error"))
			return 
		}

		w.Header().Add(fmt.Sprintln(result),http.StatusText(http.StatusCreated))
		
	},
	)
}