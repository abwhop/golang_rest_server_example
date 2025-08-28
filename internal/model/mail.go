package model

type IncomingMessage struct {
	Subject        string `json:"subject"`
	Body           string `json:"body"`
	FromSystemName string `json:"fromSystemName"`
	ToUserName     string `json:"toUserName"`
}

type MailMessage struct {
	Subject   string `json:"subject"`
	Body      string `json:"body"`
	FromEmail string `json:"fromEmail"`
	FromName  string `json:"fromName"`
	ToName    string `json:"toName,omitempty"`
	ToEmail   string `json:"toEmail"`
}
