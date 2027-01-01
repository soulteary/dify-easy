package server

import "embed"

func Launch(embedFS embed.FS) {
	InternalServer("0.0.0.0", 6789, "web", embedFS, true)
}
