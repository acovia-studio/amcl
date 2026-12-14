package app

import (
	"context"
	"fmt"
	"time"

	"acovia.net/amcl/internal/core"
)

func (a *App) AddOfflineAccount(name string) (AccountView, error) {
	account, err := core.NewOfflineAccount(name)
	if err != nil {
		return AccountView{}, err
	}
	saved, err := a.Store.AddAccount(account)
	if err != nil {
		return AccountView{}, err
	}
	return a.accountView(saved), nil
}

func (a *App) accountView(account core.Account) AccountView {
	return newAccountView(account, a.Store.DefaultAccountID())
}

func (a *App) StartMicrosoftLogin(clientID string) (*Job, error) {
	clientID = a.Client.MicrosoftClientID(clientID)
	if clientID == "" {
		return nil, fmt.Errorf("Microsoft client ID is not configured. Add an Azure public client ID in Settings.")
	}
	return a.Jobs.Start("login", "Microsoft", "", func(ctx context.Context, job *Job) (any, error) {
		job.Update("device-code", "Requesting a device code from Microsoft")
		code, err := a.Client.BeginMicrosoftLogin(ctx, clientID)
		if err != nil {
			return nil, err
		}
		job.SetDeviceCode(code)
		job.Update("waiting", "Complete the Microsoft sign-in in your browser")
		account, err := a.Client.CompleteMicrosoftLogin(ctx, clientID, code, func(message string) {
			job.Update("waiting", message)
		})
		if err != nil {
			return nil, err
		}
		saved, err := a.Store.AddAccount(*account)
		if err != nil {
			return nil, err
		}
		job.Log(fmt.Sprintf("Signed in as Microsoft account %s", saved.Name))
		return a.accountView(saved), nil
	}), nil
}

func (a *App) RefreshMicrosoft(ctx context.Context, account core.Account) (core.Account, error) {
	clientID := a.Client.MicrosoftClientID("")
	if clientID == "" {
		return account, fmt.Errorf("Microsoft client ID is not configured; cannot refresh the sign-in")
	}
	fresh, err := a.Client.RefreshMicrosoftAccount(ctx, account, clientID)
	if err != nil {
		return account, err
	}
	saved, err := a.Store.AddAccount(*fresh)
	if err != nil {
		return account, err
	}
	return saved, nil
}

func (a *App) SelectAccount(instance *core.Instance, accountID string) (core.Account, error) {
	if accountID == "" && instance != nil {
		accountID = instance.AccountID
	}
	if accountID == "" {
		accountID = a.Store.DefaultAccountID()
	}
	if accountID == "" {
		return core.Account{}, fmt.Errorf("No account yet. Add an offline account or sign in with Microsoft first.")
	}
	account, err := a.Store.Account(accountID)
	if err != nil {
		return core.Account{}, err
	}
	if account.Type == core.AccountMicrosoft && (account.AccessToken == "" || account.Expired(time.Now())) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		account, err = a.RefreshMicrosoft(ctx, account)
		if err != nil {
			return core.Account{}, err
		}
	}
	return account, nil
}
