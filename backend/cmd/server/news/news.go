package main

import (
	"context"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"sync"
	"time"
)
const (
	url1 uint8 = iota + 1
	url2 
	url3
	url4
	url5
)
var(
	wg = &sync.WaitGroup{}
	resp = make(chan http.Response)
	reqUrl = make(chan string)
	timeoutErr = errors.New("timeOut while fetching news")
	//map of news destination urls
    newsUrl = map[uint8]string{
	url1 : "https://hn.algolia.com/api/v1/search?query=tech&tags=story",
	url2 : "https://hn.algolia.com/api/v1/search?tags=front_page",
	url3 : "https://news.google.com/rss/search?q=technology&hl=en-US&gl=US&ceid=US:en",
	url4 : "https://news.google.com/rss/search?q=AI+OR+ChatGPT+OR+Google&hl=en-US&gl=US&ceid=US:en&tbs=qdr:d",
}
)
func main(){
	ctx, cancel := context.WithDeadlineCause(context.Background(),time.Now().Add(10*time.Second),timeoutErr)
	defer cancel()
   
   //spin up a couple of getNews() workers
   for i := 1; i <=4; i++{
   wg.Add(1)
   go getNews(ctx,reqUrl,resp,wg)
  
   
   }
   go func(){
      for _, k := range newsUrl{
         reqUrl <- k
     }
    close(reqUrl)
   }()

   go func(){
   wg.Wait()
   close(resp)
   }()

  //listen for news readers
	listener,err := net.Listen("tcp","localhost:8088")
	if err != nil{
		log.Fatal(err)
	}
	
	for {
		conn, err := listener.Accept()
		if err != nil{
			log.Println(err)
			conn.Close()
			return
		}
		//news reader
	go func(){
	    for info := range resp{
			data,_ := io.ReadAll(info.Body)
			conn.Write(data)
		}
	}()
		
	}
}

	
func getNews(ctx context.Context, url <-chan string,response chan<- http.Response, wg *sync.WaitGroup){
	defer func(){
		wg.Done()		
	}()
          req, err := http.NewRequestWithContext(ctx,http.MethodGet,<-url,nil)	
          if err != nil{
               log.Println(err)
              return
          }	

          resp, err := http.DefaultClient.Do(req)
          if err != nil{
               log.Println(err)
              return
          }
            
        //wait for either deadline or response       
         select{
          case <- ctx.Done():
          case response <- *resp:
          
         }
         
}
                                                                                                                                                                          