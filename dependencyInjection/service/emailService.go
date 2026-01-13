package emailService

// 1. Interface cho email
type EMail interface {
	Send(data string) bool
}

type Notice interface {
	Notice(data string) string
}

// EmailService struct
type EmailService struct {
	emailClient EMail
	notice      Notice
}

func NewEmailWithDI(client EMail, notice Notice) *EmailService {
	return &EmailService{
		emailClient: client,
		notice:      notice,
	}
}

func (service *EmailService) SendEmail(data string) bool {
	// send email
	result := service.emailClient.Send(data)
	return result
}

func (service *EmailService) SendNotice(data string) string {
	// Tạo notice
	noticeMsg := service.notice.Notice("Email được gửi: " + data)
	return noticeMsg
}
