package emailService

// Outlook implements emailService.EMail interface
type Outlook struct{}

func (o *Outlook) Send(data string) bool {
	// Logic gửi email qua Outlook
	return true
}
