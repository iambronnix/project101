package users

import (
	"bufio"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"os"
)
type User struct{
	UserID int 
	UserName,
	UserHash string
}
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
		input <- html.EscapeString(scanner.Text())
		break
	}
	switch <- input{
		case "Y", "y":
		return  nil,apiUl + "?true"
		default:
		return nil, apiUl + "?false"
		
	}
}

func Users(ctx context.Context, handlerAddr string)error{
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
      r := csv.NewReader(resp.Body)
      r.FieldsPerRecord = -1
      data, err := r.ReadAll()
      log.Println(data)
      if err != nil{
       return err
      }
      
      return nil
  }
  log.Println(resp.Header)
  io.Copy(io.Discard,resp.Body)
 
  Nerr := errors.New(resp.Status) 
  return Nerr  
     
}

