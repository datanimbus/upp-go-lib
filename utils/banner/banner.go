package banner

import (
	"os"

	log "bitbucket.org/appveen/upp-go-lib/v2/helper/logHelper"
	"bitbucket.org/appveen/upp-go-lib/v2/utils/common"
	"github.com/dimiro1/banner"
)

func ShowBanner(title string, description string, isEnabled bool, isColorEnabled bool) {
	templ := `{{ .Title "` + title + `" "" 1 }}
	{{ .AnsiColor.BrightCyan }}` + description + ` {{ .AnsiColor.Default }}
	Number of CPU cores : {{ .NumCPU }}
	Now: {{ .Now "Monday, 2 Jan 2006" }}`
	banner.InitString(os.Stdout, isEnabled, isColorEnabled, templ)
	showEnv(title)
}

func showEnv(title string) {
	log.Info(nil, "Component: ", title)
	log.Info(nil, "LOG_LEVEL :: ", common.GetLogLevel())
	log.Info(nil, "MONGO_DB_NAME :: ", common.GetMongoDBName())
}
