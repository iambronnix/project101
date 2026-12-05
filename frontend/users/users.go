package users

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
)
type User struct{
	UserID int 
	UserName,
	UserHash string
}
type List []User
var (
	input = make(chan string,1)
	
)

func getInput()(error,string){
	apiUl := "http://localhost:8443/users"
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Err()!=nil{
		return scanner.Err(),scanner.Err().Error()
	}
	fmt.Println("Retrieve all Users data(Y/n):")
	for scanner.Scan(){
		input <- scanner.Text()
		break
	}
	switch <- input{
		case "Y", "y":
		return  nil,apiUl + "?true"
		default:
		return nil, apiUl + "?false"
		
	}
}

func Users(ctx context.Context, wg *sync.WaitGroup)error{
	defer wg.Done()
    log.SetFlags(log.Llongfile)
    err,apiUrl := getInput()
    if err != nil{
      return err
    }
	req, err := http.NewRequestWithContext(ctx,http.MethodGet,apiUrl,nil)
    if err != nil{
    return err
    }
    resp, err := http.DefaultClient.Do(req)
    if err != nil{
        if !errors.Is(err, context.DeadlineExceeded){
        return err 
        }
        newErr := errors.New("deadline exceeded")
    return newErr
    }    
   defer func(){
     resp.Close= true
   }() 
   
   
  if resp.StatusCode == http.StatusOK {   
    list := &List{} 
    json.NewDecoder(resp.Body).Decode(list)
    
   for _, j := range *list{
      fmt.Println(j)
   }  
    return nil
  }
data, err := io.ReadAll(resp.Body)
 io.Copy(io.Discard,resp.Body) 
  Nerr := errors.New(string(data)) 
  return Nerr  
     
}

