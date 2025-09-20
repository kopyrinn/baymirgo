package entities

import (
	"time"
)

// OfferStatus represents the status of an engineer's offer
type OfferStatus string

const (
	OfferStatusPending        OfferStatus = "pending"
	OfferStatusAccepted       OfferStatus = "accepted"
	OfferStatusRejected       OfferStatus = "rejected"
	OfferStatusCounterOffered OfferStatus = "counter_offered"
)

// Offer represents an engineer's offer for a repair request
type Offer struct {
	ID         int64       `json:"id" db:"id"`
	RequestID  int64       `json:"request_id" db:"request_id"`
	EngineerID int64       `json:"engineer_id" db:"engineer_id"`
	Price      float64     `json:"price" db:"price"`
	Comment    string      `json:"comment" db:"comment"`
	Status     OfferStatus `json:"status" db:"status"`
	CreatedAt  time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at" db:"updated_at"`

	// Related entities (loaded separately)
	Request  *Request `json:"request,omitempty"`
	Engineer *User    `json:"engineer,omitempty"`
}

// IsPending checks if offer is pending
func (o *Offer) IsPending() bool {
	return o.Status == OfferStatusPending
}

// IsAccepted checks if offer is accepted
func (o *Offer) IsAccepted() bool {
	return o.Status == OfferStatusAccepted
}

// IsRejected checks if offer is rejected
func (o *Offer) IsRejected() bool {
	return o.Status == OfferStatusRejected
}

// IsCounterOffered checks if offer has been counter-offered
func (o *Offer) IsCounterOffered() bool {
	return o.Status == OfferStatusCounterOffered
}

// Accept marks the offer as accepted
func (o *Offer) Accept() {
	o.Status = OfferStatusAccepted
	o.UpdatedAt = time.Now()
}

// Reject marks the offer as rejected
func (o *Offer) Reject() {
	o.Status = OfferStatusRejected
	o.UpdatedAt = time.Now()
}

// CounterOffer marks the offer as counter-offered
func (o *Offer) CounterOffer() {
	o.Status = OfferStatusCounterOffered
	o.UpdatedAt = time.Now()
}
