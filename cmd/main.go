package main

import (
	"fizync/internal/service"
	"log"
	"os"

	kService "github.com/kardianos/service"
)

func main() {
	svcConfig := &kService.Config{
		Name:        "FiSync",
		DisplayName: "FiSync",
		Description: "Synchronizes files between a local directory and Azure Blob Storage.",
	}

	prg := service.NewAzureSyncService()

	s, err := kService.New(prg, svcConfig)
	if err != nil {
		log.Fatal(err)
	}

	logger, err := s.Logger(nil)
	if err != nil {
		log.Fatal(err)
	}

	prg.Logger = logger

	if len(os.Args) > 1 {
		cmd := os.Args[1]
		switch cmd {
		case "install":
			err = s.Install()
			if err != nil {
				log.Fatal(err)
			}
			log.Println("Service installed.")
			return

		case "uninstall":
			err = s.Uninstall()
			if err != nil {
				log.Fatal(err)
			}
			log.Println("Service uninstalled.")
			return

		case "start":
			err = s.Start()
			if err != nil {
				log.Fatal(err)
			}
			log.Println("Service started.")
			return

		case "stop":
			err = s.Stop()
			if err != nil {
				log.Fatal(err)
			}
			log.Println("Service stopped.")
			return

		case "restart":
			err = s.Restart()
			if err != nil {
				log.Fatal(err)
			}
			log.Println("Service restarted.")
			return
		}
	}

	if err := s.Run(); err != nil {
		logger.Error(err)
	}
}
