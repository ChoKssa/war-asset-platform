package notify

import (
	"context"
	"fmt"

	"github.com/ChoKssa/war-asset/internal/xerrors"
	"github.com/mailgun/mailgun-go/v4"
)

type Mailgun struct {
	APIKey  string
	Domain  string
	From    string
	Mailgun *mailgun.MailgunImpl
}

func NewMailgun(apiKey, domain, from string) *Mailgun {
	mail := mailgun.NewMailgun(domain, apiKey)

	mail.SetAPIBase(mailgun.APIBaseEU)
	return &Mailgun{
		APIKey:  apiKey,
		Domain:  domain,
		From:    from,
		Mailgun: mail,
	}
}

func (m *Mailgun) SendOTP(ctx context.Context, toEmail, code string) error {
	text := fmt.Sprintf("Your login code is: %s\n\nThis code expires soon.", code)
	message := mailgun.NewMessage(m.From, "Your login code", text, toEmail)

	mes, id, err := m.Mailgun.Send(ctx, message)
	if err != nil {
		return xerrors.Wrap(xerrors.ServerErr, "failed to send OTP email", err)
	}
	fmt.Printf("Message sent: %s, ID: %s\n", mes, id)
	return nil
}
