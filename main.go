package main

import (
	"add-ballast-to-train/httpclient_12306"
	"fmt"
	"github.com/DesolateYH/libary-yh-go/logger"
	"go.uber.org/zap"
	"time"
)

const cookie = "_uab_collina=170988487188063284151342; JSESSIONID=B1D022D40065D06376AFCF9D9D8F23AD; guidesStatus=off; highContrastMode=defaltMode; cursorStatus=off; BIGipServerpassport=803733770.50215.0000; route=495c805987d0f5c8c84b14f60212447d; BIGipServerotn=1540948234.24610.0000; _jc_save_fromStation=%u676D%u5DDE%2CHZH; _jc_save_toStation=%u5317%u4EAC%2CBJP; _jc_save_fromDate=2024-03-11; _jc_save_toDate=2024-03-10; _jc_save_wfdc_flag=dc"

func main() {
	client := httpclient_12306.NewClient(cookie)
	date := time.Now()
	tickets, err := client.ListTickets(httpclient_12306.ListTicketsArgs{
		Date:        date,
		FromStation: "HZH",
		ToStation:   "BJP",
	})
	if err != nil {
		logger.Get().Error("list tickets failed", zap.Error(err))
	}
	for _, ticket := range tickets {
		fmt.Println(ticket)
	}
}
