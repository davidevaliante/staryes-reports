package env

import (
	"fmt"
	"os"
	"strconv"
)

type EnvContainer struct {
	StaryesUser string
	IdPv        int
	Port        string
}

var Env *EnvContainer

func Read() error {
	// Get environment variables
	staryesUser := os.Getenv("STARYES_USER")
	idPvStr := os.Getenv("ID_PV")
	port := os.Getenv("PORT")

	if staryesUser == "" {
		return fmt.Errorf("STARYES_USER must be set")
	}

	// ID_PV is optional, 0 means all the points of sale
	idPv := 0
	if idPvStr != "" {
		var err error
		idPv, err = strconv.Atoi(idPvStr)
		if err != nil {
			return fmt.Errorf("ID_PV must be a number: %v", err)
		}
	}

	env := &EnvContainer{
		StaryesUser: staryesUser,
		IdPv:        idPv,
		Port:        port,
	}

	Env = env

	return nil
}
