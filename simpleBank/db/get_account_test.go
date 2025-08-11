package db

import (
	"context"
	"fmt"

	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Get_Account(t *testing.T) {

	//this is a test function to get account function

	accountid := int32(2)
	fmt.Println("Getting account with ID:", accountid)
	account, err := testQueries.GetAccount(context.Background(), accountid)
	require.NoError(t, err)
	require.NotEmpty(t, account)
	require.Equal(t, accountid, account.ID)
	fmt.Println("Account retrieved successfully:", account)
	require.NotEmpty(t, account.Owner)
	require.NotEmpty(t, account.CreatedAt)
	fmt.Println("Account Owner:", account.Owner)

	require.NotEmpty(t, account.CountryCode)
	fmt.Println("Account Country Code:", account.CountryCode)
	require.NotEmpty(t, account.Balance)
	fmt.Println("Account Balance:", account.Balance)

}
