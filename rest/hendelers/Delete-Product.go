package hendelers

import (
	"ecommerce/database"
	"ecommerce/units"
	"net/http"
	"strconv"
)

func Delete(w http.ResponseWriter, r *http.Request) {
	
	product_ID := r.PathValue("Id")
	pId, err := strconv.Atoi(product_ID)

	if err != nil {
		http.Error(w, "plasce give me vlid id", 400)
		return
	}

	database.Delete(pId)

	units.DataSend(w, "succesfull delete", 200)
}
