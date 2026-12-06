package loginapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	tui "project101/frontend/services/account"
	"strings"
	"sync"
	"time"

	"github.com/briandowns/spinner"
	"github.com/gookit/color"
)
const apiUrl = "http://localhost:8443/user"

type User struct{
	UserName,
	PassWord string
}
func GetUser()*User{
	details := tui.Post().Input()
	return &User{
		UserName: details.UserName,
		PassWord: details.SecretKey,
		
	}
}

//implements GetUser() method
func (usr *User)CreateAcc(ctx context.Context,wg *sync.WaitGroup){//creates an account for a new user
//encode user details into a buffer 
   log.SetFlags(log.Llongfile | log.Ldate |log.Ltime)
    defer wg.Done()
	buf := new(bytes.Buffer)
	err := json.NewEncoder(buf).Encode(usr)
	if err != nil{
		fmt.Println(err)
		return 
	}
//prepare a request
   req, err := http.NewRequestWithContext(ctx,http.MethodPost,apiUrl,buf)
   if err != nil{
    fmt.Println(err)
	return 
   	}
//send and receive a response
     resp,err := http.DefaultClient.Do(req)
     //test type of error
     if err != nil{
            if !errors.Is(err,context.DeadlineExceeded){
             fmt.Println(err)
                return 
            }
            fmt.Println(context.DeadlineExceeded)
       return 
     }
     defer func(){
     //drain the contents of the underlying tcp connection    
     _, err = io.Copy(io.Discard,resp.Body)
     if err != nil{
     fmt.Println(err)
     return 
     }
     
    resp.Close = true//explicitly close the underlying tcp connection
     }()
    data, _ := io.ReadAll(resp.Body)
     
    if resp.StatusCode == http.StatusOK{
    data, err := io.ReadAll(resp.Body)
    if err != nil{
      log.Println(err)
      return
    }
    fmt.Println(string(data))
       return 
    }
    b := strings.Contains(string(data), "pq: duplicate key value violates unique constraint")
    if b{
    s := spinner.New(spinner.CharSets[35],250*time.Millisecond)
    s.Color("green")
    s.Prefix = color.Style{color.BgBlue,color.FgBlue,color.OpConcealed}.Sprint("User seems to exist")   	
    s.Start()
          time.Sleep(5 *time.Second)
    s.Stop() 
   return
    
    }

    Nerr := color.Style{color.BgRed,color.FgBlack.Darken(),color.OpBold}.Sprintf("%v:%s",resp.StatusCode,string(data))
    log.Println(Nerr)	
	
}
