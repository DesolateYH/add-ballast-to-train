package train

type ListTicketResponseBody struct {
	HttpStatus int    `json:"httpstatus"`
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
	TrainName    string
	Status       string
	BeginStation Station
	EndStation   Station
	Seat         Seat

	sortFlag int
}

func (t TicketDetail) GetBeginStationName() string {
	return t.BeginStation.Name
}

func (t TicketDetail) GetEndStationName() string {
	return t.EndStation.Name
}

func (t TicketDetail) HaveSecondClass() bool {
	return t.Seat.HaveSecondClass
}

type Seat struct {
	HaveSecondClass bool
}

type Station struct {
	ShortName   string
	Name        string
	ArrivalTime string
}

func haveSecondClass(rawData string) bool {
	if rawData == "有" {
		return true
	}
	return false
}
