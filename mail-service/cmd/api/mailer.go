package main

import (
	"bytes"
	"fmt"
	"html/template"
	"net/mail"
	"strings"
	"time"

	simplemail "github.com/xhit/go-simple-mail/v2"
)

type Mail struct {
	Host        string
	Port        int
	Username    string
	Password    string
	Encryption  string
	FromAddress string
}

func (mailer *Mail) SendSMTPMessage(message Message) error {
	if message.From == "" {
		message.From = mailer.FromAddress
	}
	if _, err := mail.ParseAddress(message.From); err != nil {
		return fmt.Errorf("invalid sender: %w", err)
	}
	if _, err := mail.ParseAddress(message.To); err != nil {
		return fmt.Errorf("invalid recipient: %w", err)
	}
	if strings.ContainsAny(message.Subject, "\r\n") {
		return fmt.Errorf("invalid subject")
	}
	templateFile, err := template.ParseFiles("./templates/mail/mail.html.gohtml")
	if err != nil {
		return err
	}
	var html bytes.Buffer
	if err := templateFile.ExecuteTemplate(&html, "body", map[string]interface{}{"message": message.Message}); err != nil {
		return err
	}
	server := simplemail.NewSMTPClient()
	server.Host, server.Port = mailer.Host, mailer.Port
	server.Username, server.Password = mailer.Username, mailer.Password
	server.ConnectTimeout, server.SendTimeout = 10*time.Second, 10*time.Second
	switch mailer.Encryption {
	case "", "none":
		server.Encryption = simplemail.EncryptionNone
	case "tls":
		server.Encryption = simplemail.EncryptionSTARTTLS
	case "ssl":
		server.Encryption = simplemail.EncryptionSSLTLS
	default:
		return fmt.Errorf("invalid mail encryption")
	}
	client, err := server.Connect()
	if err != nil {
		return err
	}
	email := simplemail.NewMSG()
	email.SetFrom(message.From).AddTo(message.To).SetSubject(message.Subject)
	email.SetBody(simplemail.TextPlain, message.Message)
	email.AddAlternative(simplemail.TextHTML, html.String())
	return email.Send(client)
}
