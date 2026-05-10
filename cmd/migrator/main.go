package main

import (
	"filip-mail-migrator/internal/config"
	"fmt"
	"log"
)

func main() {
	log.Printf("Startujemy migrator poczty...")
	cfg, err := config.LoadConfig("./config.json")
	if err != nil {
		log.Fatalf("Błąd otwirania pliku config. Zakończenie programu. Error: %v\n", err)
	}

	fmt.Printf("%v\n", cfg)
}
