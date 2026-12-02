package main

import (
	"log"
	"os"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/jeffreyhugh/toldyouso/pocketbase/hooks"
	"github.com/jeffreyhugh/toldyouso/pocketbase/middlewares"
)

func main() {
	app := pocketbase.New()

	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.Router.BindFunc(middlewares.SetCSP)

		se.Router.GET("/{path...}", apis.Static(os.DirFS("./static"), true))

		se.Router.GET("/trends", hooks.GetTrends)
		se.Router.POST("/api/send", hooks.PostTrends)

		return se.Next()
	})
	app.OnRecordEnrich("messages").BindFunc(hooks.AddChecksum)

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
