package train

type AvailableIntermediateStationTicketDetails struct {
	FromStation   string
	ToStation     string
	TicketDetails []TicketDetail
}

type CityStation struct {
	City         string `json:"city"`
	Code         string `json:"code"`
	CityTrain    string `json:"cityTrain"`
	CityTrainPin string `json:"cityTrainPin"`
}
