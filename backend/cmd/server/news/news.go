package main

import (
	"context"
	"log"
	"net/http"
	"time"
)
const (
	url1 uint8 = iota + 1
	url2 
	url3
	url4
	url5
)
const defaultPingInterval = 10 * time.Second
var(
	reqUrl = make(chan string)
	
	newsUrl = map[uint8]string{
	url1 : "https://hn.algolia.com/api/v1/search?query=tech&tags=story",
	url2 : "https://hn.algolia.com/api/v1/search?tags=front_page",
	url3 : "https://news.google.com/rss/search?q=technology&hl=en-US&gl=US&ceid=US:en",
	url4 : "https://news.google.com/rss/search?q=AI+OR+ChatGPT+OR+Google&hl=en-US&gl=US&ceid=US:en&tbs=qdr:d",
}
)
func main(){
	log.SetFlags(log.Llongfile)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	defer func(){
		cancel()
	}()
 
   //spin up a couple of getNews() workers
   for i := 1; i <=4; i++{
   go func(){
   getNews(ctx,reqUrl)
   done <- struct{}{}
   }()   
   }
   go func(){
      for _, k := range newsUrl{
         reqUrl <- k
     }
    close(reqUrl)
   }()
   
   <- done

  
}
	
func getNews(ctx context.Context, url <-chan string){
 Nurl := <- url
 timer := time.NewTimer(defaultPingInterval)
 
 defer func(){
 if !timer.Stop(){
    <- timer.C
 }
 }()

	for {
		req, err := http.NewRequest(http.MethodGet,Nurl,nil)
		if err != nil{
			log.Println(err)
			continue
		}
		
		
		select {
			case <- ctx.Done():
			return
			case <- timer.C:
			_, err := http.DefaultClient.Do(req)
			if err != nil{
				log.Println(err)
			}
			
		}
		log.Println("reseting timer",time.Now())
		_ = timer.Reset(defaultPingInterval)
	}

         
}
                                                                                                                                                                          