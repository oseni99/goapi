package tools

import "time"

type mockDB struct{}

var mockLoginDetails = map[string]LoginDetails{
	"james": {
		AuthToken: "123ABC",
		Username:  "james",
	},
	"john": {
		AuthToken: "456DEF",
		Username:  "john",
	},
	"jane": {
		AuthToken: "789GHI",
		Username:  "jane",
	},
	"joe": {
		AuthToken: "012JKL",
		Username:  "joe",
	},
}

var mockCoinDetails = map[string]CoinDetails{
	"james": {
		Coins:    100,
		Username: "james",
	},
	"john": {
		Coins:    200,
		Username: "john",
	},
	"jane": {
		Coins:    300,
		Username: "jane",
	},
	"joe": {
		Coins:    400,
		Username: "joe",
	},
}

func (d *mockDB) GetUserLoginDetails(username string) *LoginDetails {
	// having to simulate a db call here
	time.Sleep(time.Second * 1)
	clientData, ok := mockLoginDetails[username]
	if !ok {
		return nil
	}
	return &clientData
}

func (d *mockDB) GetUserCoins(username string) *CoinDetails {
	time.Sleep(time.Second * 1)
	clientData, ok := mockCoinDetails[username]
	if !ok {
		return nil
	}
	return &clientData
}

func (d *mockDB) SetupDatabase() error {
	// this is a mock db so it just returns nil
	return nil
}
