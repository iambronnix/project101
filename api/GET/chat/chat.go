package chat

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

func Dial()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	conn, err := net.DialTimeout("tcp","localhost:8080",5*time.Second)
	if err != nil{
		http.Error(w,fmt.Sprintln(err),http.StatusInternalServerError)
		return
	}
	done := make(chan struct{})
	go func(){
		io.Copy(w,conn)
		done <- struct{}{}
	}()
	mustCopy(conn, r.Body)

	})
	

}
func mustCopy(dst io.Writer, src io.Reader)error{
	if _, err := io.Copy(dst, src);err !=nil{
		return err 		
	}
	return nil
}