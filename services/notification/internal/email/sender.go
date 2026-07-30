package email

import (
	"bytes"
	"context"
	"fmt"

	"github.com/wneessen/go-mail"

	"github.com/antongolenev23/voltake-services/services/notification/internal/config"
	"github.com/antongolenev23/voltake-services/services/notification/internal/domain"
)

type Sender struct {
	host string
	port int

	user     string
	password string

	qr *QRGenerator
}

func NewSender(
	cfg *config.ConfigEmail,
) (*Sender, error) {

	return &Sender{

		host: cfg.Host,
		port: cfg.Port,

		user:     cfg.Username,
		password: cfg.Password,

		qr: NewQRGenerator(
			cfg.ConfirmURL,
		),
	}, nil
}

func (s *Sender) SendBookingCreated(
	ctx context.Context,
	data domain.BookingCreatedPayload,
) error {

	qrBytes, err := s.qr.Generate(
		data.BookingID.String(),
	)

	if err != nil {
		return fmt.Errorf(
			"generate qr: %w",
			err,
		)
	}

	html, err := renderBookingTemplate(
		data,
	)

	if err != nil {
		return fmt.Errorf(
			"render template: %w",
			err,
		)
	}

	return s.send(
		ctx,
		data.Email,
		html,
		qrBytes,
	)
}

func (s *Sender) send(
	ctx context.Context,
	to string,
	html string,
	qr []byte,
) error {

	msg := mail.NewMsg()

	if err := msg.From(s.user); err != nil {
		return err
	}

	if err := msg.To(to); err != nil {
		return err
	}

	msg.Subject("Подтверждение бронирования")
	msg.SetBodyString(mail.TypeTextHTML, html)

	// Встраиваем QR в письмо
	err := msg.EmbedReader(
		"qrcode.png",
		bytes.NewReader(qr),
		mail.WithFileContentType("image/png"),
		mail.WithFileContentID("qrcode"),
	)
	if err != nil {
		return err
	}

	client, err := mail.NewClient(
		s.host,
		mail.WithPort(s.port),
		mail.WithSMTPAuth(mail.SMTPAuthPlain),
		mail.WithUsername(s.user),
		mail.WithPassword(s.password),
		mail.WithTLSPortPolicy(mail.TLSMandatory),
	)

	if err != nil {
		return err
	}

	return client.DialAndSendWithContext(ctx, msg)
}
