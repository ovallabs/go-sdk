package api

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ovalfi/go-sdk/helpers"
	"github.com/ovalfi/go-sdk/model"
)

const bankAPIVersion = "v1/payments/banks"
const utilAPIVersion = "v1/utils"
const kycAPIVersion = "v1/kycs"

// ResolveBankAccount makes a request to Torus to resolve bank account
func (c *Call) ResolveBankAccount(ctx context.Context, request model.AccountResolveRequest) (model.AccountDetails, error) {
	var (
		err      error
		response model.AccountDetails
		path     = fmt.Sprintf("%s/resolve-account", bankAPIVersion)
	)

	err = c.makeRequest(ctx, path, http.MethodPost, nil, nil, nil, request, &response)

	return response, err
}

// GetBanks makes request to Torus to get list of banks
func (c *Call) GetBanks(ctx context.Context) ([]model.BankCode, error) {
	var (
		err      error
		response []model.BankCode
		path     = bankAPIVersion
	)

	err = c.makeRequest(ctx, path, http.MethodGet, nil, nil, nil, nil, &response)

	return response, err
}

// GetSupportedBanks makes request to Torus to get list of supported banks
func (c *Call) GetSupportedBanks(ctx context.Context, currency string, country, payoutType *string) ([]model.Bank, error) {
	var (
		err      error
		response []model.Bank
		params   = make(map[string]interface{})
		path     = fmt.Sprintf("%s/supported-banks/%s", bankAPIVersion, currency)
	)

	if country != nil {
		params["country"] = *country
	}

	if payoutType != nil {
		params["payout_type"] = *payoutType
	}

	err = c.makeRequest(ctx, path, http.MethodGet, nil, params, nil, nil, &response)

	return response, err
}

// ValidatePhoneNumber makes request to Torus to validate a phone number
func (c *Call) ValidatePhoneNumber(ctx context.Context, currency *string, country, phone string) (model.NumberValidationResponse, error) {
	var (
		err      error
		response model.NumberValidationResponse
		params   = make(map[string]interface{})
		path     = fmt.Sprintf("%s/validate-phone", utilAPIVersion)
	)

	params["country_code"] = country
	params["phone_number"] = phone
	if currency != nil {
		params["currency"] = *currency
	}
	err = c.makeRequest(ctx, path, http.MethodGet, nil, params, nil, nil, &response)

	return response, err
}

// GenerateBankAccount makes request to Torus to generate bank account
func (c *Call) GenerateBankAccount(ctx context.Context, request model.GenerateBankAccountRequest) (model.BankAccount, error) {
	var (
		err       error
		response  model.BankAccount
		path      = fmt.Sprintf("%s/account", bankAPIVersion)
		signature = helpers.GetSignatureFromReferenceAndPubKey(request.Reference, c.apiSecret)
	)

	// the request and reply carry ID documents, date of birth, address and account details
	ctx = withRedactedLogging(ctx, path)
	err = c.makeRequest(ctx, path, http.MethodPost, &signature, nil, nil, request, &response)

	return response, err
}

// GetBankAccount makes request to Torus to get bank account
func (c *Call) GetBankAccount(ctx context.Context, customerID, currency string) (model.BankAccount, error) {
	var (
		err      error
		response model.BankAccount
		params   = map[string]interface{}{
			"customer_id": customerID,
			"currency":    currency,
		}
		path = fmt.Sprintf("%s/account", bankAPIVersion)
	)

	err = c.makeRequest(ctx, path, http.MethodGet, nil, params, nil, nil, &response)

	return response, err
}

// GetTermsOfService makes request to Torus to get terms of service for a currency
func (c *Call) GetTermsOfService(ctx context.Context, customerID, currency string) (model.TermsOfServiceResponse, error) {
	var (
		err      error
		response model.TermsOfServiceResponse
		params   = map[string]interface{}{
			"customer_id": customerID,
			"currency":    currency,
		}
		path = fmt.Sprintf("%s/account/terms", bankAPIVersion)
	)

	err = c.makeRequest(ctx, path, http.MethodGet, nil, params, nil, nil, &response)

	return response, err
}

// ConfirmPayee makes request to Torus to confirm payee details
func (c *Call) ConfirmPayee(ctx context.Context, request model.ConfirmPayeeRequest) (model.ConfirmPayeeResponse, error) {
	var (
		err      error
		response model.ConfirmPayeeResponse
		path     = fmt.Sprintf("%s/confirm-payee", bankAPIVersion)
	)

	err = c.makeRequest(ctx, path, http.MethodPost, nil, nil, nil, request, &response)

	return response, err
}

// MockDeposit makes request to Torus to mock customer deposit
func (c *Call) MockDeposit(ctx context.Context, request model.MockCustomerDepositRequest) error {
	var (
		err  error
		path = "v1/payments/mock"
	)

	err = c.makeRequest(ctx, path, http.MethodPost, nil, nil, nil, request, nil)

	return err
}
