package hendelers

import (
	"ecommerce/config"
	"ecommerce/database"
	"ecommerce/units"
	"encoding/json"
	"fmt"
	"net/http"
)

type ReqLoging struct{
	Email string `json:"email"`
	Password string `json:"password"`
}

func Login(w http.ResponseWriter, r *http.Request) {
	var reqloging ReqLoging

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&reqloging)

	if err != nil {
		fmt.Println(err)
		http.Error(w, "Invalid Request Data", http.StatusBadRequest)
		return
	}

	
	usr:= database.Find(reqloging.Email, reqloging.Password)
	if usr == nil{
		http.Error(w, "Invalid credentials", http.StatusBadRequest)
	}

	cnf:= config.GetConfig()
	accessToken, err:= units.CreateJwt(cnf.JwtSecretKey,units.Payload{
		Sub: usr.ID,
		FirstName: usr.FirstName,
		LastName: usr.LastName,
	})

	if err != nil{
		http.Error(w, "Internal server Error", http.StatusInternalServerError)
		return
	}
	units.DataSend(w, accessToken, http.StatusCreated)
}