package logger

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

const VER = 10
const DATEFORMAT = "2006-01-02"

const TIMESTAMP = "2006-01-02 15:04:05.999"

const (
	DEBUG uint8 = iota
	INFO
	WARN
	ERROR
	FATAL
	OFF
)

const (
	K int64 = 1 << 10
	M int64 = K << 10
	G int64 = M << 10
)

var logExts = [5]string{"debug", "info", "warn", "error", "fatal"}

var logFlag = [5]string{"D", "I", "W", "E", "F"}

/*
字体颜色 30:黑 31:红 32:绿 33:黄 34:蓝色 35:紫色 36:深绿
背景颜色 40:黑 41:深红 42:绿 43:黄色 44:蓝色 45:紫色 46:深绿 47:白色
显示方式 0：关闭所有属性 1：设置高亮 4：下划线 5：闪烁 7：反显 8：消隐
0x1B[背景颜色;字体颜色;显示方式m
返回正常:0x1B[0m
*/

var Color = [5]string{
	"\x1B[40;32m",
	"\x1B[40;37m",
	"\x1B[43;30;5m",
	"\x1B[41;37;1m",
	"\x1B[45;37;1m",
}
var ColorNormal = "\x1B[0m"

var logLevel uint8
var logPath, logPrefix, logFile string
var enableConsole bool = true
var logObj = make(map[uint8]*logger)
var maxFileSize int64
var configMu sync.RWMutex

type logger struct {
	level     uint8
	mu        sync.Mutex
	fileIndex int
	length    int
	fp        *os.File
	fileName  string
	buf       bytes.Buffer
	fileSize  int64
	log       *log.Logger
}

func SetLevel(level uint8) {
	if level > OFF {
		return
	}
	configMu.Lock()
	logLevel = level
	configMu.Unlock()
}

func DisableConsole() {
	configMu.Lock()
	enableConsole = false
	configMu.Unlock()
}

func EnableConsole() {
	configMu.Lock()
	enableConsole = true
	configMu.Unlock()
}

func SetLogFile(path, prefix string, maxSize int64, unit int64) {
	configMu.Lock()
	defer configMu.Unlock()
	logPrefix = prefix
	maxFileSize = 0
	if maxSize > 0 && unit > 0 {
		maxFileSize = maxSize * unit
	}
	if !strings.HasSuffix(path, "/") {
		logPath = path + "/"
	} else {
		logPath = path
	}
	for i := logLevel; i < OFF; i++ {
		initObj(i)
	}
}

func initObj(level uint8) {
	err := mkdir(logPath)
	if err != nil {
		panic(err)
	}
	var obj *logger
	if logObj[level] == nil {
		logObj[level] = &logger{
			level: level,
		}
	}
	obj = logObj[level]
	obj.mu.Lock()
	defer obj.mu.Unlock()
	var buf bytes.Buffer
	/*
		文件名
	*/
	buf.WriteString(logPath)
	buf.WriteString(logPrefix)
	buf.WriteByte('.')
	buf.WriteString(logExts[level])
	obj.fileName = buf.String()
	if obj.fp != nil {
		obj.fp.Close()
		obj.fp = nil
		obj.log = nil
	}
	fSt, err := os.Stat(obj.fileName)
	if err == nil {
		obj.fileSize = fSt.Size()
	}
	obj.fp, err = os.OpenFile(obj.fileName, os.O_RDWR|os.O_APPEND|os.O_CREATE, 0666)
	if err != nil {
		log.Println("open log file:", err)
		return
	}
	obj.log = log.New(obj.fp, "", log.Ldate|log.Ltime|log.Lshortfile)
}

func newFiles(level uint8) {
	obj := logObj[level]
	if obj == nil {
		return
	}
	obj.mu.Lock()
	defer obj.mu.Unlock()
	rotateLocked(obj)
}

func rotateLocked(obj *logger) {
	filePrefix := obj.fileName
	index := 1
	for isExist(filePrefix + "." + strconv.Itoa(index)) {
		index++
	}
	if obj.fp != nil {
		if err := obj.fp.Close(); err != nil {
			log.Println("close log file:", err)
		}
	}
	if err := os.Rename(filePrefix, filePrefix+"."+strconv.Itoa(index)); err != nil {
		log.Println("rotate log file:", err)
		obj.fp, _ = os.OpenFile(filePrefix, os.O_RDWR|os.O_APPEND|os.O_CREATE, 0666)
		if obj.fp != nil {
			obj.log = log.New(obj.fp, "", log.Ldate|log.Ltime|log.Lshortfile)
		}
		return
	}
	fp, err := os.OpenFile(filePrefix, os.O_RDWR|os.O_APPEND|os.O_CREATE, 0666)
	if err != nil {
		log.Println("open log file:", err)
		obj.fp = nil
		obj.log = nil
		return
	}
	obj.fp = fp
	obj.log = log.New(obj.fp, "", log.Ldate|log.Ltime|log.Lshortfile)
	obj.fileSize = 0
}

func mkdir(dir string) error {
	return os.MkdirAll(dir, 0777)
}

func isExist(path string) bool {
	_, err := os.Stat(path)
	return err == nil || os.IsExist(err)
}

func isFull(file string) bool {
	f, e := os.Stat(file)
	if e == nil || os.IsExist(e) {
		return false
	}
	if e != nil {
		fmt.Println(e.Error())
		return true
	}
	if f.Size() >= int64(maxFileSize) {
		return true
	}
	return false
}

func catchError() {
	if err := recover(); err != nil {
		log.Println("err", err)
	}
}

func Log(level uint8, value ...interface{}) {
	if level >= OFF {
		return
	}
	str := fmt.Sprintln(value...)
	configMu.RLock()
	minLevel := logLevel
	obj := logObj[level]
	console := enableConsole
	rotationSize := maxFileSize
	configMu.RUnlock()
	if minLevel == OFF || level < minLevel {
		return
	}
	if obj != nil {
		obj.mu.Lock()
		if rotationSize > 0 && obj.fileSize >= rotationSize {
			rotateLocked(obj)
		}
		if obj.log != nil {
			obj.log.Output(2, str)
			obj.fileSize += int64(len(str))
		}
		obj.mu.Unlock()
	}
	/*
		show console
	*/
	if console {
		_, file, line, _ := runtime.Caller(2)
		index := strings.LastIndex(file, "/")
		short := file[index+1:]
		log.Printf("%s [%s]%s(%d)  %s %s", Color[level],
			logFlag[level], short, line, str,
			ColorNormal)
	}
}

func isNew(level uint8) bool {
	if logObj[level].fileSize >= maxFileSize {
		return true
	}
	return false
}

func fileCheck(level uint8) {
	if logObj[level] == nil {
		return
	}
	if isNew(level) {
		newFiles(level)
	}
}

func Debug(value ...interface{}) {
	Log(DEBUG, value...)
}

func Info(value ...interface{}) {
	Log(INFO, value...)
}

func Warn(value ...interface{}) {
	Log(WARN, value...)
}

func Error(value ...interface{}) {
	Log(ERROR, value...)
}

func Fatal(value ...interface{}) {
	Log(FATAL, value...)
}
