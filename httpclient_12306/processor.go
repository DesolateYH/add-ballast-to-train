package httpclient_12306

import (
	"add-ballast-to-train/myerrors"
	"encoding/json"
	"fmt"
	"github.com/DesolateYH/libary-yh-go/httpclient"
	"github.com/pkg/errors"
	"net/http"
	"strings"
	"time"
)

type Client interface {
	ListTickets(args ListTicketsArgs) ([]string, error)
}

type client struct {
	cookie string
}

func NewClient(cookie string) Client {
	return &client{cookie: cookie}
}

// const listTicketsURL = "https://kyfw.12306.c/**/n/otn/leftTicket/query?leftTicketDTO.train_date=2024-03-08&leftTicketDTO.from_station=HZH&leftTicketDTO.to_station=BJP&purpose_codes=ADULT"
const listTicketsURL = "https://kyfw.12306.cn/otn/leftTicket/query?leftTicketDTO.train_date=%s&leftTicketDTO.from_station=%s&leftTicketDTO.to_station=%s&purpose_codes=ADULT"

type ListTicketsArgs struct {
	Date        time.Time
	FromStation string
	ToStation   string
}

func (c *client) ListTickets(args ListTicketsArgs) ([]string, error) {
	formatTime := args.Date.Format(time.DateOnly)
	requestURL := fmt.Sprintf(listTicketsURL, formatTime, args.FromStation, args.ToStation)
	header := map[string]string{
		"Cookie": c.cookie,
	}
	code, body, err := httpclient.MakeRequest(http.MethodGet, requestURL, header, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	if code != http.StatusOK {
		return nil, errors.WithStack(myerrors.NonExpectHttpStatusCode)
	}
	var resp ListTicketResponseBody
	err = json.Unmarshal(body, &resp)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	ticketDetails := make([]TicketDetail, 0, len(args.Date))
	for _, result := range resp.Data.Result {
		ss := strings.Split(result, "|")
		ti
	}
	return nil, nil
}
