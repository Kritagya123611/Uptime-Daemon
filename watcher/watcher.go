package main

import (
	"fmt"
	"net/http"
	"time"
)

func main(){
	website := "http://nginx"        
	mailer := "http://mailer:33333"
	fmt.Println("WATCHER RUNNING...")
	for{
		resp,err:=http.Get(website)
		if err!=nil || resp.StatusCode!=200{
			fmt.Println("ALERT! Website down. Sending alert to mailer...")
			if _, err := http.Get(mailer); err != nil {
				fmt.Println("Failed to notify mailer:", err)
			}
		}else{
			fmt.Println("Website is up.")
		}
		time.Sleep(5 * time.Second)
	}
}