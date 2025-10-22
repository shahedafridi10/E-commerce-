package middleware

import (
	"net/http"
)

type Middleware func(http.Handler) http.Handler

type Manager struct{
	globalMiddlewares []Middleware
}

func (mngr *Manager) Use(middleware ...Middleware){
	mngr.globalMiddlewares = append(mngr.globalMiddlewares, middleware...)
}

func NewManager() *Manager{
	mngr:= Manager{
		globalMiddlewares: make([]Middleware, 0),
	}
	return &mngr
}

func (mngr *Manager) With(handler http.Handler, middlewares ...Middleware)http.Handler {
	
		h:= handler
		for _, middleware:= range middlewares{
			h = middleware(h)
		}

		return h
	}
	
func (mngr *Manager) WrapMux( handler http.Handler, middlewares ...Middleware)http.Handler {
		h:= handler
		for _, middleware:= range mngr.globalMiddlewares{
			h = middleware(h)
		}

		return h
	}	
	
