package hendelers

import (
	"ecommerce/database"
	"ecommerce/units"
	"encoding/json"
	"net/http"
	"strconv"
)

func UpdateProduct(w http.ResponseWriter, r *http.Request) {
	product_ID:= r.PathValue("Id")
	pId, err:= strconv.Atoi(product_ID)

	if err != nil{
		http.Error(w, "please give me valid product", 400)
		return
	}

	var newproduct database.Product

		decoder:= json.NewDecoder(r.Body)
		decoder.Decode(&newproduct)
		
		if err != nil {
    		http.Error(w, "Please provide a valid JSON", http.StatusBadRequest)
    	return
}

		newproduct.ID = pId
		database.Update(newproduct)
		units.DataSend(w, "Sucsecfull ", 200)



		
}