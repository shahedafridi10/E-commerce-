package hendelers

import (
	"ecommerce/database"
	"ecommerce/units"
	"net/http"
)


func Getproducts(w http.ResponseWriter, r *http.Request) {

	units.DataSend(w, database.List(), 201)
}