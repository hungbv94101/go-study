package emailService

// Gmail implements emailService.EMail interface
type Gmail struct{}

func (g *Gmail) Send(data string) bool {
	// Logic gửi email qua Gmail
	return true
}
