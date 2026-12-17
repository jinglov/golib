package utils

import (
	"bufio"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"github.com/jinglov/golib/logger"
	"io"
	"os"
	"os/exec"
	"strings"
)

func FileExist(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil || os.IsExist(err)
}

func MkDir(dir string) error {
	if info, err := os.Stat(dir); err == nil {
		if !info.IsDir() {
			return fmt.Errorf("path exists and is not a directory: %s", dir)
		}
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	return os.MkdirAll(dir, 0777)
}

func VerifyFileMd5Sum(file string, md5string string) bool {
	if !FileExist(file) {
		return false
	}
	md5fromfile := FileMd5Sum(file)
	if strings.EqualFold(md5fromfile, md5string) {
		return true
	}
	return false
}

func FileMd5Sum(file string) string {
	fp, err := os.Open(file)
	if err != nil {
		return ""
	}
	defer fp.Close()
	rd := bufio.NewReader(fp)
	h := md5.New()
	_, err = io.Copy(h, rd)
	if err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

func ZipByExec(localFile string) error {
	if FileExist(localFile) {
		_, err := exec.Command("gzip", localFile).Output()
		if err != nil {
			logger.Error("gzip", localFile)
			logger.Error(err)
			return err
		}
		return nil
	}
	return fmt.Errorf("File not found:%s", localFile)
}

func UnzipByExec(gzfile string) error {
	if FileExist(gzfile) {
		_, err := exec.Command("gunzip", "-f", gzfile).Output()
		if err != nil {
			logger.Error("gunzip -f", gzfile)
			logger.Error(err)
			return err
		}
		return nil
	}
	return fmt.Errorf("File not found:%s", gzfile)
}

// ExecCommand executes cmdstr through the system shell. Do not pass untrusted input.
func ExecCommand(cmdstr string) ([]byte, error) {
	logger.Debug(cmdstr)
	return exec.Command("/bin/sh", "-c", cmdstr).Output()
}

func Remove(file string) (err error) {
	if FileExist(file) {
		err = os.Remove(file)
		if err != nil {
			logger.Error(err)
			return
		}
	}
	return
}
