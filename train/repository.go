package train

import (
	"add-ballast-to-train/myerrors"
	"context"
	"encoding/json"
	"fmt"
	"github.com/DesolateYH/libary-yh-go/httpclient"
	"github.com/pkg/errors"
	"net/http"
	"strings"
	"time"
)

type Repository interface {
	ListTicketDetails(args ListTicketsArgs) ([]TicketDetail, error)
	ListStationSequences(ctx context.Context, args ListStationSequencesArgs) ([]StationSequence, error)
}

type repository struct {
	stationShortNameMap map[string]string
	cookie              string
}

func NewRepository(cookie string) Repository {
	stationShortNameMap := make(map[string]string, 5000)
	_ = json.Unmarshal(stationShortnameBytes, &stationShortNameMap)
	return &repository{cookie: cookie, stationShortNameMap: stationShortNameMap}
}

type ListStationSequencesArgs struct {
	TrainNo     string
	FromStation string
	ToStation   string
	DepartDate  time.Time
}

const listStationSequencesURL = "https://kyfw.12306.cn/otn/czxx/queryByTrainNo?train_no=%s&from_station_telecode=%s&to_station_telecode=%s&depart_date=%s"

func (r *repository) ListStationSequences(ctx context.Context, args ListStationSequencesArgs) ([]StationSequence, error) {
	header := map[string]string{
		"Cookie": r.cookie,
	}
	url := fmt.Sprintf(listStationSequencesURL, args.TrainNo, args.FromStation, args.ToStation, formatDate(args.DepartDate))
	code, body, err := httpclient.MakeRequest(http.MethodGet, url, header, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	if code != http.StatusOK {
		return nil, errors.Wrap(myerrors.NonExpectHttpStatusCode, string(body))
	}
	var resp listStationSequencesResp
	err = json.Unmarshal(body, &resp)
	if err != nil {
		return nil, errors.Wrap(err, string(body))
	}

	seq := r.fillStationShortName(resp.Data.StationSequences)

	return seq, nil
}

func (r *repository) fillStationShortName(sequences []StationSequence) []StationSequence {
	fillStationShortnameSeq := make([]StationSequence, 0, len(sequences))
	for _, s := range sequences {
		seq := s
		shortName := r.stationShortNameMap[seq.StationName]
		seq.StationShortName = shortName
		fillStationShortnameSeq = append(fillStationShortnameSeq, seq)
	}
	return fillStationShortnameSeq
}

const listTicketsURL = "https://kyfw.12306.cn/otn/leftTicket/queryG?leftTicketDTO.train_date=%s&leftTicketDTO.from_station=%s&leftTicketDTO.to_station=%s&purpose_codes=ADULT"

type ListTicketsArgs struct {
	Date        time.Time
	FromStation string
	ToStation   string
}

func (r *repository) ListTicketDetails(args ListTicketsArgs) ([]TicketDetail, error) {
	formatTime := formatDate(args.Date)
	requestURL := fmt.Sprintf(listTicketsURL, formatTime, args.FromStation, args.ToStation)
	header := map[string]string{
		"Cookie": r.cookie,
	}
	code, body, err := httpclient.MakeRequest(http.MethodGet, requestURL, header, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	if code != http.StatusOK {
		return nil, errors.Wrap(myerrors.NonExpectHttpStatusCode, string(body))
	}
	var resp ListTicketResponseBody
	err = json.Unmarshal(body, &resp)
	if err != nil {
		return nil, errors.Wrap(err, string(body))
	}

	shortnameMap := resp.Data.Map

	ticketDetails := make([]TicketDetail, 0, len(resp.Data.Result))
	for _, result := range resp.Data.Result {
		ss := strings.Split(result, "|")
		ticketDetails = append(ticketDetails, TicketDetail{
			TrainNo:   ss[2],
			TrainName: ss[3],
			Status:    ss[11],
			Seat: Seat{
				HaveSecondClass: haveSecondClass(ss[30]),
			},
			BeginStation: Station{
				ShortName:   ss[6],
				Name:        shortnameMap[ss[6]],
				ArrivalTime: ss[8],
			},
			EndStation: Station{
				ShortName:   ss[7],
				Name:        shortnameMap[ss[7]],
				ArrivalTime: ss[9],
			},
		})
	}
	return ticketDetails, nil
}
