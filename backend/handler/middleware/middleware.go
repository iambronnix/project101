package middleware

import(
"net/http"
chat "project101/backend/api/GET/chat"
gtusr "project101/backend/api/GET/user"
gtusrs "project101/backend/api/GET/users"
pstuser "project101/backend/api/POST/user"
pstCreate "project101/backend/api/POST/table/create"
pstDelete "project101/backend/api/POST/table/delete"
pstDrop "project101/backend/api/POST/table/drop"

)


func GetUrlInspector()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlPath := r.URL.Path

		switch urlPath{
			case "/chat":
			chat.Dial()
			
			case "/users":
			//handle endpoint 1
	        gtusrs.Users().ServeHTTP(w,r)
									
			//handle endpoint 2	   
			case "/user/userId":			
			gtusr.User().ServeHTTP(w,r)
			
			//default handler			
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

		   //handle endpoint2
			case "/table/create":
			pstCreate.Create().ServeHTTP(w,r)
				
			//handle endpoint 3
			case "/table/delete":
		    pstDelete.DeleteTable().ServeHTTP(w,r)

		    //handle endpoint 4
			case "/table/drop":			
			pstDrop.Drop().ServeHTTP(w,r)

			//default handler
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
			//handle endpoint 1
			case "/user":
			w.Write([]byte("/user"))
			
			//handle endpoint 2
			case "/endpoint2":			
			w.Write([]byte("/endpoint2"))

			//handle endpoint 3
			case "/endpoint3":
			w.Write([]byte("/endpoint3"))

			//default handler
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
			//handle endpoint 1
			case "/user":
		   w.Write([]byte("/user"))
					
			//handle endpoint 2
			case "/endpoint2":
			w.Write([]byte("/endpoint2"))
			
			//default handler
			default:
			http.Error(w,"Invalid Request",http.StatusBadRequest)
			return 
		}
	})
}