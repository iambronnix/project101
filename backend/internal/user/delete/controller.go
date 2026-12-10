package delete

import (
	"encoding/json"
	"log"
	"net/http"
)

func Handler()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	   //create an instance of User struct
	   usr := &User{}
	  //decode into user struct user request
       if err := json.NewDecoder(r.Body).Decode(usr); err != nil{
       log.Println(err)
       http.Error(w,http.StatusText(http.StatusInternalServerError),http.StatusInternalServerError)
       return 
       }
       //parse to the db user credentials
      err, result := usr.Delete()
      if err != nil{
      log.Println(err)
      http.Error(w,http.StatusText(http.StatusInternalServerError),http.StatusInternalServerError)
      return 
      }
      log.Println(result)
      w.WriteHeader(http.StatusAccepted)
          
       
	})
}