package hendelers

import (
	"ecommerce/database"
	"ecommerce/units"
	"encoding/json"
	"fmt"
	"net/http"
)
func Createproducts(w http.ResponseWriter, r *http.Request) {
	var newproduct database.Product

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&newproduct)

	if err != nil {
		fmt.Println(err)
		http.Error(w, "Plasce give me valid json", 400)
		return
	}

	Createproduct:= database.Store(newproduct)
	units.DataSend(w, Createproduct, 200)
}