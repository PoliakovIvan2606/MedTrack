package main

import (
	"errors"
	"fmt"
	"log"
)

func main() {
	if err := usecase(); err != nil {
		if errors.Is(err, errRepo) {
			fmt.Println(err)
			log.Fatal(err)
		}
	}
}

func usecase() error {
	const op = "usecase.User.usecase"
	if err := repo(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

var errRepo = errors.New("repo error")

func repo() error {
	const op = "repo.User.repo"

	return fmt.Errorf("%s: %w", op, errRepo)
}