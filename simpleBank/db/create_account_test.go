package db

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCreateAccount(t *testing.T) {

	// Test function to check createaccount function

	owner := "John Doe"
	createdAt := time.Now()
	countryCode := int32(1)
	balance := int64(1000)

	fmt.Println("Creating account with params:", owner, createdAt, countryCode, balance)
	account, err := testQueries.CreateAccount(context.Background(), owner, createdAt, countryCode, balance)

	require.NoError(t, err)
	require.NotEmpty(t, account)
	require.Equal(t, owner, account.Owner)
	require.Equal(t, countryCode, account.CountryCode)
	require.Equal(t, balance, account.Balance)
	require.NotZero(t, account.ID)
	// require.WithinDuration(t, createdAt, account.CreatedAt, time.Second)
	fmt.Println("Account created successfully:", account)
	require.NotEmpty(t, account.ID)
	fmt.Println("Account ID:", account.ID)
	require.NotEmpty(t, account.CreatedAt)
	fmt.Println("Account Created At:", account.CreatedAt)

}
