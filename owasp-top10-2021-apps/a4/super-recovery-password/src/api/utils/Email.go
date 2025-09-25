package utils

import (
	"fmt"
	"os"
	"strconv"

	"gopkg.in/gomail.v2"
)

func sendEmail(to, subject, htmlBody string) error {
	pass := os.Getenv("SMTP_PASSWORD")
	host := os.Getenv("SMTP_HOST")
	portStr := os.Getenv("SMTP_PORT")
	user := os.Getenv("SMTP_USER")
	from := "no-reply@seusite.com" //os.Getenv("SMTP_FROM") // agora configurável via .env

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return fmt.Errorf("erro ao converter porta SMTP: %v", err)
	}

	m := gomail.NewMessage()
	m.SetHeader("From", from)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", htmlBody)

	d := gomail.NewDialer(host, port, user, pass)
	return d.DialAndSend(m)
}

func SendVerificationEmail(toEmail, token string) error {

	subject := "Confirmation Code"
	body := fmt.Sprintf(`
        <p>Hello,</p>
        <p>Here's your confirmation code:</p>
        <p><%s</a></p>
        <p>If you didnd't requequest this email, you can safely ignore it!.</p>
    `, token)

	return sendEmail(toEmail, subject, body)
}

func SendRecoveryEmail(toEmail, token string) error {

	recoveryLink := fmt.Sprintf("http://localhost:40001/reset?token=%s", token)

	subject := "Reset password"
	body := fmt.Sprintf(`
		<p>Hello,</p>
		<p>Please click this link to reset your password:</p>
		<p>
			<a href="%s" style="display:inline-block;padding:10px 20px;background-color:#007bff;color:#fff;text-decoration:none;border-radius:5px;">Reset Password</a>
		</p>
		<p>If you didn't request this email, you can safely ignore it.</p>
	`, recoveryLink)

	return sendEmail(toEmail, subject, body)
}
