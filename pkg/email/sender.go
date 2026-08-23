package email

import (
	"crypto/tls"
	"fmt"
	"net/smtp"
	"strings"

	"github.com/jordan-wright/email"
)

// Sender 邮件发送器，封装 SMTP 连接参数。
type Sender struct {
	host     string
	port     int
	username string
	password string
	from     string
	useTLS   bool
}

// New 构造邮件发送器。
func New(host string, port int, username, password, from string, useTLS bool) *Sender {
	return &Sender{
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     from,
		useTLS:   useTLS,
	}
}

// Host 返回 SMTP 主机，便于上层判断是否已配置。
func (s *Sender) Host() string { return s.host }

// Message 待发送邮件的载荷。
type Message struct {
	To      []string
	Subject string
	Text    string
	HTML    string
}

// Send 发送一封邮件。若 SMTP 主机未配置则返回错误，避免静默失败。
func (s *Sender) Send(msg Message) error {
	if s.host == "" {
		return fmt.Errorf("SMTP 主机未配置")
	}
	if err := ValidateAddresses(msg.To); err != nil {
		return err
	}

	e := email.NewEmail()
	e.From = s.from
	e.To = msg.To
	e.Subject = msg.Subject
	if msg.HTML != "" {
		e.HTML = []byte(msg.HTML)
	} else {
		e.Text = []byte(msg.Text)
	}

	addr := fmt.Sprintf("%s:%d", s.host, s.port)
	auth := s.buildAuth()

	if s.useTLS {
		return e.SendWithTLS(addr, auth, &tls.Config{ServerName: s.host})
	}
	return e.Send(addr, auth)
}

// buildAuth 构造 SMTP 认证器。用户名为空时返回 nil，匿名发送。
func (s *Sender) buildAuth() smtp.Auth {
	if s.username == "" && s.password == "" {
		return nil
	}
	return smtp.PlainAuth("", s.username, s.password, s.host)
}

// JoinRecipients 将多个收件人地址以逗号拼接，便于日志展示。
func JoinRecipients(addrs []string) string {
	return strings.Join(addrs, ", ")
}

// ValidateAddress 简单校验邮箱地址格式（包含 @ 且非空）。
func ValidateAddress(addr string) error {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return fmt.Errorf("邮箱地址为空")
	}
	if !strings.Contains(addr, "@") || strings.Count(addr, "@") != 1 {
		return fmt.Errorf("邮箱地址格式非法: %s", addr)
	}
	if strings.HasPrefix(addr, "@") || strings.HasSuffix(addr, "@") {
		return fmt.Errorf("邮箱地址格式非法: %s", addr)
	}
	return nil
}

// ValidateAddresses 批量校验收件人地址。
func ValidateAddresses(addrs []string) error {
	if len(addrs) == 0 {
		return fmt.Errorf("收件人为空")
	}
	for _, a := range addrs {
		if err := ValidateAddress(a); err != nil {
			return err
		}
	}
	return nil
}
