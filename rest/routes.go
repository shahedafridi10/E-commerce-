package rest

import (
	"ecommerce/rest/hendelers"
	"ecommerce/rest/middleware"
	"net/http"
)

func initRoutes(mux *http.ServeMux, manager *middleware.Manager) {
	mux.Handle("GET /products", manager.With(http.HandlerFunc(hendelers.Getproducts)))
	mux.Handle("POST /products", manager.With(http.HandlerFunc(hendelers.Createproducts)))
	mux.Handle("GET /products/{Id}", manager.With(http.HandlerFunc(hendelers.GetproductById)))
	mux.Handle("PUT /products/{Id}", manager.With(http.HandlerFunc(hendelers.UpdateProduct)))
	mux.Handle("DELETE /products/{Id}", manager.With(http.HandlerFunc(hendelers.Delete)))
	mux.Handle("POST /users", manager.With(http.HandlerFunc(hendelers.CreateUser)))
	mux.Handle("POST /users/login", manager.With(http.HandlerFunc(hendelers.Login)))
	
}