package middleware

import (
	"errors"
	"net/http"

	"github.com/oseni99/goapi/api"
	"github.com/oseni99/goapi/internal/tools"
	"github.com/sirupsen/logrus"
)

var UnAuthorizedError = errors.New("Invalid username or token")

func Authorization(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		username := r.URL.Query().Get("username")
		token := r.Header.Get("Authorization")
		var err error

		if username == "" || token == "" {
			logrus.Error(UnAuthorizedError)
			api.UnAuthorizedErrorHandler(w, UnAuthorizedError)
			return
		}
		// create that pointer to my db interface
		// var database tools.DatabaseInterface
		database, err := tools.NewDatabase()
		if err != nil {
			api.InternalErrorHandler(w)
			return
		}

		// var loginDetails tools.LoginDetails
		loginDetails := database.GetUserLoginDetails(username)

		if loginDetails == nil || (token != (loginDetails).AuthToken) {
			logrus.Error(UnAuthorizedError)
			api.RequestErrorHandler(w, UnAuthorizedError)
			return
		}

		next.ServeHTTP(w, r)
	})
}
