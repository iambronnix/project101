package middleware

import(
"net/http"
gtusr "project101/api/GET/user"
gtusrs "project101/api/GET/users"
pstuser "project101/api/POST/user"
pstCreate "project101/api/POST/table/create"
pstDelete "project101/api/POST/table/delete"
pstDrop "project101/api/POST/table/drop"

)


func GetUrlInspector()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlPath := r.URL.Path

		switch urlPath{
			case "/users":
			//handle endpoint 1
			gtusr.UserDetails().ServeHTTP(w,r)		
			case "/user/userId":
			//handle endpoint 2
			gtusrs.UsersDetails().ServeHTTP(w,r)
			default:
			http.Error(w,"invalid Request",http.StatusBadRequest)
			return 
		}
	})
}

func PostUrlInspector()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlPath := r.URL.Path

		switch urlPath{
			case "/user":
			pstuser.User().ServeHTTP(w,r)
			case "/table/create":
			//handle endpoint 2
			pstCreate.Create().ServeHTTP(w,r)
			case "/table/delete":
			//handle endpoint 3
			pstDelete.DeleteTable().ServeHTTP(w,r)
			case "/table/drop":
			//handle endpoint here
			pstDrop.Drop().ServeHTTP(w,r)
			default:
			http.Error(w,"Invalid Request",http.StatusBadRequest)
			return 
		}
	})
}

func PutUrlInspector()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlPath := r.URL.Path

		switch urlPath{
			case "/user":
			//handle endpoint 1
			case "/endpoint2":
			//handle endpoint 2
			case "/endpoint3":
			//handle endpoint 3
			default:
			http.Error(w,"Invalid Request",http.StatusBadRequest)
			return
		}
	})
}

func DeleteUrlInspector()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlPath := r.URL.Path

		switch urlPath{
			case "/user":
			//handle endpoint 1
			case "/endpoint2":
			//handle endpoint 2
			default:
			http.Error(w,"Invalid Request",http.StatusBadRequest)
			return 
		}
	})
}