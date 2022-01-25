package log

import (
	"fmt"
	"go.uber.org/zap"
	"time"
)

type FtpLogger struct {
	logger *zap.SugaredLogger
	save   bool
}

func NewFtpLogger(save bool) *FtpLogger {
	return &FtpLogger{logger: myLogger, save: save}
}

func (fl *FtpLogger) Print(sessionId string, message interface{}) {
	if fl.save {
		fl.logger.Info(sessionId+" ", message)
	} else {
		tmStr := time.Now().In(Loc).Format("2006-01-02 15:04:05")
		fmt.Printf("%s: %s %s\n", tmStr, sessionId, message)
		//fmt.Println(sessionId+" ", message)
	}
}
func (fl *FtpLogger) Printf(sessionId string, format string, v ...interface{}) {
	msg := fmt.Sprintf(format, v...)
	if fl.save {
		fl.logger.Info(sessionId+" ", msg)
	} else {
		tmStr := time.Now().In(Loc).Format("2006-01-02 15:04:05")
		fmt.Printf("%s: %s %s\n", tmStr, sessionId, msg)
		//fmt.Println(sessionId+" ", msg)
	}
}
func (fl *FtpLogger) PrintCommand(sessionId string, command string, params string) {
	if command == "PASS" {
		if fl.save {
			fl.logger.Infof("%s > PASS ****", sessionId)
		} else {

			tmStr := time.Now().In(Loc).Format("2006-01-02 15:04:05")
			fmt.Printf("%s: %s > PASS ****\n", tmStr, sessionId)
		}
	} else {
		if fl.save {
			fl.logger.Infof("%s > %s %s", sessionId, command, params)
		} else {
			tmStr := time.Now().In(Loc).Format("2006-01-02 15:04:05")
			fmt.Printf("%s: %s > %s %s\n", tmStr, sessionId, command, params)
		}
	}
}
func (fl *FtpLogger) PrintResponse(sessionId string, code int, message string) {
	if fl.save {
		fl.logger.Infof("%s < %d %s", sessionId, code, message)
	} else {
		tmStr := time.Now().In(Loc).Format("2006-01-02 15:04:05")
		fmt.Printf("%s: %s < %d %s\n", tmStr, sessionId, code, message)
	}
}
