package main

import (
	"context"
	"io"
	"log"
	"net/http"

	"github.com/a-h/templ"
	"github.com/indaco/goaster"
)

func main() {
	toaster := goaster.NewToaster()
	c := templ.ComponentFunc(func(ctx context.Context, w io.Writer) (err error) {
		err = toaster.Default("Hello, World!").Render(ctx, w)
		if err != nil {
			log.Printf("failed to render component: %v\n", err)
		}
		return err
	})
	h := templ.Handler(c)
	http.ListenAndServe(":1253", h)
}
