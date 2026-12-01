package manza

import (
	"context"
	"net/url"
	"strings"
)

// Attributes is a request body for create/update calls — snake_case keys,
// exactly what the API accepts (see the per-endpoint docs).
type Attributes map[string]any

func setIfPresent(v url.Values, key, value string) {
	if value != "" {
		v.Set(key, value)
	}
}

// AccountsService — accounts and their transactions.
type AccountsService struct{ client *Client }

// AccountListParams filters GET /api/accounts.
type AccountListParams struct {
	ListParams
	Status       string
	CurrencyCode string
}

// List calls GET /api/accounts.
func (s *AccountsService) List(ctx context.Context, params AccountListParams) (*Page, error) {
	base := url.Values{}
	setIfPresent(base, "status", params.Status)
	setIfPresent(base, "currency_code", params.CurrencyCode)
	return s.client.listPage(ctx, "api/accounts", base, params.ListParams)
}

// Get calls GET /api/accounts/:id.
func (s *AccountsService) Get(ctx context.Context, id string) (*Response, error) {
	return s.client.get(ctx, encodePath("api/accounts", id), nil)
}

// TransactionListParams filters GET /api/accounts/:id/transactions.
type TransactionListParams struct {
	ListParams
	Operation    string
	PostedAfter  string // ISO-8601
	PostedBefore string // ISO-8601
}

// ListTransactions calls GET /api/accounts/:account_id/transactions.
func (s *AccountsService) ListTransactions(ctx context.Context, accountID string, params TransactionListParams) (*Page, error) {
	base := url.Values{}
	setIfPresent(base, "operation", params.Operation)
	setIfPresent(base, "posted_after", params.PostedAfter)
	setIfPresent(base, "posted_before", params.PostedBefore)
	return s.client.listPage(ctx, encodePath("api/accounts", accountID, "transactions"), base, params.ListParams)
}

// GetTransaction calls GET /api/accounts/:account_id/transactions/:id.
func (s *AccountsService) GetTransaction(ctx context.Context, accountID, transactionID string) (*Response, error) {
	return s.client.get(ctx, encodePath("api/accounts", accountID, "transactions", transactionID), nil)
}

// BeneficiariesService — saved transfer recipients. Each beneficiary embeds
// its bank accounts; the one flagged `default` is used when a transfer names
// only the beneficiary_id. There is no update or delete via the API.
type BeneficiariesService struct{ client *Client }

// List calls GET /api/beneficiaries.
func (s *BeneficiariesService) List(ctx context.Context, params ListParams) (*Page, error) {
	return s.client.listPage(ctx, "api/beneficiaries", nil, params)
}

// Get calls GET /api/beneficiaries/:id.
func (s *BeneficiariesService) Get(ctx context.Context, id string) (*Response, error) {
	return s.client.get(ctx, encodePath("api/beneficiaries", id), nil)
}

// Create calls POST /api/beneficiaries.
// Attributes: beneficiary_type ("individual" | "business"; inferred from
// person_name / company_name when omitted), person_name, company_name, email,
// phone_number. Values must be strings. Shares a 10/minute limit with
// CreateExternalAccount.
func (s *BeneficiariesService) Create(ctx context.Context, attributes Attributes) (*Response, error) {
	return s.client.post(ctx, "api/beneficiaries", attributes)
}

// ListExternalAccounts calls GET /api/beneficiaries/:beneficiary_id/external_accounts.
func (s *BeneficiariesService) ListExternalAccounts(ctx context.Context, beneficiaryID string, params ListParams) (*Page, error) {
	return s.client.listPage(ctx, encodePath("api/beneficiaries", beneficiaryID, "external_accounts"), nil, params)
}

// GetExternalAccount calls GET /api/beneficiaries/:beneficiary_id/external_accounts/:id.
func (s *BeneficiariesService) GetExternalAccount(ctx context.Context, beneficiaryID, id string) (*Response, error) {
	return s.client.get(ctx, encodePath("api/beneficiaries", beneficiaryID, "external_accounts", id), nil)
}

// CreateExternalAccount calls POST /api/beneficiaries/:beneficiary_id/external_accounts.
// Required: account_number. Optional: name, country_code, currency_code,
// account_type ("bank" only), bank_identifier (required in ZA, rejected in
// MA, where it is derived from the RIB).
func (s *BeneficiariesService) CreateExternalAccount(ctx context.Context, beneficiaryID string, attributes Attributes) (*Response, error) {
	return s.client.post(ctx, encodePath("api/beneficiaries", beneficiaryID, "external_accounts"), attributes)
}

// CheckoutSessionsService — one-off hosted checkout sessions. No list,
// update, or delete; sessions are created and inspected by id.
type CheckoutSessionsService struct{ client *Client }

// Create calls POST /api/checkout_sessions.
// Required attributes: account_id, amount, success_url. Optional: cancel_url,
// description, customer_email, customer_name, metadata, collect_billing_address,
// billing_address. The response carries settled_at and transaction once the
// session has cleared (status "clearing" → "complete").
func (s *CheckoutSessionsService) Create(ctx context.Context, attributes Attributes) (*Response, error) {
	return s.client.post(ctx, "api/checkout_sessions", attributes)
}

// Get calls GET /api/checkout_sessions/:id.
func (s *CheckoutSessionsService) Get(ctx context.Context, id string) (*Response, error) {
	return s.client.get(ctx, encodePath("api/checkout_sessions", id), nil)
}

// CustomersService — individuals or businesses the entity invoices.
type CustomersService struct{ client *Client }

// CustomerListParams filters GET /api/customers.
type CustomerListParams struct {
	ListParams
	Query string // matches company name, person name, email
}

// List calls GET /api/customers.
func (s *CustomersService) List(ctx context.Context, params CustomerListParams) (*Page, error) {
	base := url.Values{}
	setIfPresent(base, "q", params.Query)
	return s.client.listPage(ctx, "api/customers", base, params.ListParams)
}

// Get calls GET /api/customers/:id.
func (s *CustomersService) Get(ctx context.Context, id string) (*Response, error) {
	return s.client.get(ctx, encodePath("api/customers", id), nil)
}

// Create calls POST /api/customers.
func (s *CustomersService) Create(ctx context.Context, attributes Attributes) (*Response, error) {
	return s.client.post(ctx, "api/customers", attributes)
}

// Update calls PATCH /api/customers/:id.
func (s *CustomersService) Update(ctx context.Context, id string, attributes Attributes) (*Response, error) {
	return s.client.patch(ctx, encodePath("api/customers", id), attributes)
}

// Delete calls DELETE /api/customers/:id.
func (s *CustomersService) Delete(ctx context.Context, id string) (*Response, error) {
	return s.client.delete(ctx, encodePath("api/customers", id))
}

// EntityService — the current entity (the tenant the API key belongs to).
type EntityService struct{ client *Client }

// Get calls GET /api/entity.
func (s *EntityService) Get(ctx context.Context) (*Response, error) {
	return s.client.get(ctx, "api/entity", nil)
}

// InvoicesService — invoices and their lifecycle actions.
type InvoicesService struct{ client *Client }

// InvoiceListParams filters GET /api/invoices.
type InvoiceListParams struct {
	ListParams
	Status     string
	CustomerID string
}

// List calls GET /api/invoices. Status: draft, pending_approval, declined,
// approved, sent, paid, overdue or cancelled.
func (s *InvoicesService) List(ctx context.Context, params InvoiceListParams) (*Page, error) {
	base := url.Values{}
	setIfPresent(base, "status", params.Status)
	setIfPresent(base, "customer_id", params.CustomerID)
	return s.client.listPage(ctx, "api/invoices", base, params.ListParams)
}

// Get calls GET /api/invoices/:id.
func (s *InvoicesService) Get(ctx context.Context, id string) (*Response, error) {
	return s.client.get(ctx, encodePath("api/invoices", id), nil)
}

// Create calls POST /api/invoices.
//
// Required: customer_id, account_id (the entity's account the invoice is paid
// into, from AccountsService.List; without one the API answers a validation
// *Error of type `state_error`, and an account that is not the entity's one
// with Param "account_id"), issue_date, due_date and items. Optional:
// currency_code, reference, notes, payment_terms, send_to_email, discounts,
// delivery_date (Morocco only) and generate_payment_link.
//
// `generate_payment_link: true` asks for a card payment link, made from the
// invoice's account when the invoice is approved; it needs the
// `payment_links:write` scope and is taken only while payment links are
// enabled for the entity. A boolean, nil (no link) or the strings "true",
// "false", "1" and "0" are taken; any other value is a 400 validation *Error
// and nothing is created. It replaces the removed CreatePaymentLink.
//
// The response carries generate_payment_link, the embedded account (see
// Invoice and InvoiceAccount) and payment_link once one exists. A plan that
// caps invoices returns a KindPlanLimitReached *Error. A reference over 64
// characters is a 422 validation *Error with Param "reference".
//
// A key holding `invoices:auto_approve` gets the invoice approved at once;
// with a send_to_email it is also sent (`sent`, sent_at set), without one it
// stays `approved` with sent_at null.
func (s *InvoicesService) Create(ctx context.Context, attributes Attributes) (*Response, error) {
	return s.client.post(ctx, "api/invoices", attributes)
}

// Update calls PATCH /api/invoices/:id. Takes the Create fields, account_id
// and generate_payment_link included (the same scope and entity rule apply),
// on an invoice that is still editable.
func (s *InvoicesService) Update(ctx context.Context, id string, attributes Attributes) (*Response, error) {
	return s.client.patch(ctx, encodePath("api/invoices", id), attributes)
}

// Send calls POST /api/invoices/:id/send. It emails an approved or overdue
// invoice (an overdue one stays overdue and gets sent_at). An invoice without
// a usable send_to_email is a 422 validation *Error with Param
// "send_to_email" and is left as it was.
func (s *InvoicesService) Send(ctx context.Context, id string) (*Response, error) {
	return s.client.post(ctx, encodePath("api/invoices", id, "send"), nil)
}

// MarkAsPaid calls POST /api/invoices/:id/mark_as_paid. It takes a sent,
// overdue or unsent approved invoice; a credit note is a validation *Error of
// type `state_error`.
func (s *InvoicesService) MarkAsPaid(ctx context.Context, id string) (*Response, error) {
	return s.client.post(ctx, encodePath("api/invoices", id, "mark_as_paid"), nil)
}

// Cancel calls POST /api/invoices/:id/cancel.
func (s *InvoicesService) Cancel(ctx context.Context, id string) (*Response, error) {
	return s.client.post(ctx, encodePath("api/invoices", id, "cancel"), nil)
}

// CreditNote calls POST /api/invoices/:id/credit_note. A credit note's
// due_date is always null (an update that sets one is a validation *Error),
// its status is draft, pending_approval, declined, approved, sent or
// cancelled, and cancelling one in pending_approval is a validation *Error of
// type `state_error`.
func (s *InvoicesService) CreditNote(ctx context.Context, id string) (*Response, error) {
	return s.client.post(ctx, encodePath("api/invoices", id, "credit_note"), nil)
}

// Delete calls DELETE /api/invoices/:id. Only a draft, pending_approval or
// declined invoice that has no number yet; any other is a validation *Error
// of type `state_error`.
func (s *InvoicesService) Delete(ctx context.Context, id string) (*Response, error) {
	return s.client.delete(ctx, encodePath("api/invoices", id))
}

// PaymentLinksService — standalone payment links (not attached to an invoice).
type PaymentLinksService struct{ client *Client }

// PaymentLinkListParams filters GET /api/payment_links.
type PaymentLinkListParams struct {
	ListParams
	Status   string
	LinkType string
}

// List calls GET /api/payment_links.
func (s *PaymentLinksService) List(ctx context.Context, params PaymentLinkListParams) (*Page, error) {
	base := url.Values{}
	setIfPresent(base, "status", params.Status)
	setIfPresent(base, "link_type", params.LinkType)
	return s.client.listPage(ctx, "api/payment_links", base, params.ListParams)
}

// Get calls GET /api/payment_links/:id.
func (s *PaymentLinksService) Get(ctx context.Context, id string) (*Response, error) {
	return s.client.get(ctx, encodePath("api/payment_links", id), nil)
}

// Create calls POST /api/payment_links.
func (s *PaymentLinksService) Create(ctx context.Context, attributes Attributes) (*Response, error) {
	return s.client.post(ctx, "api/payment_links", attributes)
}

// Cancel calls POST /api/payment_links/:id/cancel.
func (s *PaymentLinksService) Cancel(ctx context.Context, id string) (*Response, error) {
	return s.client.post(ctx, encodePath("api/payment_links", id, "cancel"), nil)
}

// PayeeTrustRequestsService — requests to trust payees for
// machine-authorized transfers. The API key can only ask: a member holding
// payment-authorize permission approves the request in the Manza app. Status:
// pending → approved / declined / cancelled. No list, update, or delete.
type PayeeTrustRequestsService struct{ client *Client }

// Create calls POST /api/payee_trust_requests with at most 100 bank
// account ids.
func (s *PayeeTrustRequestsService) Create(ctx context.Context, externalAccountIDs []string) (*Response, error) {
	return s.client.post(ctx, "api/payee_trust_requests", payeeTrustRequestBody{ExternalAccountIDs: externalAccountIDs})
}

// Get calls GET /api/payee_trust_requests/:id.
func (s *PayeeTrustRequestsService) Get(ctx context.Context, id string) (*Response, error) {
	return s.client.get(ctx, encodePath("api/payee_trust_requests", id), nil)
}

type payeeTrustRequestBody struct {
	ExternalAccountIDs []string `json:"external_account_ids"`
}

// PaymentsService — API-initiated transfers, called payments (formerly
// transfer drafts; /api/transfer_drafts stays a server-side alias). Creating
// a payment never executes a transfer by itself. A payment inside the
// entity's machine-authorization envelope (trusted payee, or a new one when
// "Approve transfers to new payees" is on, within limits) is sent to the
// enrolled transfer authorizer as a `payment.authorization_requested`
// webhook; answer it with Authorize or Decline, using an API key other than
// the one that created the payment. Every other payment goes to the in-app
// approval flow, where a manager or legal representative approves it. Poll
// Get (status: requested → processing → completed / failed) or subscribe to
// the `transfer.executed` webhook to follow execution.
//
// A payment's `authorization` says which way it went: `pending` (a
// challenge was sent), `authorized`, `declined` (the payment is deleted), or
// an outcome that sends it to the in-app approvers with a `refusal_reason`:
// `refused` (it did not qualify: `untrusted_payee`, `unrestricted_api_key`,
// `over_new_payee_limit`, `over_transfer_limit`, `over_daily_limit`,
// `currency_mismatch`, `suspended` or `secret_expired`), or `expired` /
// `superseded` / `failed` (a challenge closed without executing the transfer:
// `expired`, `stale`, `signature_failed`, or `rail_limit_exceeded` with status
// `superseded`: the challenge was authorized, but the transfer was over its
// rail's limit when it executed, so nothing moved). It is null when no authorizer
// was enrolled.
type PaymentsService struct{ client *Client }

// TransferDraftsService is the former name of PaymentsService.
//
// Deprecated: use PaymentsService (Client.Payments). Kept for all of 1.x; it
// is the same type and calls /api/payments.
type TransferDraftsService = PaymentsService

// Create calls POST /api/payments.
// Required: account_id, amount, and exactly one of beneficiary_id
// (external transfer) or destination_account_id (own-account move).
// Optional: external_account_id, currency_code, payment_reference,
// internal_notes, client_reference (unique per entity, at most 128
// characters; a duplicate returns a conflict *Error whose PaymentID names
// the existing payment), transfer_method (the rail: TransferMethodEFT or
// TransferMethodRTC in South Africa, TransferMethodStandard or
// TransferMethodInstant in Morocco; one the market does not offer is a
// validation *Error with Param "transfer_method", and nothing is created).
//
// The response's transfer_method is the rail sent, or the provider's default
// when left out; null where the market offers no choice. The
// machine-authorization signature signs it
// (TransferAuthorizationFields.TransferMethod).
func (s *PaymentsService) Create(ctx context.Context, attributes Attributes) (*Response, error) {
	return s.client.post(ctx, "api/payments", attributes)
}

// Get calls GET /api/payments/:id.
func (s *PaymentsService) Get(ctx context.Context, id string) (*Response, error) {
	return s.client.get(ctx, encodePath("api/payments", id), nil)
}

type authorizeBody struct {
	AuthorizationID string `json:"authorization_id"`
	Signature       string `json:"signature"`
}

// Authorize calls POST /api/payments/:id/authorize.
//
// Executes the payment. authorizationID comes from the
// `payment.authorization_requested` webhook; build signature with
// SignatureInput and Sign (the v2 input, which the API verifies unless the
// client is pinned to `Manza-Version: 2026-03-27`). Requires the `transfers:authorize` scope on a key
// other than the payment's creator (otherwise a forbidden *Error of type
// `same_key_forbidden`), bound to an IP allowlist (otherwise forbidden
// `unrestricted_api_key`). A conflict *Error of type `authorization_busy`
// means a bank-detail edit, trust or trust revocation on the payee was in
// flight: retry. A blank signature is refused locally with *ArgumentError:
// the API counts it as a failed attempt, and five fail the challenge. A valid
// signature on a transfer over its rail's limit is a 422 validation *Error
// (`state_error`): nothing moved, the authorization is `superseded` with
// refusal_reason `rail_limit_exceeded`, and the payment went to your
// approvers.
func (s *PaymentsService) Authorize(ctx context.Context, id, authorizationID, signature string) (*Response, error) {
	if strings.TrimSpace(signature) == "" {
		return nil, &ArgumentError{Message: "signature cannot be blank"}
	}
	return s.client.post(ctx, encodePath("api/payments", id, "authorize"),
		authorizeBody{AuthorizationID: authorizationID, Signature: signature})
}

type declineBody struct {
	AuthorizationID string `json:"authorization_id"`
	Reason          string `json:"reason,omitempty"`
}

// Decline calls POST /api/payments/:id/decline.
//
// Declines the challenge and deletes the payment; the response is the
// authorization (status "declined", a null refusal_reason). An empty reason
// is omitted from the request.
func (s *PaymentsService) Decline(ctx context.Context, id, authorizationID, reason string) (*Response, error) {
	return s.client.post(ctx, encodePath("api/payments", id, "decline"),
		declineBody{AuthorizationID: authorizationID, Reason: reason})
}

// TransferAuthorizerService — the entity's enrolled transfer authorizer,
// read-only. Enrolment, limits, the "Approve transfers to new payees" option
// and resume stay in the app behind a second factor. A singular resource: no
// list, no id.
type TransferAuthorizerService struct{ client *Client }

// Get calls GET /api/transfer_authorizer.
//
// Any key with `transfers:read`, `transfers:write` or `transfers:authorize`.
// Returns status (active / suspended), suspension_reason (member,
// signature_failures, secret_expired, endpoint_disabled; null when active),
// currency_code, per_transfer_limit, daily_limit, daily_authorized_total
// (the last 24 hours), secret_expires_at, webhook_endpoint_id, enrolled_at,
// trust_new_payees (whether "Approve transfers to new payees" is on) and
// new_payee_limit (the ceiling for a transfer to a new payee, a decimal
// string; null while trust_new_payees is off); decode it onto
// TransferAuthorizer. A not-found *Error means no authorizer is enrolled.
func (s *TransferAuthorizerService) Get(ctx context.Context) (*Response, error) {
	return s.client.get(ctx, "api/transfer_authorizer", nil)
}

// WebhookEndpointsService — webhook endpoint management.
type WebhookEndpointsService struct{ client *Client }

// List calls GET /api/webhook_endpoints.
func (s *WebhookEndpointsService) List(ctx context.Context, params ListParams) (*Page, error) {
	return s.client.listPage(ctx, "api/webhook_endpoints", nil, params)
}

// Get calls GET /api/webhook_endpoints/:id.
func (s *WebhookEndpointsService) Get(ctx context.Context, id string) (*Response, error) {
	return s.client.get(ctx, encodePath("api/webhook_endpoints", id), nil)
}

// Create calls POST /api/webhook_endpoints.
func (s *WebhookEndpointsService) Create(ctx context.Context, attributes Attributes) (*Response, error) {
	return s.client.post(ctx, "api/webhook_endpoints", attributes)
}

// Update calls PATCH /api/webhook_endpoints/:id.
func (s *WebhookEndpointsService) Update(ctx context.Context, id string, attributes Attributes) (*Response, error) {
	return s.client.patch(ctx, encodePath("api/webhook_endpoints", id), attributes)
}

// Delete calls DELETE /api/webhook_endpoints/:id.
func (s *WebhookEndpointsService) Delete(ctx context.Context, id string) (*Response, error) {
	return s.client.delete(ctx, encodePath("api/webhook_endpoints", id))
}

// Test calls POST /api/webhook_endpoints/:id/test.
func (s *WebhookEndpointsService) Test(ctx context.Context, id string) (*Response, error) {
	return s.client.post(ctx, encodePath("api/webhook_endpoints", id, "test"), nil)
}

// RegenerateSecret calls POST /api/webhook_endpoints/:id/regenerate_secret.
func (s *WebhookEndpointsService) RegenerateSecret(ctx context.Context, id string) (*Response, error) {
	return s.client.post(ctx, encodePath("api/webhook_endpoints", id, "regenerate_secret"), nil)
}

// Enable calls POST /api/webhook_endpoints/:id/enable.
func (s *WebhookEndpointsService) Enable(ctx context.Context, id string) (*Response, error) {
	return s.client.post(ctx, encodePath("api/webhook_endpoints", id, "enable"), nil)
}

// RetryFailed calls POST /api/webhook_endpoints/:id/retry_failed, queueing
// every failed delivery of the endpoint again. It answers 202
// {status: "queued", count}.
func (s *WebhookEndpointsService) RetryFailed(ctx context.Context, id string) (*Response, error) {
	return s.client.post(ctx, encodePath("api/webhook_endpoints", id, "retry_failed"), nil)
}

// Disable calls POST /api/webhook_endpoints/:id/disable.
func (s *WebhookEndpointsService) Disable(ctx context.Context, id string) (*Response, error) {
	return s.client.post(ctx, encodePath("api/webhook_endpoints", id, "disable"), nil)
}

// WebhookDeliveriesService — the deliveries of webhooks to an endpoint, and
// their retries. Decode a row or a Get response onto WebhookDelivery.
type WebhookDeliveriesService struct{ client *Client }

// WebhookDeliveryListParams filters GET /api/webhook_endpoints/:id/deliveries.
// Status is failed, pending or succeeded.
type WebhookDeliveryListParams struct {
	ListParams
	Status string
}

// List calls GET /api/webhook_endpoints/:endpoint_id/deliveries.
func (s *WebhookDeliveriesService) List(ctx context.Context, endpointID string, params WebhookDeliveryListParams) (*Page, error) {
	base := url.Values{}
	setIfPresent(base, "status", params.Status)
	return s.client.listPage(ctx, encodePath("api/webhook_endpoints", endpointID, "deliveries"), base, params.ListParams)
}

// Get calls GET /api/webhook_deliveries/:id; the response adds payload and
// response_body.
func (s *WebhookDeliveriesService) Get(ctx context.Context, id string) (*Response, error) {
	return s.client.get(ctx, encodePath("api/webhook_deliveries", id), nil)
}

// Retry calls POST /api/webhook_deliveries/:id/retry. It answers 202
// {delivery_id, status: "queued"}; a delivery that cannot be retried is a
// KindValidation *Error of type state_error, the reason in Message.
func (s *WebhookDeliveriesService) Retry(ctx context.Context, id string) (*Response, error) {
	return s.client.post(ctx, encodePath("api/webhook_deliveries", id, "retry"), nil)
}
