package manza

import "encoding/json"

// Typed response models. Decode a *Response onto one with Response.Decode.
// Field names are the API's snake_case keys. Pointers mark values that can
// be null or absent; timestamps and decimal amounts stay strings, exactly as
// the API sends them (amounts must be passed verbatim to SignatureInput).

// StatusClearing is the checkout-session and payment-link status between a
// customer's payment and settlement; settled_at is set once it clears.
const StatusClearing = "clearing"

// BeneficiaryType values.
const (
	BeneficiaryTypeIndividual = "individual"
	BeneficiaryTypeBusiness   = "business"
)

// TransferMethod values: the rail a payment is sent on. South Africa offers
// eft and rtc, Morocco standard and instant.
const (
	TransferMethodEFT      = "eft"
	TransferMethodRTC      = "rtc"
	TransferMethodStandard = "standard"
	TransferMethodInstant  = "instant"
)

// Authorization is a machine-authorization challenge on a payment, and the
// response of PaymentsService.Decline. RefusalReason is set when Status is
// refused, expired, superseded or failed: the payment went to the in-app
// approvers (see PaymentsService). `rail_limit_exceeded` (status superseded)
// means the challenge was authorized but the transfer was over its rail's
// limit when it executed, so nothing moved.
type Authorization struct {
	ID            string  `json:"id"`
	Status        string  `json:"status"` // pending, authorized, declined, refused, expired, superseded, failed
	ExpiresAt     string  `json:"expires_at"`
	AuthorizedAt  *string `json:"authorized_at,omitempty"`
	DeclinedAt    *string `json:"declined_at,omitempty"`
	RefusalReason *string `json:"refusal_reason,omitempty"`
}

// TransferRef is the executed transfer attached to an authorized draft.
type TransferRef struct {
	ID     string `json:"id"`
	Status string `json:"status"` // e.g. submitted
}

// TransferDraft is an API-initiated transfer (a payment): the response of
// PaymentsService.Create, Get and Authorize.
type TransferDraft struct {
	ID               string  `json:"id"`
	Status           string  `json:"status"`
	CurrencyCode     string  `json:"currency_code"`
	PaymentReference *string `json:"payment_reference"`
	ClientReference  *string `json:"client_reference"`
	// TransferMethod is the rail sent, or the provider's default when the
	// create left it out; nil where the market offers no choice. The v2
	// signature signs it (TransferAuthorizationFields.TransferMethod).
	TransferMethod       *string        `json:"transfer_method"`
	AccountID            string         `json:"account_id"`
	BeneficiaryID        *string        `json:"beneficiary_id"`
	ExternalAccountID    *string        `json:"external_account_id"`
	DestinationAccountID *string        `json:"destination_account_id"`
	Amount               string         `json:"amount"`
	Transfer             *TransferRef   `json:"transfer"`
	Authorization        *Authorization `json:"authorization"`
	CreatedAt            string         `json:"created_at"`
	UpdatedAt            string         `json:"updated_at"`
}

// ExternalAccount is a beneficiary's bank account.
type ExternalAccount struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	AccountNumber  string `json:"account_number"`
	BankIdentifier string `json:"bank_identifier"`
	CurrencyCode   string `json:"currency_code"`
	Default        bool   `json:"default"`
	// Trusted is true once the bank details are a trusted payee.
	Trusted bool `json:"trusted"`
}

// Beneficiary is a saved transfer recipient.
type Beneficiary struct {
	ID               string            `json:"id"`
	BeneficiaryType  string            `json:"beneficiary_type"` // individual | business
	Name             string            `json:"name"`
	Email            *string           `json:"email"`
	PhoneNumber      *string           `json:"phone_number"`
	ExternalAccounts []ExternalAccount `json:"external_accounts"`
	CreatedAt        string            `json:"created_at"`
}

// TransferAuthorizer is the entity's enrolled transfer authorizer, the
// response of TransferAuthorizerService.Get. Limits and the total are the
// API's decimal strings.
type TransferAuthorizer struct {
	Status               string  `json:"status"`            // active, suspended
	SuspensionReason     *string `json:"suspension_reason"` // member, signature_failures, secret_expired, endpoint_disabled
	CurrencyCode         string  `json:"currency_code"`
	PerTransferLimit     string  `json:"per_transfer_limit"`
	DailyLimit           string  `json:"daily_limit"`
	DailyAuthorizedTotal string  `json:"daily_authorized_total"` // the last 24 hours
	SecretExpiresAt      string  `json:"secret_expires_at"`
	WebhookEndpointID    string  `json:"webhook_endpoint_id"`
	EnrolledAt           string  `json:"enrolled_at"`
	// TrustNewPayees is whether "Approve transfers to new payees" is on.
	TrustNewPayees bool `json:"trust_new_payees"`
	// NewPayeeLimit is the ceiling for a transfer to a new payee, a decimal
	// string; nil while TrustNewPayees is off.
	NewPayeeLimit *string `json:"new_payee_limit"`
}

// PayeeTrustRequest is a request to trust payees for machine-authorized
// transfers.
type PayeeTrustRequest struct {
	ID                 string   `json:"id"`
	Status             string   `json:"status"` // pending, approved, declined, cancelled
	ExternalAccountIDs []string `json:"external_account_ids"`
	CreatedAt          string   `json:"created_at"`
	ResolvedAt         *string  `json:"resolved_at"`
}

// CheckoutSession is a one-off hosted checkout session. Status is open,
// clearing (StatusClearing), or a terminal state.
type CheckoutSession struct {
	ID                    string         `json:"id"`
	URL                   string         `json:"url"`
	Status                string         `json:"status"`
	Amount                string         `json:"amount"`
	CurrencyCode          string         `json:"currency_code"`
	Description           *string        `json:"description"`
	CustomerEmail         *string        `json:"customer_email"`
	CustomerName          *string        `json:"customer_name"`
	CollectBillingAddress *bool          `json:"collect_billing_address"`
	BillingAddress        map[string]any `json:"billing_address"`
	SuccessURL            string         `json:"success_url"`
	CancelURL             *string        `json:"cancel_url"`
	Metadata              map[string]any `json:"metadata"`
	ExpiresAt             string         `json:"expires_at"`
	CompletedAt           *string        `json:"completed_at"`
	SettledAt             *string        `json:"settled_at"`
	CreatedAt             string         `json:"created_at"`
	// ReversedAmount is a decimal string: what completed refunds and lost
	// chargebacks took back ("0.0" when none).
	ReversedAmount string `json:"reversed_amount"`
	// Transaction is the paying card payment, nil until the session is paid.
	// CheckoutSession.CheckoutTransaction decodes it onto CheckoutTransaction.
	Transaction map[string]any `json:"transaction"`
}

// CheckoutTransaction decodes s.Transaction, the paying card payment and its
// Reversals. It returns nil, nil while the session is unpaid.
func (s CheckoutSession) CheckoutTransaction() (*CheckoutTransaction, error) {
	if s.Transaction == nil {
		return nil, nil
	}
	raw, err := json.Marshal(s.Transaction)
	if err != nil {
		return nil, err
	}
	var transaction CheckoutTransaction
	if err := json.Unmarshal(raw, &transaction); err != nil {
		return nil, err
	}
	return &transaction, nil
}

// CheckoutTransaction is the card payment that paid a checkout session (its
// `transaction`). Amounts are decimal strings.
type CheckoutTransaction struct {
	ID                   string  `json:"id"`
	Status               string  `json:"status"`
	CurrencyCode         string  `json:"currency_code"`
	PaymentReference     *string `json:"payment_reference"`
	CardBrand            *string `json:"card_brand"`
	CardLastFour         *string `json:"card_last_four"`
	Amount               string  `json:"amount"`
	FeeAmount            string  `json:"fee_amount"`
	NetAmount            string  `json:"net_amount"`
	ProviderReference    *string `json:"provider_reference"`
	AccountTransactionID *string `json:"account_transaction_id"`
	ProcessedAt          *string `json:"processed_at"`
	CreatedAt            string  `json:"created_at"`
	// Reversals lists every refund and chargeback on the payment, oldest first.
	Reversals []Reversal `json:"reversals"`
}

// Reversal is a refund or chargeback on a card payment: an entry of
// CheckoutTransaction.Reversals and the `reversal` of a reversal webhook.
// Kind, Status and Resolution are open strings: the Reversal* constants name
// the values known today, and the API may send others.
type Reversal struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`   // ReversalKindRefund, ReversalKindChargeback
	Status       string `json:"status"` // ReversalStatusPending, ReversalStatusCompleted, ReversalStatusCancelled
	Amount       string `json:"amount"`
	CurrencyCode string `json:"currency_code"`
	OccurredAt   string `json:"occurred_at"`
	// CompletedAt is nil while the reversal is pending.
	CompletedAt *string `json:"completed_at"`
	// Resolution is nil until the reversal is resolved (ReversalResolutionWon).
	Resolution *string `json:"resolution"`
}

// Known Reversal.Kind, Reversal.Status and Reversal.Resolution values.
const (
	ReversalKindRefund     = "refund"
	ReversalKindChargeback = "chargeback"

	ReversalStatusPending   = "pending"
	ReversalStatusCompleted = "completed"
	ReversalStatusCancelled = "cancelled"

	// ReversalResolutionWon is a chargeback the merchant won (its status is
	// cancelled).
	ReversalResolutionWon = "won"
)

// Webhook event types for WebhookEndpoints.Create's `events`,
// WebhookListenerParams.Events and a delivery's event_type. The API adds
// events over time: treat event_type as an open string.
//
// The reversal events: a payment link's or checkout session's card payment
// was refunded, charged back, or (South Africa only) disputed. `data` carries
// `payment_link` or `checkout_session`, `card_topup_id` and `reversal` (a
// Reversal). Each is sent only to an endpoint subscribed to it by name.
const (
	EventPaymentLinkRefunded          = "payment_link.refunded"
	EventPaymentLinkChargedBack       = "payment_link.charged_back"
	EventPaymentLinkDisputeOpened     = "payment_link.dispute_opened"
	EventCheckoutSessionRefunded      = "checkout_session.refunded"
	EventCheckoutSessionChargedBack   = "checkout_session.charged_back"
	EventCheckoutSessionDisputeOpened = "checkout_session.dispute_opened"
)

// PaymentLink is a standalone payment link. Status is active, clearing
// (StatusClearing), or a terminal state.
type PaymentLink struct {
	ID                    string         `json:"id"`
	Slug                  string         `json:"slug"`
	LinkType              string         `json:"link_type"`
	Status                string         `json:"status"`
	Amount                *string        `json:"amount"`
	CurrencyCode          string         `json:"currency_code"`
	Title                 *string        `json:"title"`
	Description           *string        `json:"description"`
	PaymentReference      *string        `json:"payment_reference"`
	PaymentsCount         int            `json:"payments_count"`
	MaxPayments           *int           `json:"max_payments"`
	RedirectURL           *string        `json:"redirect_url"`
	InvoiceID             *string        `json:"invoice_id"`
	CollectBillingAddress *bool          `json:"collect_billing_address"`
	BillingAddress        map[string]any `json:"billing_address"`
	URL                   string         `json:"url"`
	ExpiresAt             *string        `json:"expires_at"`
	PaidAt                *string        `json:"paid_at"`
	SettledAt             *string        `json:"settled_at"`
	CreatedAt             string         `json:"created_at"`
	UpdatedAt             string         `json:"updated_at"`
	// ReversedAmount is a decimal string: what completed refunds and lost
	// chargebacks took back from the link's payments ("0.0" when none).
	ReversedAmount string `json:"reversed_amount"`
}

// Customer is an individual or business the entity invoices. TaxID and
// ICENumber are market-gated (absent outside Morocco); RegistrationNumber
// and VATNumber are absent where the entity's market does not collect them.
type Customer struct {
	ID                 string  `json:"id"`
	CustomerType       string  `json:"customer_type"`
	Name               string  `json:"name"`
	PersonName         *string `json:"person_name"`
	CompanyName        *string `json:"company_name"`
	Email              *string `json:"email"`
	Phone              *string `json:"phone"`
	RegistrationNumber *string `json:"registration_number,omitempty"`
	VATNumber          *string `json:"vat_number,omitempty"`
	TaxID              *string `json:"tax_id,omitempty"`
	ICENumber          *string `json:"ice_number,omitempty"`
	CreatedAt          string  `json:"created_at"`
	UpdatedAt          string  `json:"updated_at"`
}

// Invoice carries the headline fields; use Response.Body for the rest.
// DeliveryDate is market-gated: the key is absent outside Morocco.
type Invoice struct {
	ID           string `json:"id"`
	Number       string `json:"number"`
	Status       string `json:"status"` // draft, pending_approval, declined, approved, sent, paid, overdue, cancelled
	CurrencyCode string `json:"currency_code"`
	IssueDate    string `json:"issue_date"`
	// DueDate is empty for a credit note: the API sends null.
	DueDate      string  `json:"due_date"`
	DeliveryDate *string `json:"delivery_date,omitempty"`
	Total        string  `json:"total"`
	// GeneratePaymentLink asks for a card payment link, made from Account
	// when the invoice is approved.
	GeneratePaymentLink bool `json:"generate_payment_link"`
	// Account is the entity's account the invoice is paid into.
	Account *InvoiceAccount `json:"account"`
}

// InvoiceAccount is the account embedded in an Invoice. RIB is set in
// Morocco, AccountNumber in South Africa.
type InvoiceAccount struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	CurrencyCode  string  `json:"currency_code"`
	RIB           *string `json:"rib,omitempty"`
	AccountNumber *string `json:"account_number,omitempty"`
}

// WebhookListener is a listen session: the response of
// WebhookListenersService.Create. SigningSecret is the API key's listen
// secret, the same on every session of that key: sign forwarded bodies with
// it (WebhookHeaders).
type WebhookListener struct {
	ID            string   `json:"id"`
	Events        []string `json:"events"` // empty: every subscribable event
	Authorizer    bool     `json:"authorizer"`
	ExpiresAt     string   `json:"expires_at"`
	StreamURL     string   `json:"stream_url"`
	SigningSecret string   `json:"signing_secret"`
}

// ListenerEvent is one webhook frame of WebhookListenersService.Stream. ID is
// the delivery id, Body the exact bytes to forward (never re-serialize them:
// the signature covers these bytes), and StreamID the frame's SSE id, which
// WebhookListenerStreamOptions.LastEventID resumes after.
type ListenerEvent struct {
	ID        string
	EventType string
	EventID   string
	Body      []byte
	StreamID  string
}

// WebhookDelivery is one attempt series of a webhook to an endpoint: a row of
// WebhookDeliveriesService.List, or the response of Get, which adds Payload
// (the JSON sent) and ResponseBody.
type WebhookDelivery struct {
	ID              string          `json:"id"`
	EndpointID      string          `json:"endpoint_id"`
	EventType       string          `json:"event_type"`
	EventID         string          `json:"event_id"`
	Status          string          `json:"status"` // pending, succeeded, failed
	Attempts        int             `json:"attempts"`
	MaxAttempts     int             `json:"max_attempts"`
	ResponseCode    *int            `json:"response_code"`
	ResponseTimeMs  *int            `json:"response_time_ms"`
	NextAttemptAt   *string         `json:"next_attempt_at"`
	LastAttemptedAt *string         `json:"last_attempted_at"`
	CompletedAt     *string         `json:"completed_at"`
	CreatedAt       string          `json:"created_at"`
	Payload         json.RawMessage `json:"payload,omitempty"`
	ResponseBody    *string         `json:"response_body,omitempty"`
}
