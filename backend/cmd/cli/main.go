package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	mdw "backend/internal/middleware"
	"sort"
	"strings"
	"time"
)

var Addr = make(chan string, 1)
type Methods map[string]http.Handler

func(h Methods)ServeHTTP(w http.ResponseWriter, r *http.Request){
	//drain requests body before returning response
	defer func(r io.ReadCloser){
		_,_ = io.Copy(io.Discard, r)
	    _= r.Close()
	}(r.Body)

	if handler, ok := h[r.Method];ok{
		if handler == nil{
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}else{
			handler.ServeHTTP(w,r)
		}
			
		return
	}

   	w.Header().Add("allow", h.allowedMethods())

      if r.Method != http.MethodOptions{
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
}

//return supported methods 
func (h Methods) allowedMethods()string{
	a := make([]string, 0, len(h))

	for k := range h {
		a =append(a, k)
	}
	sort.Strings(a)

	return strings.Join(a,", ")

}
func DefaultHandler() http.Handler{
	return Methods{
		http.MethodGet: mdw.GetUrlInspector(),
		http.MethodPost:mdw.PostUrlInspector(),
        http.MethodPut:mdw.PutUrlInspector(),
        http.MethodDelete:mdw.DeleteUrlInspector(),		
	}
}

func main(){
	
	srv := &http.Server{
		Addr: "localhost:8443",
		Handler: DefaultHandler(),
		ReadHeaderTimeout: time.Minute,
	}
	fmt.Println(srv.Addr)

	l, err := net.Listen("tcp", srv.Addr)
	if err != nil{
		log.Println(err)
		return
	}
	Addr <- srv.Addr
	close(Addr)
	for {
		err := srv.Serve(l)
		if err != nil{
			log.Fatal(err)
		}
 }


}