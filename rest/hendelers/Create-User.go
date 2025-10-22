package hendelers

import (
	"ecommerce/database"
	"ecommerce/units"
	"encoding/json"
	"fmt"
	"net/http"
)

func CreateUser(w http.ResponseWriter, r *http.Request) {
	var newUser database.User

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&newUser)

	if err != nil {
		fmt.Println(err)
		http.Error(w, "Invalid Request Data",http.StatusBadRequest)
		return
	}

	CreateUser := newUser.Strong()
	units.DataSend(w, CreateUser, http.StatusCreated)
}