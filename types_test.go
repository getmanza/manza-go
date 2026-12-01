package manza_test

import (
	"context"
	"encoding/json"
	"testing"

	manza "github.com/getmanza/manza-go/v2"
)

func TestCustomerDecode(t *testing.T) {
	server := startReplayServer(t, "customers/get")
	client := replayClient(t, server)

	resp, err := client.Customers.Get(context.Background(), fixtureID(t, "MANZA_FIXTURE_CUSTOMER_ID"))
	if err != nil {
		t.Fatalf("customers get: %v", err)
	}
	var customer manza.Customer
	if err := resp.Decode(&customer); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if customer.ID != fixtureID(t, "MANZA_FIXTURE_CUSTOMER_ID") || customer.CustomerType != "business" {
		t.Fatalf("unexpected customer %#v", customer)
	}
	if customer.ICENumber == nil || customer.TaxID != nil {
		t.Fatalf("expected ice_number set and tax_id null, got %#v", customer)
	}
	if customer.RegistrationNumber != nil || customer.VATNumber != nil {
		t.Fatalf("expected registration/vat absent in this cassette, got %#v", customer)
	}
}

func TestInvoiceDecode(t *testing.T) {
	server := startReplayServer(t, "invoices/get")
	client := replayClient(t, server)

	resp, err := client.Invoices.Get(context.Background(), fixtureID(t, "MANZA_FIXTURE_INVOICE_ID"))
	if err != nil {
		t.Fatalf("invoices get: %v", err)
	}
	var invoice manza.Invoice
	if err := resp.Decode(&invoice); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if invoice.ID != fixtureID(t, "MANZA_FIXTURE_INVOICE_ID") || invoice.DeliveryDate != nil {
		t.Fatalf("unexpected invoice %#v", invoice)
	}
}

func TestPaymentLinkDecode(t *testing.T) {
	server := startReplayServer(t, "payment_links/get")
	client := replayClient(t, server)

	resp, err := client.PaymentLinks.Get(context.Background(), fixtureID(t, "MANZA_FIXTURE_PAYMENT_LINK_ID"))
	if err != nil {
		t.Fatalf("payment links get: %v", err)
	}
	var link manza.PaymentLink
	if err := resp.Decode(&link); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if link.Status != "active" || link.SettledAt != nil || link.CollectBillingAddress != nil {
		t.Fatalf("unexpected payment link %#v", link)
	}
	if reversed, ok := resp.Body["reversed_amount"].(string); !ok || link.ReversedAmount != reversed {
		t.Fatalf("expected reversed_amount a string decoded onto ReversedAmount, got %#v / %q", resp.Body["reversed_amount"], link.ReversedAmount)
	}
}

// Market-gated keys are absent (not null) outside MA, and the clearing status
// and settlement fields decode.
func TestOptionalAndClearingFields(t *testing.T) {
	var customer manza.Customer
	if err := json.Unmarshal([]byte(`{"id":"c","vat_number":"V1","registration_number":"R1"}`), &customer); err != nil {
		t.Fatal(err)
	}
	if customer.TaxID != nil || customer.ICENumber != nil {
		t.Fatalf("expected absent tax_id/ice_number to be nil, got %#v", customer)
	}
	if customer.VATNumber == nil || *customer.VATNumber != "V1" || *customer.RegistrationNumber != "R1" {
		t.Fatalf("unexpected customer %#v", customer)
	}

	var session manza.CheckoutSession
	raw := `{"id":"cs","status":"clearing","settled_at":"2026-10-02T15:00:00+00:00","customer_name":"Acme",` +
		`"collect_billing_address":true,"billing_address":{"city":"Casablanca"},"transaction":{"id":"t1"}}`
	if err := json.Unmarshal([]byte(raw), &session); err != nil {
		t.Fatal(err)
	}
	if session.Status != manza.StatusClearing || session.SettledAt == nil || *session.CustomerName != "Acme" ||
		!*session.CollectBillingAddress || session.BillingAddress["city"] != "Casablanca" || session.Transaction["id"] != "t1" {
		t.Fatalf("unexpected session %#v", session)
	}

	var invoice manza.Invoice
	if err := json.Unmarshal([]byte(`{"id":"i"}`), &invoice); err != nil || invoice.DeliveryDate != nil {
		t.Fatalf("expected absent delivery_date to be nil: %v %#v", err, invoice)
	}
}

// A paid checkout session's transaction, shaped like getmanza/app
// app/resources/api/checkout_transaction_resource.rb and
// card_topup_reversal_resource.rb (the fixture session is never paid, so no
// cassette carries one).
const checkoutTransactionJSON = `{"id":"ct_1","status":"completed","currency_code":"ZAR","payment_reference":"PL-1",` +
	`"card_brand":"visa","card_last_four":"4242","amount":"100.0","fee_amount":"3.5","net_amount":"96.5",` +
	`"provider_reference":"prov_1","account_transaction_id":"mv_1","processed_at":"2026-12-01T10:00:00Z",` +
	`"created_at":"2026-12-01T09:59:00Z","reversals":[` +
	`{"id":"rv_1","kind":"refund","status":"completed","amount":"40.0","currency_code":"ZAR",` +
	`"occurred_at":"2026-12-01T11:00:00Z","completed_at":"2026-12-01T11:05:00Z","resolution":null},` +
	`{"id":"rv_2","kind":"chargeback","status":"cancelled","amount":"60.0","currency_code":"ZAR",` +
	`"occurred_at":"2026-12-01T12:00:00Z","completed_at":null,"resolution":"won"}]}`

func TestCheckoutTransactionDecodesItsReversals(t *testing.T) {
	var transaction manza.CheckoutTransaction
	if err := json.Unmarshal([]byte(checkoutTransactionJSON), &transaction); err != nil {
		t.Fatal(err)
	}
	if transaction.ID != "ct_1" || transaction.Amount != "100.0" || transaction.FeeAmount != "3.5" || transaction.NetAmount != "96.5" ||
		transaction.CardLastFour == nil || *transaction.CardLastFour != "4242" || transaction.AccountTransactionID == nil {
		t.Fatalf("unexpected transaction %#v", transaction)
	}
	if len(transaction.Reversals) != 2 {
		t.Fatalf("expected 2 reversals, got %#v", transaction.Reversals)
	}
	refund, chargeback := transaction.Reversals[0], transaction.Reversals[1]
	if refund.Kind != manza.ReversalKindRefund || refund.Status != manza.ReversalStatusCompleted || refund.Amount != "40.0" ||
		refund.CompletedAt == nil || refund.Resolution != nil {
		t.Fatalf("unexpected refund %#v", refund)
	}
	if chargeback.Kind != manza.ReversalKindChargeback || chargeback.Status != manza.ReversalStatusCancelled ||
		chargeback.CompletedAt != nil || chargeback.Resolution == nil || *chargeback.Resolution != manza.ReversalResolutionWon {
		t.Fatalf("unexpected chargeback %#v", chargeback)
	}
}

// CheckoutSession.Transaction stays a map (retyping it would break callers):
// Response.Decode onto CheckoutTransaction, or json.Unmarshal the field, gives
// the typed reversals.
func TestCheckoutSessionTransactionDecodesOntoCheckoutTransaction(t *testing.T) {
	var session manza.CheckoutSession
	if err := json.Unmarshal([]byte(`{"id":"cs_1","reversed_amount":"40.0","transaction":`+checkoutTransactionJSON+`}`), &session); err != nil {
		t.Fatal(err)
	}
	if session.ReversedAmount != "40.0" {
		t.Fatalf("reversed_amount = %q", session.ReversedAmount)
	}
	transaction, err := session.CheckoutTransaction()
	if err != nil {
		t.Fatal(err)
	}
	if transaction == nil || len(transaction.Reversals) != 2 || transaction.Reversals[1].ID != "rv_2" {
		t.Fatalf("unexpected transaction %#v", transaction)
	}

	unpaid := manza.CheckoutSession{}
	if transaction, err := unpaid.CheckoutTransaction(); err != nil || transaction != nil {
		t.Fatalf("an unpaid session: transaction %#v, err %v; want nil, nil", transaction, err)
	}
}

// The wire strings are the contract (getmanza/app webhook events and
// CardTopupReversal); kind, status and resolution stay open strings.
func TestReversalAndListenerConstants(t *testing.T) {
	want := map[string]string{
		manza.EventPaymentLinkRefunded:          "payment_link.refunded",
		manza.EventPaymentLinkChargedBack:       "payment_link.charged_back",
		manza.EventPaymentLinkDisputeOpened:     "payment_link.dispute_opened",
		manza.EventCheckoutSessionRefunded:      "checkout_session.refunded",
		manza.EventCheckoutSessionChargedBack:   "checkout_session.charged_back",
		manza.EventCheckoutSessionDisputeOpened: "checkout_session.dispute_opened",
		manza.ReversalKindRefund:                "refund",
		manza.ReversalKindChargeback:            "chargeback",
		manza.ReversalStatusPending:             "pending",
		manza.ReversalStatusCompleted:           "completed",
		manza.ReversalStatusCancelled:           "cancelled",
		manza.ReversalResolutionWon:             "won",
		manza.ScopeWebhookListenersWrite:        "webhook_listeners:write",
	}
	for got, wire := range want {
		if got != wire {
			t.Errorf("constant %q, want %q", got, wire)
		}
	}
	if len(want) != 13 {
		t.Errorf("constants collide: %d distinct values, want 13", len(want))
	}
}
