package conf

import (
	"github.com/260444/myutils/core"
	"github.com/sirupsen/logrus"
	"os"
	"test/global"
)

func InitLogrus() {
	l := global.Config.Log
	logrus.SetOutput(os.Stdout)
	logrus.SetReportCaller(true)
	logrus.SetFormatter(&core.MyFormatter{TimeFormat: "2006-01-02 15:04:05", Prefixe: l.App})
	logrus.SetLevel(logrus.DebugLevel)
	core.InitFile(l.Dir, l.App)
}
