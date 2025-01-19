package train

import (
	"context"
	_ "embed"
	"github.com/DesolateYH/libary-yh-go/logger"
	jsoniter "github.com/json-iterator/go"
	"github.com/sourcegraph/conc/pool"
	"go.uber.org/zap"
	"sort"
	"sync"
	"time"
)

type Domain interface {
	ListAvailableIntermediateStationTicketDetails(ctx context.Context, args ListAvailableIntermediateStationTicketDetailsArgs) ([]AvailableIntermediateStationTicketDetails, error)
	ListCityStations() []CityStation
}

type domain struct {
	repository   Repository
	cityStations []CityStation
}

func (d *domain) ListCityStations() []CityStation {
	return d.cityStations
}

type ListAvailableIntermediateStationTicketDetailsArgs struct {
	FromStation string
	ToStation   string
	Date        time.Time
}

func (d *domain) ListAvailableIntermediateStationTicketDetails(ctx context.Context, args ListAvailableIntermediateStationTicketDetailsArgs) ([]AvailableIntermediateStationTicketDetails, error) {
	fromStation := args.FromStation
	toStation := args.ToStation

	var availableTicketDetails []AvailableIntermediateStationTicketDetails

	tickets, err := d.repository.ListTicketDetails(ListTicketsArgs{
		Date:        args.Date,
		FromStation: fromStation,
		ToStation:   toStation,
	})
	if err != nil {
		return nil, err
	}

	for _, ticket := range tickets {
		sequences, err := d.repository.ListStationSequences(ctx, ListStationSequencesArgs{
			TrainNo:     ticket.TrainNo,
			FromStation: ticket.BeginStation.ShortName,
			ToStation:   ticket.EndStation.ShortName,
			DepartDate:  args.Date,
		})
		if err != nil {
			return nil, err
		}

		enabledSequences := listEnabledSequences(sequences)

		ticketDetails, err := d.listIntermediateStationTicketDetails(ctx, listIntermediateStationTicketDetailsArgs{
			sequences: enabledSequences,
			date:      args.Date,
			trainNo:   ticket.TrainNo,
		})
		if err != nil {
			return nil, err
		}

		availableTicketDetails = append(availableTicketDetails, AvailableIntermediateStationTicketDetails{
			FromStation:   fromStation,
			ToStation:     toStation,
			TicketDetails: ticketDetails,
		})
	}

	return availableTicketDetails, nil
}

type listIntermediateStationTicketDetailsArgs struct {
	sequences []StationSequence
	date      time.Time
	trainNo   string
}

func (d *domain) listIntermediateStationTicketDetails(ctx context.Context, args listIntermediateStationTicketDetailsArgs) ([]TicketDetail, error) {
	var ticketDetails []TicketDetail

	if len(args.sequences) == 0 {
		return nil, nil
	}
	fromStation := args.sequences[0].StationShortName

	lock := sync.Mutex{}
	p := pool.New().WithMaxGoroutines(10)

	for i, sequence := range args.sequences {
		sequence := sequence
		p.Go(func() {
			if sequence.StationShortName == "" {
				logger.Get().Error("station name is empty", zap.Any("sequence", sequence))
				return
			}
			_ticketDetails, err := d.repository.ListTicketDetails(ListTicketsArgs{
				Date:        args.date,
				FromStation: fromStation,
				ToStation:   sequence.StationShortName,
			})
			if err != nil {
				logger.Get().Error("fail to list ticket details", zap.Error(err), zap.Any("sequence", sequence))
			}
			for _, t := range _ticketDetails {
				if t.TrainNo != args.trainNo {
					continue
				}
				if t.EndStation.ShortName != sequence.StationShortName {
					continue
				}
				if t.HaveSecondClass() {
					lock.Lock()
					t.sortFlag = i
					ticketDetails = append(ticketDetails, t)
					lock.Unlock()
				}
			}
		})
	}

	p.Wait()

	sort.Slice(ticketDetails, func(i, j int) bool {
		return i > j
	})

	return ticketDetails, nil
}

func listEnabledSequences(stationSequence []StationSequence) []StationSequence {
	sequences := make([]StationSequence, 0, len(stationSequence))
	for _, b := range stationSequence {
		if !b.IsEnabled {
			continue
		}
		sequences = append(sequences, b)
	}
	return sequences
}

//go:embed stations.json
var cityStationBytes []byte

func NewDomain(repository Repository) Domain {
	var cityStations []CityStation
	err := jsoniter.Unmarshal(cityStationBytes, &cityStations)
	if err != nil {
		panic(err)
	}
	return &domain{
		repository:   repository,
		cityStations: cityStations,
	}
}
