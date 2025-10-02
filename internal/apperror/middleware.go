package apperror

import (
	"errors"
	"net/http"
)

type appHandler func(http.ResponseWriter, *http.Request) error

func Middleware(h appHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-type", "application/json")
		var appErr *AppError
		if err := h(w, r); err != nil {
			if errors.As(err, &appErr) {
				switch appErr.Code {
				case "NS-000010": // not found
					w.WriteHeader(http.StatusNotFound)
				case "NS-000004": // validation
					w.WriteHeader(http.StatusUnprocessableEntity) // 422
				case "NS-000002": // bad request (decode)
					w.WriteHeader(http.StatusBadRequest)
				case "NS-000005":
					w.WriteHeader(http.StatusUnprocessableEntity)
				default:
					w.WriteHeader(http.StatusBadRequest)
				}
				w.Write(appErr.Marshal())
				return
			}
			// неизвестная ошибка
			w.WriteHeader(http.StatusInternalServerError)
			// w.Write(systemError(err.Error()).Marshal())
			w.Write(systemError().Marshal())
		}
	}
}