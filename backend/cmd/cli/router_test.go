package cli_test

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

)
type User struct{
	userName,
	secretKey string
}

func TestHttpHandler(t *testing.T){
	srv := &http.Server{
		Addr: "localhost:8443",
		Handler: http.TimeoutHandler(http.DefaultServeMux,2 *time.Minute,""),
		IdleTimeout: 5 *time.Minute,
		ReadHeaderTimeout: time.Minute,
	}

	l, err := net.Listen("tcp", srv.Addr)
	if err != nil{
		t.Fatal(err)
	}

	go func() {
		err := srv.Serve(l)
		if err != http.ErrServerClosed{
			t.Error(err)
		}
	}()
	


//test parameters are awfull
	testCases := []struct{
		method string
		body io.Reader
		code int
		response string	
		
	}{
	
		{http.MethodGet,nil,http.StatusOK,"users"},
		{http.MethodGet,nil,http.StatusOK,"user/userId"},
        
   //POST tests
        {http.MethodPost,nil,http.StatusOK,"user"},
        {http.MethodPost,nil,http.StatusOK,"table/create"},
        {http.MethodPost,nil,http.StatusOK,"table/delete"},
        {http.MethodPost,nil,http.StatusOK,"table/drop"},
        
  //PUT tests
    {http.MethodPut,nil,http.StatusOK,"/user"},
    {http.MethodPut,nil,http.StatusOK,"/endpoint2"},
    {http.MethodPut,nil,http.StatusOK,"/endpoint3"},
  //DELETE tests
    {http.MethodDelete,nil,http.StatusOK,"/user"},
    {http.MethodDelete,nil,http.StatusOK,"/endpoint2"},
    
  	}

	client := new(http.Client)
	//GET url
   path1 := fmt.Sprintf("http://%s/users", srv.Addr)
   path2 := fmt.Sprintf("http://%s/user/userId",srv.Addr)
   
   //POST url
   path3 := fmt.Sprintf("http://%s/user", srv.Addr)
   path4 := fmt.Sprintf("http://%s/table/create", srv.Addr)
   path5 := fmt.Sprintf("http://%s/table/delete", srv.Addr)
   path6 := fmt.Sprintf("http://%s/table/drop", srv.Addr)

   //PUT url
   path7 := fmt.Sprintf("http://%s/user", srv.Addr)
   path8 := fmt.Sprintf("http://%s/endpoint2", srv.Addr)
   path9 := fmt.Sprintf("http://%s/endpoint3", srv.Addr)

   //DELETE url
   path10 := fmt.Sprintf("http://%s/user", srv.Addr)
   path11 := fmt.Sprintf("http://%s/endpoint2", srv.Addr)
   
   path := []string{path1,path2,path3,path4,path5,path6,path7,path8,path9,path10,path11}
  
   
   for i, c := range testCases{
     testPath := path[i]    
   r, err := http.NewRequest(c.method,testPath,c.body)
   if err != nil{
   t.Errorf("%d: %v",i, err)
   continue
   }

   resp, err := client.Do(r)
   if err != nil{
   t.Errorf("%d: %v",i, err)
   continue
   }

   if resp.StatusCode !=  c.code{
    t.Errorf("%d unexpected status code: %q", i, resp.Status)
   }
  
  data , err := io.ReadAll(resp.Body)
     if err != nil{
     t.Errorf("%d: %v",i, err)
     continue
     }
     _ = resp.Body.Close()

     if c.response != string(data){
     t.Errorf("%d: expected %q; actual %q",i, c.response,data)
     }
   }
   

}