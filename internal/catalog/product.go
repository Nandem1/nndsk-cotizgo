package catalog

// Product represents a single item in the catalog
type Product struct {
	Name           string  // Product display name
	NormalizedName string  // Lowercase, no accents, for matching
	Code           string  // Internal product code
	Price          float64 // Unit price
}

// NewProduct creates a product with normalized name for searching
func NewProduct(name, code string, price float64) *Product {
	return &Product{
		Name:           name,
		NormalizedName: Normalize(name),
		Code:           code,
		Price:          price,
	}
}
