package main

import (
	"ecommerce/cmd"
)


func main(){
	cmd.Serve()
	/*jwt, err:= units.CreateJwt("my-secret", units.Payload{
		Sub: 45,
		FirstName: "Shahed",
		LastName: "Afridi",
		Email: "shahedafridi88@gmail.com",
		IsShopOwner: false,
	})

	if err != nil{
		fmt.Println(err)
		return
	}

	fmt.Println(jwt)*/
	
} 


	