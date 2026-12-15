package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
)

type Config struct {
	sendMail func(Message) error
}

func main() {
	port, err := strconv.Atoi(os.Getenv("MAIL_PORT"))
	if err != nil {
		log.Fatal("invalid MAIL_PORT")
	}
	mailer := Mail{
		Host: os.Getenv("MAIL_HOST"), Port: port, Username: os.Getenv("MAIL_USERNAME"),
		Password: os.Getenv("MAIL_PASSWORD"), Encryption: os.Getenv("MAIL_ENCRYPTION"),
		FromAddress: os.Getenv("FROM_ADDRESS"),
	}
	app := Config{sendMail: mailer.SendSMTPMessage}
	mux := http.NewServeMux()
	mux.HandleFunc("/send", app.SendMail)
	log.Fatal(http.ListenAndServe(":80", mux))
}
