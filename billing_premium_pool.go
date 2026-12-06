package warmbly

import (
	"context"
	"net/url"
	"strconv"
	"time"
)

// PremiumPool is the workspace's Premium pool: the paid warmup tier sized in
// mailboxes, the slots it holds, how many mailboxes use them, and the sizes
// for sale. Prices are in cents.
type PremiumPool struct {
	// Available reports whether the instance offers the Premium pool.
	Available bool `json:"available"`
	// Purchasable reports whether this workspace can buy a size; Reason says
	// why not when it cannot.
	Purchasable bool   `json:"purchasable"`
	Reason      string `json:"reason,omitempty"`
	// Size is the size bought and Included the size the plan includes.
	Size     int `json:"size"`
	Included int `json:"included"`
	// Effective is the number of slots the workspace holds.
	Effective int `json:"effective"`
	// Admitted is how many mailboxes hold a slot, and Qualifying how many
	// pass the admission bar.
	Admitted   int `json:"admitted"`
	Qualifying int `json:"qualifying"`
	// Yearly reports a yearly plan, which charges the yearly price.
	Yearly bool `json:"yearly"`
	// ShareCap is the most slots one workspace's mailboxes may hold.
	ShareCap int `json:"share_cap"`
	// Sizes are the listed sizes with their prices.
	Sizes []PremiumPoolSizeOffer `json:"sizes"`
	// Block and BlockCents price sizes above the largest listed one: each
	// further Block mailboxes costs BlockCents a month.
	Block      int   `json:"block"`
	BlockCents int64 `json:"block_cents"`
	// SweptAt is when the admission sweep last ran.
	SweptAt *time.Time `json:"swept_at,omitempty"`
}

// PremiumPoolSizeOffer is one Premium pool size for sale.
type PremiumPoolSizeOffer struct {
	Mailboxes    int   `json:"mailboxes"`
	MonthlyCents int64 `json:"monthly_cents"`
	YearlyCents  int64 `json:"yearly_cents"`
	// ChargeCents is what this size costs the workspace over what its plan
	// includes, per billing period.
	ChargeCents int64 `json:"charge_cents"`
	// Included reports a size the plan already includes.
	Included bool `json:"included"`
}

// PremiumPoolPreview is what changing the Premium pool size charges now and
// from the next invoice.
type PremiumPoolPreview struct {
	AmountDueCents  int64     `json:"amount_due_cents"`
	ProrationCents  int64     `json:"proration_cents"`
	Currency        string    `json:"currency"`
	NextBillingDate time.Time `json:"next_billing_date"`
}

// PremiumPool returns the workspace's Premium pool: its size, slots, use and
// prices. An instance without the Premium pool answers
// [ErrCodePremiumPoolUnavailable].
//
// It needs the manage-billing organization permission.
func (s *BillingService) PremiumPool(ctx context.Context, opts ...RequestOption) (*PremiumPool, *Response, error) {
	return fetch[PremiumPool](ctx, s.client, "subscription/premium-pool", opts)
}

// PreviewPremiumPool prices a change to size mailboxes without making it. A
// size that is not for sale answers [ErrCodePremiumPoolInvalidSize]: use 0, a
// listed size, or a multiple of [PremiumPool.Block] above the largest listed
// size.
//
// It needs the manage-billing organization permission.
func (s *BillingService) PreviewPremiumPool(ctx context.Context, size int, opts ...RequestOption) (*PremiumPoolPreview, *Response, error) {
	q := url.Values{"size": {strconv.Itoa(size)}}
	return fetch[PremiumPoolPreview](ctx, s.client, withQuery("subscription/premium-pool/preview", q), opts)
}

// SetPremiumPool changes the workspace's Premium pool size, charges the
// prorated difference to the card on file, and returns the updated pool. A
// declined card answers [ErrCodePremiumPoolPaymentFailed] and a racing change
// [ErrCodePremiumPoolChangeInProgress]; neither changes the size.
//
// It needs the manage-billing organization permission and, for a session, a
// fresh sign-in.
func (s *BillingService) SetPremiumPool(ctx context.Context, size int, opts ...RequestOption) (*PremiumPool, *Response, error) {
	body := struct {
		Size int `json:"size"`
	}{Size: size}
	return send[PremiumPool](ctx, s.client.put, "subscription/premium-pool", body, opts)
}
