package middleware

import(
"net/http"
"backend/internal/table/create"
"backend/internal/table/delete"
"backend/internal/table/drop"
crtusr "backend/internal/user/create"
dltusr "backend/internal/user/delete"
rtvusr "backend/internal/user/retrieve"
uptusr "backend/internal/user/update"
rtvUsrs "backend/internal/users/retrieve"
)


func GetUrlInspector()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlPath := r.URL.Path

		switch urlPath{
			case "/users":
			//handle endpoint 1
			rtvUsrs.Handler().ServeHTTP(w,r)		       
									
			//handle endpoint 2	   
			case "/user/userId":
	        rtvusr.Handler().ServeHTTP(w,r)		
			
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
			crtusr.Handler().ServeHTTP(w,r)		  

		   //handle endpoint2
			case "/table/create":
            create.Handler().ServeHTTP(w,r)		
				
			//handle endpoint 3
			case "/table/delete":
			delete.Handler().ServeHTTP(w,r)
              

		    //handle endpoint 4
			case "/table/drop":	
	        drop.Handler().ServeHTTP(w,r)			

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
		    uptusr.Handler().ServeHTTP(w,r)
			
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
		   dltusr.Handler().ServeHTTP(w,r)
					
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