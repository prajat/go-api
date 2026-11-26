package tools

import "time"

type mockDB struct{}

var mockLoginDetails = map[string]LoginDetails{
	"rajat": {
		AuthToken: "123ABC",
		Username:  "rajat",
	},
	"lokesh": {
		AuthToken: "456DEF",
		Username:  "lokesh",
	},
	"prachi": {
		AuthToken: "789GHI",
		Username:  "prachi",
	},
}

var mockCoinDetails = map[string]CoinDetails{
	"rajat": {
		Coins:    100,
		Username: "rajat",
	},
	"lokesh": {
		Coins:    200,
		Username: "lokesh",
	},
	"prachi": {
		Coins:    500,
		Username: "prachi",
	},
}

func (d *mockDB) GetUserLoginDetails(username string) *LoginDetails {
	// Simulate DB Call
	time.Sleep(time.Second * 1)

	clientData := LoginDetails{}
	clientData, ok := mockLoginDetails[username]
	if !ok {
		return nil
	}

	return &clientData
}

func (d *mockDB) GetUserCoins(username string) *CoinDetails {
	// Simulate DB call
	time.Sleep(time.Second * 1)

	clientData := CoinDetails{}
	clientData, ok := mockCoinDetails[username]
	if !ok {
		return nil
	}

	return &clientData
}

func (d *mockDB) SetupDatabase() error {
	return nil
}
