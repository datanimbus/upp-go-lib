package banner

import (
	"os"

	"bitbucket.org/appveen/upp-go-lib/utils/common"
	"github.com/dimiro1/banner"
	log "github.com/sirupsen/logrus"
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
	log.Info("Component: ", title)
	log.Infof("LOG_LEVEL :: %s", common.GetLogLevel())
	log.Infof("MONGO_DB_NAME :: %s", common.GetMongoDBName())
}
