package email

import (
	"github.com/skip2/go-qrcode"
)

type QRGenerator struct {
	baseURL string
}

func NewQRGenerator(
	baseURL string,
) *QRGenerator {

	return &QRGenerator{
		baseURL: baseURL,
	}
}

func (q *QRGenerator) Generate(
	bookingID string,
) ([]byte, error) {

	url := q.baseURL + "/booking/" + bookingID + "/confirm"

	return qrcode.Encode(
		url,
		qrcode.Medium,
		256,
	)
}
