package main

import (
	"add-ballast-to-train/train"
	"github.com/DesolateYH/libary-yh-go/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
)

const cookie = "_uab_collina=173667917980322795824366; JSESSIONID=93BB317CBE7D432B68F56FB9587F0C7B; BIGipServerotn=1574502666.24610.0000; BIGipServerpassport=803733770.50215.0000; guidesStatus=off; highContrastMode=defaltMode; cursorStatus=off; route=495c805987d0f5c8c84b14f60212447d; _jc_save_fromStation=%u798F%u5DDE%2CFZS; _jc_save_fromDate=2025-01-12; _jc_save_toDate=2025-01-12; _jc_save_wfdc_flag=dc; _jc_save_toStation=%u5317%u4EAC%2CBJP"

var (
	repository = train.NewRepository(cookie)
	domain     = train.NewDomain(repository)
)

func main() {
	run()
}

func run() {
	router := gin.Default()

	router.Use(corsMiddleware())

	router.GET("/v1/available-ticket-details", listAvailableTicketDetails)

	router.Run(":9000")
}

type listAvailableTicketDetailsQuery struct {
	FromStation string `form:"from_station"`
	ToStation   string `form:"to_station"`
}

func listAvailableTicketDetails(c *gin.Context) {
	ctx := c.Request.Context()

	var q listAvailableTicketDetailsQuery
	err := c.ShouldBindQuery(&q)
	if err != nil {
		logger.Get().Error("err:", zap.Error(err))
		c.Error(err)
		return
	}

	availableTicketDetail, err := domain.ListAvailableIntermediateStationTicketDetails(ctx, q.FromStation, q.ToStation)
	if err != nil {
		logger.Get().Error("err:", zap.Error(err))
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, availableTicketDetail)
}
