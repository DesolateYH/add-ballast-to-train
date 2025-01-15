package train

type listStationSequencesResp struct {
	Data struct {
		StationSequences []StationSequence `json:"data"`
	} `json:"data"`
}

type StationSequence struct {
	StationName      string `json:"station_name"`
	TrainClassName   string `json:"train_class_name,omitempty"`
	IsChina          string `json:"isChina"`
	ServiceType      string `json:"service_type,omitempty"`
	EndStationName   string `json:"end_station_name,omitempty"`
	StopoverTime     string `json:"stopover_time"`
	CountryCode      string `json:"country_code"`
	IsEnabled        bool   `json:"isEnabled"`
	CountryName      string `json:"country_name"`
	ArriveTime       string `json:"arrive_time"`
	StartStationName string `json:"start_station_name,omitempty"`
	StationTrainCode string `json:"station_train_code,omitempty"`
	StartTime        string `json:"start_time"`
	StationNo        string `json:"station_no"`

	StationShortName string
}
