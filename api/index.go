// Vercel entrypoint: vercel.json rewrites every path here, and the app routes it.
package handler

import (
	"net/http"

	"storycard"
)

var app = storycard.Handler()

func Handler(w http.ResponseWriter, r *http.Request) { app.ServeHTTP(w, r) }
