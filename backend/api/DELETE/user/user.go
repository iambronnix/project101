package user

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
  dltUser "project101/backend/database/delete/user"
)

func User()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	   buf := new(bytes.Buffer)
       if err := json.NewDecoder(r.Body).Decode(buf); err != nil{
       http.Error(w,fmt.Sprintln(err),http.StatusInternalServerError)
       return 
       }
       //parse to the db user credentials
      err, result := dltUser.Delete(*buf)
      if err != nil{
      http.Error(w,fmt.Sprintln(err),http.StatusInternalServerError)
      return 
      }
      w.Header().Add(fmt.Sprintln(result),http.StatusText(http.StatusAccepted))
       
	})
}