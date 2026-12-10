package drop

import (
	"log"
	"net/http"
	
)

func Handler()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		
		if r.URL.RawQuery =="true"{
			err, result := DropTable()
			 if err != nil{
					log.Println(err)
					http.Error(w,http.StatusText(http.StatusInternalServerError),http.StatusInternalServerError)
					return 
				}

			   log.Println(result)
			   w.WriteHeader(http.StatusAccepted)
			  return 
		}
	log.Println("Bad Request")
	w.WriteHeader(http.StatusBadRequest)
})
}