package drop

import (
	"fmt"
	"net/http"
	"path"
	dltTable "project101/database/post/table/drop"
	"strings"
)

func Drop()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		param := strings.Split(path.Clean(r.URL.RawQuery),"=")

		if param[1]=="true"{
			err, result := dltTable.DropTable()
			 if err != nil{
					http.Error(w,fmt.Sprintln(err),http.StatusInternalServerError)
					return 
				}

				w.Header().Add(result,http.StatusText(http.StatusContinue))
		}
		w.Header().Add(param[1],http.StatusText(http.StatusBadRequest))
	})
}