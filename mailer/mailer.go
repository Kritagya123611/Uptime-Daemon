package main

import(
	"fmt"
	"net/http"
)

func main(){
	http.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){
		fmt.Println("📧 ALERT RECEIVED! Sending email...")
		fmt.Fprintf(w, "Email sent to client team!")
	})
	fmt.Println("mailer running on port 33333");
	http.ListenAndServe(":33333", nil)
}