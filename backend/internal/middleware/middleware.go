package middleware

import(
"net/http"
)


func GetUrlInspector()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlPath := r.URL.Path

		switch urlPath{
			case "/chat":
			
			
			case "/users":
			//handle endpoint 1
	       
									
			//handle endpoint 2	   
			case "/user/userId":			
		
			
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
		  

		   //handle endpoint2
			case "/table/create":
		
				
			//handle endpoint 3
			case "/table/delete":
		   

		    //handle endpoint 4
			case "/table/drop":			
			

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