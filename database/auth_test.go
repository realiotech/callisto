package database_test

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	authttypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	"github.com/forbole/callisto/v4/types"

	dbtypes "github.com/forbole/callisto/v4/database/types"
)

func (suite *DbTestSuite) TestSaveAccount() {
	address, err := sdk.AccAddressFromBech32("realio140xsjjg6pwkjp0xjz8zru7ytha60l5aessh44y")
	suite.Require().NoError(err)

	account := authttypes.NewBaseAccountWithAddress(address)

	// ------------------------------
	// --- Save the data
	// ------------------------------

	err = suite.database.SaveAccounts([]types.Account{types.NewAccount(account.Address)})
	suite.Require().NoError(err)

	err = suite.database.SaveAccounts([]types.Account{types.NewAccount(account.Address)})
	suite.Require().NoError(err, "double account insertion should not insert and returns no error")

	// ------------------------------
	// --- Verify the data
	// ------------------------------

	// Accounts row
	var accountRows []dbtypes.AccountRow
	err = suite.database.Sqlx.Select(&accountRows, `SELECT * FROM account`)
	suite.Require().NoError(err)
	suite.Require().Len(accountRows, 1, "account table should contain only one row")

	expectedAccountRow := dbtypes.NewAccountRow("realio140xsjjg6pwkjp0xjz8zru7ytha60l5aessh44y")
	suite.Require().True(expectedAccountRow.Equal(accountRows[0]))
}

func (suite *DbTestSuite) TestBigDipperDb_GetAccounts() {
	// Insert the data
	queries := []string{
		`INSERT INTO account (address) VALUES ('realio1ltzt0z992ke6qgmtjxtygwzn36km4cy634fu03')`,
		`INSERT INTO account (address) VALUES ('realio1re6zjpyczs0w7flrl6uacl0r4teqtyg6rd8cvf')`,
		`INSERT INTO account (address) VALUES ('realio1eg47ue0l85lzkfgc4leske6hcah8cz3q589ccs')`,
		`INSERT INTO account (address) VALUES ('realio1495ghynrns8sxfnw8mj887pgh0c9z6c4k4jg8r')`,
		`INSERT INTO account (address) VALUES ('realio18fzr6adp3gjw43xu62vfhg248lepfwpfx5kq3p')`,
	}

	for _, query := range queries {
		_, err := suite.database.SQL.Exec(query)
		suite.Require().NoError(err)
	}

	// Get the data
	accounts, err := suite.database.GetAccounts()
	suite.Require().NoError(err)

	// Verify the get
	expectedAccs := []string{
		"realio1ltzt0z992ke6qgmtjxtygwzn36km4cy634fu03",
		"realio1re6zjpyczs0w7flrl6uacl0r4teqtyg6rd8cvf",
		"realio1eg47ue0l85lzkfgc4leske6hcah8cz3q589ccs",
		"realio1495ghynrns8sxfnw8mj887pgh0c9z6c4k4jg8r",
		"realio18fzr6adp3gjw43xu62vfhg248lepfwpfx5kq3p",
	}

	for index, acc := range expectedAccs {
		suite.Require().Equal(acc, accounts[index])
	}
}
