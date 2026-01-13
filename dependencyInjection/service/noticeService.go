package emailService

type ConsoleNotice struct{}

func (c *ConsoleNotice) Notice(data string) string {
	return "🔔 NOTICE: " + data
}
