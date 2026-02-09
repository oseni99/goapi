package tools

import "github.com/sirupsen/logrus"

type LoginDetails struct {
	AuthToken string
	Username  string
}

type CoinDetails struct {
	Coins    int64
	Username string
}

type DatabaseInterface interface {
	GetUserLoginDetails(username string) *LoginDetails
	GetUserCoins(username string) *CoinDetails
	SetupDatabase() error
}

func NewDatabase() (DatabaseInterface, error) {
	var database DatabaseInterface = &mockDB{}
	if err := database.SetupDatabase(); err != nil {
		logrus.Error(err)
		return nil, err
	}
	return database, nil
}
