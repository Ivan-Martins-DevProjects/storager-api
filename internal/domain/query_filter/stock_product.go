package queryfilter

var StockProductFields = FieldMap{
	"created_at": {
		Column: "created_at",
		Type:   DateType,
	},
	"quantity": {
		Column: "quantity",
		Type:   IntType,
	},
}
