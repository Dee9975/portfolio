package views

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/a-h/templ"
)

func htmlEntities(text string) string {
	var encoded strings.Builder
	for _, char := range text {
		fmt.Fprintf(&encoded, "&#%d;", char)
	}
	return encoded.String()
}

// Encoded as HTML entities so naive scrapers don't harvest the address; browsers decode it.
// Built by hand because templ would escape the '&' in each entity.
func obfuscatedEmailLink(email, class string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := fmt.Fprintf(w, `<a class="%s" href="%s">%s</a>`,
			templ.EscapeString(class), htmlEntities("mailto:"+email), htmlEntities(email))
		return err
	})
}
