package units

import (
	"encoding/json"
	"net/http"
)

func DataSend(w http.ResponseWriter, data interface{}, statuscode int) {

	w.WriteHeader(statuscode)
	encode := json.NewEncoder(w)
	encode.Encode(data)
}

func Error(w http.ResponseWriter, statuscode int , msg string){
	w.WriteHeader(statuscode)
	encode:= json.NewEncoder(w)
	encode.Encode(msg)
}
