package update

import (
	"encoding/json"
	"log"
	"net/http"
)

func Handler()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//create an instance of User{}
		usr := &User{}
		//decode user request
		if err := json.NewDecoder(r.Body).Decode(usr);err !=nil{
			log.Println(err)
			http.Error(w,"Internal Server Error",http.StatusInternalServerError)			
			return 
		}

		err, result := usr.UpdatetUser()
		if err != nil{
			log.Println(err)
			http.Error(w,"Internal Server Error",http.StatusInternalServerError)
		   return 
		}
		log.Println(result)
		w.WriteHeader(http.StatusAccepted)
			
	})
}