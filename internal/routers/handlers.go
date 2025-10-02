package routers

import (
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func parseFromPath(r *http.Request, str string) (int, error) {
	vars := mux.Vars(r)
	id := vars[str]

	idInt, err := strconv.Atoi(id)
	if err != nil {
		return 0, err
	}

	return idInt, err
}