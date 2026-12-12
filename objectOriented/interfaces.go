package objectOriented

// interface contract

type PaymentService interface {
	IsPaid(paymentID float64) bool
	IsVendorDown() bool
}

// implementation means just implementing the methods over some struct

type Paytm struct {
	VendorID string
}

func (py *Paytm) IsPaid(paymentID float64) bool {
	return true
}

func (py *Paytm) IsVendorDown() bool {
	return false
}
