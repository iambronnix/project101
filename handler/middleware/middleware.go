package middleware

import(
"net/http"
gtusr "project101/api/GET/user"
gtusrs "project101/api/GET/users"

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
		}
	})
}

func PostUrlInspector()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlPath := r.URL.Path

		switch urlPath{
			case "/user":
			//handle endpoint 1
			case "/table/create":
			//handle endpoint 2
			case "/table/delete":
			//handle endpoint 3
			case "/table/drop":
			//handle endpoint here
			default:
			http.Error(w,"Invalid Request",http.StatusBadRequest)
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
			case "/endpoint3":
			//handle endpoint 3
			default:
			http.Error(w,"Invalid Request",http.StatusBadRequest)
		}
	})
}