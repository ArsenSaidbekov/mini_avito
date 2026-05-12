package repository

import (
    "crypto/tls"
    "fmt"
    "net/smtp"
)

type EmailSenderInterface interface {
    SendEmail(to, subject, body string) error
}

type SMTPEmailSender struct {
    host     string
    port     int
    username string
    password string
    from     string
}

func NewSMTPEmailSender(host string, port int, username, password, from string) (*SMTPEmailSender, error) {
    if host == "" {
        return nil, fmt.Errorf("smtp host is required")
    }
    if from == "" {
        return nil, fmt.Errorf("email from is required")
    }

    return &SMTPEmailSender{
        host:     host,
        port:     port,
        username: username,
        password: password,
        from:     from,
    }, nil
}

func (s *SMTPEmailSender) SendEmail(to, subject, body string) error {
    addr := fmt.Sprintf("%s:%d", s.host, s.port)
    header := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=\"utf-8\"\r\n\r\n", s.from, to, subject)
    message := []byte(header + body)

    var auth smtp.Auth
    if s.username != "" {
        auth = smtp.PlainAuth("", s.username, s.password, s.host)
    }

    if s.port == 465 {
        tlsConfig := &tls.Config{
            ServerName: s.host,
        }

        conn, err := tls.Dial("tcp", addr, tlsConfig)
        if err != nil {
            return fmt.Errorf("failed to dial smtp server: %w", err)
        }
        defer conn.Close()

        client, err := smtp.NewClient(conn, s.host)
        if err != nil {
            return fmt.Errorf("failed to create smtp client: %w", err)
        }
        defer client.Quit()

        if auth != nil {
            if err = client.Auth(auth); err != nil {
                return fmt.Errorf("smtp auth failed: %w", err)
            }
        }

        if err = client.Mail(s.from); err != nil {
            return fmt.Errorf("smtp MAIL FROM failed: %w", err)
        }
        if err = client.Rcpt(to); err != nil {
            return fmt.Errorf("smtp RCPT TO failed: %w", err)
        }

        wc, err := client.Data()
        if err != nil {
            return fmt.Errorf("smtp DATA failed: %w", err)
        }

        _, err = wc.Write(message)
        if err != nil {
            return fmt.Errorf("write email body failed: %w", err)
        }

        if err = wc.Close(); err != nil {
            return fmt.Errorf("close email body failed: %w", err)
        }

        return client.Quit()
    }

    if err := smtp.SendMail(addr, auth, s.from, []string{to}, message); err != nil {
        return fmt.Errorf("failed to send email: %w", err)
    }
    return nil
}
