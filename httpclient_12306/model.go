package httpclient_12306

type ListTicketResponseBody struct {
	Httpstatus int    `json:"httpstatus"`
	Data       Data   `json:"data"`
	Messages   string `json:"messages"`
	Status     bool   `json:"status"`
}

func (l *ListTicketResponseBody) getTicketDetail() string {
	return ""
}

type Data struct {
	Result []string          `json:"result"`
	Flag   string            `json:"flag"`
	Level  string            `json:"level"`
	Map    map[string]string `json:"map"`
}

type TicketDetail struct {
	TrainNo      string
	Status       string
	BeginStation Station
	EndStation   Station
}

type Station struct {
	ShortName   string
	Name        string
	ArrivalTime string
}
