package backend

import (
	"log/slog"

	"tangled.org/sillyrez.tngl.sh/larhax/server/internal/api"
)

func main() {
	slog.Info("Starting app")

	api.InitRouter()
}
