package email

import (
	"bytes"
	"html/template"

	"github.com/antongolenev23/voltake-services/services/notification/internal/domain"
)

const bookingCreatedTemplate = `
<html>

<body>

<h2>
	Бронирование успешно создано
</h2>


<p>
	Ваша зарядная сессия:
</p>


<p>
	<b>Начало:</b> {{.StartTime}}
</p>


<p>
	<b>Окончание:</b> {{.EndTime}}
</p>


<p>
	Отсканируйте QR-код при прибытии:
</p>


<img src="cid:qrcode" alt="QR Code">


</body>

</html>
`

func renderBookingTemplate(
	data domain.BookingCreatedPayload,
) (string, error) {

	tmpl, err := template.New(
		"booking",
	).Parse(
		bookingCreatedTemplate,
	)

	if err != nil {
		return "", err
	}

	var buf bytes.Buffer

	err = tmpl.Execute(
		&buf,
		data,
	)

	if err != nil {
		return "", err
	}

	return buf.String(), nil
}
