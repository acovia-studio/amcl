package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const oauthScope = "XboxLive.signin offline_access"

type DeviceCode struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
	Message         string `json:"message,omitempty"`
}

func isValidMicrosoftClientID(value string) bool {
	value = strings.TrimSpace(value)
	if value == minecraftClientID {
		return true
	}
	if len(value) != 36 {
		return false
	}
	for index, char := range value {
		switch index {
		case 8, 13, 18, 23:
			if char != '-' {
				return false
			}
		default:
			if !((char >= '0' && char <= '9') || (char >= 'a' && char <= 'f') || (char >= 'A' && char <= 'F')) {
				return false
			}
		}
	}
	return true
}

type microsoftFlow struct {
	clientID      string
	deviceCodeURL string
	tokenURL      string
	scope         string
	legacy        bool
}

func microsoftFlowFor(clientID string) microsoftFlow {
	if clientID == minecraftClientID {
		return microsoftFlow{
			clientID:      clientID,
			deviceCodeURL: MicrosoftLegacyDeviceCodeURL,
			tokenURL:      MicrosoftLegacyTokenURL,
			scope:         MinecraftLegacyScope,
			legacy:        true,
		}
	}
	return microsoftFlow{
		clientID:      clientID,
		deviceCodeURL: MicrosoftDeviceCodeURL,
		tokenURL:      MicrosoftTokenURL,
		scope:         oauthScope,
	}
}

func MicrosoftClientID() string {
	if value := strings.TrimSpace(os.Getenv("AMCL_MICROSOFT_CLIENT_ID")); isValidMicrosoftClientID(value) {
		return value
	}
	return minecraftClientID
}

func (c *Client) postForm(ctx context.Context, endpoint string, form url.Values) ([]byte, int, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, 0, err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("User-Agent", userAgent)
	response, err := c.HTTP.Do(request)
	if err != nil {
		return nil, 0, err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return nil, response.StatusCode, err
	}
	return data, response.StatusCode, nil
}

func (c *Client) BeginMicrosoftLogin(ctx context.Context, clientID string) (*DeviceCode, error) {
	flow := microsoftFlowFor(clientID)
	form := url.Values{
		"client_id": {flow.clientID},
		"scope":     {flow.scope},
	}
	if flow.legacy {
		form.Set("response_type", "device_code")
	}
	data, status, err := c.postForm(ctx, flow.deviceCodeURL, form)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("Microsoft device-code request failed: HTTP %d: %s", status, compactBody(data))
	}
	var code DeviceCode
	if err := json.Unmarshal(data, &code); err != nil {
		return nil, err
	}
	if code.DeviceCode == "" || code.UserCode == "" {
		return nil, fmt.Errorf("Microsoft returned an invalid device code")
	}
	if code.Interval <= 0 {
		code.Interval = 5
	}
	return &code, nil
}

func (c *Client) CompleteMicrosoftLogin(ctx context.Context, clientID string, code *DeviceCode, status func(string)) (*Account, error) {
	if code == nil {
		return nil, fmt.Errorf("device code is empty")
	}
	flow := microsoftFlowFor(clientID)
	interval := time.Duration(code.Interval) * time.Second
	if interval <= 0 {
		interval = 5 * time.Second
	}
	deadline := time.Now().Add(time.Duration(code.ExpiresIn) * time.Second)
	if code.ExpiresIn <= 0 {
		deadline = time.Now().Add(15 * time.Minute)
	}

	for {
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("the device code expired; please sign in again")
		}
		if status != nil {
			status(fmt.Sprintf("Waiting for Microsoft authorization (%s)", code.UserCode))
		}
		form := url.Values{
			"client_id":   {flow.clientID},
			"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
			"device_code": {code.DeviceCode},
		}
		result, err := c.oauthToken(ctx, flow.tokenURL, form)
		if err == nil {
			return c.finishMicrosoftToken(ctx, result, flow)
		}
		var oauthErr *OAuthError
		if !errors.As(err, &oauthErr) {
			return nil, err
		}
		switch oauthErr.Code {
		case "authorization_pending":
		case "slow_down":
			interval += 5 * time.Second
		case "expired_token":
			return nil, fmt.Errorf("the device code expired; please sign in again")
		case "authorization_declined":
			return nil, fmt.Errorf("Microsoft sign-in was declined")
		default:
			return nil, fmt.Errorf("Microsoft sign-in failed: %s", oauthErr.Description)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(interval):
		}
	}
}

type oauthTokenResult struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

type OAuthError struct {
	Code        string `json:"error"`
	Description string `json:"error_description"`
}

func (e *OAuthError) Error() string {
	return e.Code + ": " + e.Description
}

func (c *Client) oauthToken(ctx context.Context, endpoint string, form url.Values) (*oauthTokenResult, error) {
	data, status, err := c.postForm(ctx, endpoint, form)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		var oauthErr OAuthError
		if json.Unmarshal(data, &oauthErr) == nil && oauthErr.Code != "" {
			return nil, &oauthErr
		}
		return nil, fmt.Errorf("Microsoft token request failed: HTTP %d: %s", status, compactBody(data))
	}
	var result oauthTokenResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

type xboxResponse struct {
	Token         string `json:"Token"`
	DisplayClaims struct {
		XUI []struct {
			UHS  string `json:"uhs"`
			XUID string `json:"xid"`
		} `json:"xui"`
	} `json:"DisplayClaims"`
	XErr int `json:"XErr"`
}

func (c *Client) finishMicrosoftToken(ctx context.Context, token *oauthTokenResult, flow microsoftFlow) (*Account, error) {
	if token.AccessToken == "" {
		return nil, fmt.Errorf("Microsoft did not return an access token")
	}
	ticket := "d=" + token.AccessToken
	if flow.legacy {
		ticket = token.AccessToken
	}

	xbl, err := c.xboxAuthenticate(ctx, XboxUserAuthURL, map[string]any{
		"Properties": map[string]any{
			"AuthMethod": "RPS",
			"SiteName":   "user.auth.xboxlive.com",
			"RpsTicket":  ticket,
		},
		"RelyingParty": XboxUserRelyingParty,
		"TokenType":    "JWT",
	})
	if err != nil {
		return nil, fmt.Errorf("Xbox Live authentication: %w", err)
	}
	uhs := ""
	if len(xbl.DisplayClaims.XUI) > 0 {
		uhs = xbl.DisplayClaims.XUI[0].UHS
	}

	xsts, err := c.xboxAuthenticate(ctx, XboxXSTSURL, map[string]any{
		"Properties": map[string]any{
			"SandboxId":  "RETAIL",
			"UserTokens": []string{xbl.Token},
		},
		"RelyingParty": XSTSRelyingParty,
		"TokenType":    "JWT",
	})
	if err != nil {
		return nil, fmt.Errorf("Xbox XSTS: %w", err)
	}
	if len(xsts.DisplayClaims.XUI) > 0 {
		if xsts.DisplayClaims.XUI[0].UHS != "" {
			uhs = xsts.DisplayClaims.XUI[0].UHS
		}
	}
	if uhs == "" {
		return nil, fmt.Errorf("Xbox did not return a user hash")
	}

	minecraftToken, expiresIn, err := c.minecraftLogin(ctx, uhs, xsts.Token)
	if err != nil {
		return nil, err
	}
	profile, err := c.minecraftProfile(ctx, minecraftToken)
	if err != nil {
		return nil, err
	}

	xuid := ""
	if len(xsts.DisplayClaims.XUI) > 0 {
		xuid = xsts.DisplayClaims.XUI[0].XUID
	}
	uuid := NormalizeUUID(profile.ID)
	if uuid == "" {
		return nil, fmt.Errorf("Minecraft returned an invalid profile UUID")
	}
	account := &Account{
		ID:           "microsoft-" + strings.ReplaceAll(uuid, "-", "")[:12],
		Type:         AccountMicrosoft,
		Name:         profile.Name,
		UUID:         uuid,
		AccessToken:  minecraftToken,
		RefreshToken: token.RefreshToken,
		XUID:         xuid,
		ClientID:     flow.clientID,
		CreatedAt:    time.Now(),
	}
	if expiresIn > 0 {
		account.ExpiresAt = time.Now().Add(time.Duration(expiresIn) * time.Second)
	}
	return account, nil
}

func (c *Client) postJSON(ctx context.Context, endpoint string, payload any, headers map[string]string) ([]byte, int, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, 0, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", userAgent)
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	response, err := c.HTTP.Do(request)
	if err != nil {
		return nil, 0, err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return nil, response.StatusCode, err
	}
	return data, response.StatusCode, nil
}

func (c *Client) xboxAuthenticate(ctx context.Context, endpoint string, payload map[string]any) (*xboxResponse, error) {
	data, status, err := c.postJSON(ctx, endpoint, payload, map[string]string{"x-xbl-contract-version": "1"})
	if err != nil {
		return nil, err
	}
	var result xboxResponse
	_ = json.Unmarshal(data, &result)
	if status < 200 || status >= 300 {
		if result.XErr != 0 {
			return nil, fmt.Errorf("Xbox error %d: %s", result.XErr, xboxErrorText(result.XErr))
		}
		return nil, fmt.Errorf("HTTP %d: %s", status, compactBody(data))
	}
	if result.Token == "" {
		return nil, fmt.Errorf("Xbox did not return a token")
	}
	return &result, nil
}

func xboxErrorText(code int) string {
	switch code {
	case 2148916233:
		return "This Microsoft account has no Xbox profile yet"
	case 2148916235:
		return "Xbox Live is not available in this region"
	case 2148916236, 2148916237:
		return "This account must complete age verification"
	case 2148916238:
		return "A child account must join a family group before signing in"
	default:
		return "Unknown Xbox sign-in error"
	}
}

func (c *Client) minecraftLogin(ctx context.Context, uhs, xstsToken string) (string, int, error) {
	data, status, err := c.postJSON(ctx, MinecraftLoginURL, map[string]string{
		"identityToken": "XBL3.0 x=" + uhs + ";" + xstsToken,
	}, nil)
	if err != nil {
		return "", 0, err
	}
	if status < 200 || status >= 300 {
		return "", 0, fmt.Errorf("Minecraft authentication failed: HTTP %d: %s", status, compactBody(data))
	}
	var result struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return "", 0, err
	}
	if result.AccessToken == "" {
		return "", 0, fmt.Errorf("Minecraft did not return an access token")
	}
	return result.AccessToken, result.ExpiresIn, nil
}

type minecraftProfile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (c *Client) minecraftProfile(ctx context.Context, accessToken string) (*minecraftProfile, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, MinecraftProfileURL, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+accessToken)
	request.Header.Set("User-Agent", userAgent)
	response, err := c.HTTP.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if response.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("This account does not own Minecraft: Java Edition")
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("Failed to fetch the Minecraft profile: HTTP %d: %s", response.StatusCode, compactBody(data))
	}
	var profile minecraftProfile
	if err := json.Unmarshal(data, &profile); err != nil {
		return nil, err
	}
	if profile.ID == "" || profile.Name == "" {
		return nil, fmt.Errorf("Minecraft profile is empty")
	}
	return &profile, nil
}

func (c *Client) RefreshMicrosoftAccount(ctx context.Context, account Account) (*Account, error) {
	if account.RefreshToken == "" {
		return nil, fmt.Errorf("The account has no refresh token; please sign in again")
	}
	clientID := account.ClientID
	if clientID == "" {
		clientID = MicrosoftClientID()
	}
	flow := microsoftFlowFor(clientID)
	form := url.Values{
		"client_id":     {flow.clientID},
		"grant_type":    {"refresh_token"},
		"refresh_token": {account.RefreshToken},
		"scope":         {flow.scope},
	}
	token, err := c.oauthToken(ctx, flow.tokenURL, form)
	if err != nil {
		return nil, fmt.Errorf("Refresh Microsoft token: %w", err)
	}
	fresh, err := c.finishMicrosoftToken(ctx, token, flow)
	if err != nil {
		return nil, err
	}
	if fresh.RefreshToken == "" {
		fresh.RefreshToken = account.RefreshToken
	}
	fresh.ID = account.ID
	fresh.CreatedAt = account.CreatedAt
	return fresh, nil
}

func compactBody(data []byte) string {
	value := strings.Join(strings.Fields(string(data)), " ")
	if len(value) > 240 {
		value = value[:240] + "..."
	}
	return value
}
