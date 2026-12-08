package app

import "net/http"

func (a *App) Run() {
	http.ListenAndServe(":8080", a.router)
}
