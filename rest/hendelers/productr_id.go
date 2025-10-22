package hendelers

import (
	"ecommerce/database"
	"ecommerce/units"
	"net/http"
	"strconv"
)

func GetproductById(w http.ResponseWriter, r *http.Request){
	
	product_ID:= r.PathValue("Id")
	pId, err:= strconv.Atoi(product_ID)
	
	if err != nil{
		http.Error(w, "please give me valid product", 400)
		return
	}

	product:= database.Get(pId)
	if product == nil{
		units.Error(w, 404, "Data not found")
		return
	}
	
	units.DataSend(w, product, 200)
	
}