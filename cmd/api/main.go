package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/oseni99/goapi/internal/handlers"
	"github.com/sirupsen/logrus"
)

func main() {

	log := logrus.New()
	r := chi.NewRouter()
	handlers.Handler(r)
	log.SetReportCaller(true)
	log.Info("starting server..")
	fmt.Println(`
				______     ______        ______     ______   __    
				/\  ___\   /\  __ \      /\  __ \   /\  == \ /\ \   
				\ \ \__ \  \ \ \/\ \     \ \  __ \  \ \  _-/ \ \ \  
				\ \_____\  \ \_____\     \ \_\ \_\  \ \_\    \ \_\ 
				\/_____/   \/_____/      \/_/\/_/   \/_/     \/_/ `)
	err := http.ListenAndServe("localhost:8000", r)
	if err != nil {
		log.Error(err)
	}
}
