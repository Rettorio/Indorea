// intenal log package to handle all realted application logs
package log

import (
	"os"

	"github.com/sirupsen/logrus"
)

var (
	ConsoleLog = logrus.New()
	FileLog    = logrus.New()
)

func InitLogger() error {
	// Console logger
	ConsoleLog.SetOutput(os.Stdout)
	ConsoleLog.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: false,
		ForceColors:   true,
	})

	// File logger
	file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return err
	}

	FileLog.SetOutput(file)
	FileLog.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: false,
		ForceColors:   false,
		PadLevelText:  true,
	})
	return nil
}
