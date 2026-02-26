package request

type AddonRequest struct {
	ItemCode              string  `json:"itemcode"`
	Description           string  `json:"description"`
	OutrightPrice         float32 `json:"outright_price"`
	StaggeredPrice        float32 `json:"staggered_price"`
	DownpaymentPrice      float32 `json:"downpayment_price"`
	DownpaymentStaggered  float32 `json:"downpayment_staggered"`
	DownpaymentPercentage float32 `json:"downpayment_percentage"`
	DeliveryFee           float32 `json:"delivery_fee"`
	SetupFee              float32 `json:"setup_fee"`
	ProductCategory       string  `json:"product_category"`
}
