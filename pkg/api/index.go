package api

import (
	"net/http"
)

const webDir = "./web"

var fileServer = http.FileServer(http.Dir(webDir))

func HandlerIndex(w http.ResponseWriter, r *http.Request) {
	fileServer.ServeHTTP(w, r)
}
