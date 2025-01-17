package train

import (
	"context"
	"github.com/DesolateYH/libary-yh-go/logger"
	"github.com/panjf2000/ants/v2"
	"go.uber.org/zap"
	"sync"
	"time"
)

type Domain interface {
	ListAvailableIntermediateStationTicketDetails(ctx context.Context, fromStation, toStation string) ([]AvailableIntermediateStationTicketDetails, error)
}

type domain struct {
	repository Repository
}

func NewDomain(repository Repository) Domain {
	return &domain{repository: repository}
}

func (d *domain) ListAvailableIntermediateStationTicketDetails(ctx context.Context, fromStation, toStation string) ([]AvailableIntermediateStationTicketDetails, error) {
	var availableTicketDetails []AvailableIntermediateStationTicketDetails

	date := time.Now().AddDate(0, 0, 0)
	tickets, err := d.repository.ListTicketDetails(ListTicketsArgs{
		Date:        date,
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
			DepartDate:  date,
		})
		if err != nil {
			return nil, err
		}

		enabledSequences := listEnabledSequences(sequences)

		ticketDetails, err := d.listIntermediateStationTicketDetails(ctx, listIntermediateStationTicketDetailsArgs{
			sequences: enabledSequences,
			date:      date,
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

	wg := sync.WaitGroup{}
	p, _ := ants.NewPool(10)
	defer p.Release()
	lock := sync.Mutex{}

	for _, sequence := range args.sequences {
		sequence := sequence
		wg.Add(1)
		err := p.Submit(func() {
			defer wg.Done()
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
				if t.HaveSecondClass() {
					lock.Lock()
					ticketDetails = append(ticketDetails, t)
					lock.Unlock()
				}
			}
		})
		if err != nil {
			return nil, err
		}
	}

	wg.Wait()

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
