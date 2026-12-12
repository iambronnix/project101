package main

import (
	"context"
	"io"
	"log"
	"net/http"
	"os"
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

var (
	reqUrl = make(chan string)
	response = make(chan string)
	//map of resource url
	newsUrl = map[uint8]string{
		url1: "https://news.ycombinator.com/rss",
		url2: "https://techcrunch.com/feed/",
		url3: "https://www.techmeme.com/feed.xml",
		url4: "https://dev.to/feed",
	}
	newsFile = []string{
		"/home/iambronnix/project101/backend/cmd/server/news/files/text.html",
		"/home/iambronnix/project101/backend/cmd/server/news/files/text1.html",
		"/home/iambronnix/project101/backend/cmd/server/news/files/text2.html",
		"/home/iambronnix/project101/backend/cmd/server/news/files/text3.html",
	}
)

func main() {
	log.SetFlags(log.Llongfile)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	defer func() {
		cancel()
	}()

	//spin up a couple of getNews() workers
	for i := 1; i <= 4; i++ {
		go func() {
			getNews(ctx, reqUrl,response)
			done <- struct{}{}
		}()
	}
	//send each goroutine a url to fetch news
	go func() {
		for _, k := range newsUrl {
			reqUrl <- k
		}
		close(reqUrl)
	}()

	go func(){
		for _,j := range newsFile{
		response <- j	
		}
		close(response)
		
	}()
	//wait for each gorutine to complete execution
	<-done

}

// used for fetching news
func getNews(ctx context.Context,url <-chan string, response <-chan string) {
	//receive url,initialise the timer to default value
	fileAdrr := <- response
	Nurl := <-url
 	timer := time.NewTimer(defaultPingInterval)

	//
	defer func() {
		if !timer.Stop() {
			<-timer.C
		}
	}()
	//code here runs in a infinite loop
	for {
		req, err := http.NewRequest(http.MethodGet, Nurl, nil)
		if err != nil {
			log.Fatal(err)
		}

		select {
		//listen from context chan for cancelling
		case <-ctx.Done():
			return
		//listen for timer reset
		//everytime timer goes off a new request is send
		case <-timer.C:
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				log.Println(err)
			}
			data, _ := io.ReadAll(resp.Body)
            os.WriteFile(fileAdrr,data,0666)			
		
		}
		//for logs and reseting timer
		log.Println("reseting timer", time.Now())
		_ = timer.Reset(defaultPingInterval)
	}

}
