package warmbly

import (
	"context"
	"net/url"
	"strconv"
	"time"
)

// PremiumPoolUnlimited is the [PremiumPoolSizeOffer.Mailboxes] value of the
// Unlimited offer, and the size to pass to [BillingService.SetPremiumPool] to
// buy it.
const PremiumPoolUnlimited = 2147483647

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
	// Unlimited reports that the workspace holds the Unlimited size.
	Unlimited bool `json:"unlimited"`
	// CurrentChargeCents is what the current size costs per billing period
	// over what the plan includes.
	CurrentChargeCents int64 `json:"current_charge_cents"`
	// Admitted is how many mailboxes hold a slot, and Qualifying how many
	// pass the admission bar.
	Admitted   int `json:"admitted"`
	Qualifying int `json:"qualifying"`
	// Yearly reports a yearly plan, which charges the yearly price.
	Yearly bool `json:"yearly"`
	// ShareCap is the most slots one workspace's mailboxes may hold; zero for
	// Unlimited.
	ShareCap int `json:"share_cap"`
	// Sizes are the sizes for sale with their prices: 250 slots and
	// Unlimited.
	Sizes []PremiumPoolSizeOffer `json:"sizes"`
	// Block and BlockCents are kept for older clients. No blocks are sold.
	Block      int   `json:"block"`
	BlockCents int64 `json:"block_cents"`
	// SweptAt is when the admission sweep last ran.
	SweptAt *time.Time `json:"swept_at,omitempty"`
}

// PremiumPoolSizeOffer is one Premium pool size for sale.
type PremiumPoolSizeOffer struct {
	// Mailboxes is the size; [PremiumPoolUnlimited] for the Unlimited offer.
	Mailboxes int `json:"mailboxes"`
	// Unlimited marks the Unlimited offer.
	Unlimited    bool  `json:"unlimited"`
	MonthlyCents int64 `json:"monthly_cents"`
	YearlyCents  int64 `json:"yearly_cents"`
	// ChargeCents is what this size costs the workspace over what its plan
	// includes, per billing period.
	ChargeCents int64 `json:"charge_cents"`
	// BusinessDiscount reports the Business plan's lower Unlimited price.
	BusinessDiscount bool `json:"business_discount"`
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
// [ErrCodePremiumPoolUnavailable]. It asks for the current catalog
// (catalog=2); without it the server reports nothing for sale.
//
// It needs the manage-billing organization permission.
func (s *BillingService) PremiumPool(ctx context.Context, opts ...RequestOption) (*PremiumPool, *Response, error) {
	return fetch[PremiumPool](ctx, s.client, premiumPoolPath, opts)
}

// premiumPoolPath asks for the catalog with 250 slots and Unlimited.
const premiumPoolPath = "subscription/premium-pool?catalog=2"

// PremiumPoolSetParams changes the Premium pool size.
type PremiumPoolSetParams struct {
	// Size is 0 to remove the add-on, 250, or [PremiumPoolUnlimited].
	// Retired sizes cannot be chosen.
	Size int `json:"size"`
	// ExpectedChargeCents is the per-period charge the buyer was shown
	// ([PremiumPoolSizeOffer.ChargeCents], or zero for removal). It is
	// required when choosing or leaving Unlimited or leaving a retired size;
	// a missing or different value answers
	// [ErrCodePremiumPoolChangeInProgress] and changes nothing.
	ExpectedChargeCents *int64 `json:"expected_charge_cents,omitempty"`
}

// PreviewPremiumPool prices a change to size mailboxes without making it. A
// size that is not for sale answers [ErrCodePremiumPoolInvalidSize]: use 0,
// 250 or [PremiumPoolUnlimited].
//
// It needs the manage-billing organization permission.
func (s *BillingService) PreviewPremiumPool(ctx context.Context, size int, opts ...RequestOption) (*PremiumPoolPreview, *Response, error) {
	q := url.Values{"size": {strconv.Itoa(size)}}
	return fetch[PremiumPoolPreview](ctx, s.client, withQuery("subscription/premium-pool/preview", q), opts)
}

// SetPremiumPool changes the workspace's Premium pool size, charges the
// prorated difference to the card on file, and returns the updated pool. A
// declined card answers [ErrCodePremiumPoolPaymentFailed] and a racing change
// [ErrCodePremiumPoolChangeInProgress]; neither changes the size. A change
// whose price moved since it was shown also answers
// [ErrCodePremiumPoolChangeInProgress]; see
// [PremiumPoolSetParams.ExpectedChargeCents].
//
// It needs the manage-billing organization permission and, for a session, a
// fresh sign-in.
func (s *BillingService) SetPremiumPool(ctx context.Context, params *PremiumPoolSetParams, opts ...RequestOption) (*PremiumPool, *Response, error) {
	if params == nil {
		params = &PremiumPoolSetParams{}
	}
	return send[PremiumPool](ctx, s.client.put, premiumPoolPath, params, opts)
}
