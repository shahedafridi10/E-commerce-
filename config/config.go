package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)


var configurations Config
 
type Config struct {
	Version     string
	ServiceName string
	HttpPort    int
	JwtSecretKey string
}
func loadConfig() {
	err:= godotenv.Load()
	if err != nil{
		fmt.Println("Faild to load the env variables", err)
		os.Exit(1)
	}

	version:= os.Getenv("VERSION")
	if version == ""{
		fmt.Println("Version is Required")
		os.Exit(1)
	}

	serviceName:= os.Getenv("SERVICE_NAME")
	if serviceName == ""{
		fmt.Println("service name is required")
		os.Exit(1)
	}

	httpport:= os.Getenv("HTTP_PORT")
	if httpport == ""{
		fmt.Println("Http port is required")
		os.Exit(1)
	}

	portnumber, err:= strconv.Atoi(httpport)

		if err != nil{
			fmt.Println("port must ber number")
			os.Exit(1)
		}

	jwtSecretKey:= os.Getenv("JWT_SECRET_KEY")	
	if jwtSecretKey == ""{
		fmt.Print("jwt secret key is required")
		os.Exit(1)
	}

	configurations = Config{
		Version: version,
		ServiceName: serviceName,
		HttpPort: int(portnumber),
		JwtSecretKey: jwtSecretKey,
	}
}

func GetConfig() Config{
	loadConfig()
return configurations
}
