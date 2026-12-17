package cmdpprof

import (
	"fmt"
	"github.com/jinglov/golib/cmdservice"
	"io"
	"os"
)

type clientHandler func()

var idMap = make(map[uint8]clientHandler)

func NewCmdClient(net, addr string) error {
	if err := cmdservice.NewClient(net, addr); err != nil {
		return err
	}
	defer cmdservice.Close()
	idMap = make(map[uint8]clientHandler)
	for _, p := range pprofHandlers {
		if err := cmdservice.ClientHandler(p.id, p.name); err != nil {
			return err
		}
		idMap[p.id] = p.clientHandler
	}
	return showList()
}

func showList() error {
	var cmd uint8
	for {
		fmt.Println("请选择")
		for _, p := range pprofHandlers {
			fmt.Printf("%d. %s\n", p.id, p.description)
		}
		fmt.Println("0.退出")
		fmt.Print("请输入前的数字：")
		if _, err := fmt.Scanln(&cmd); err != nil {
			if err == io.EOF {
				return nil
			}
			fmt.Println("输入无效：", err)
			continue
		}
		if handler, ok := idMap[cmd]; ok {
			if handler != nil {
				handler()
			}
		} else {
			fmt.Println("退出")
			return nil
		}
	}
}

func cpuClient() {
	seconds, err := inputSecond()
	if err != nil {
		fmt.Println(err)
		return
	}
	saveProfile("cpu", []byte(seconds), "cpu.pprof")
}

func memClient() {
	saveProfile("mem", nil, "mem.pprof")
}

func blockClient() {
	saveProfile("block", nil, "block.pprof")
}

func goroutineClient() {
	saveProfile("goroutine", nil, "goroutine.pprof")
}

func threadClient() {
	saveProfile("threadcreate", nil, "thread.pprof")
}

func heapClient() {
	saveProfile("heap", nil, "heap.pprof")
}

func inputFile(defFile string) (*os.File, error) {
	var inputFmt, fileName string
	if defFile == "" {
		inputFmt = "请输入保存的文件名："
	} else {
		inputFmt = fmt.Sprintf("请输入保存的文件名 (%s)：", defFile)
	}
	for {
		fmt.Print(inputFmt)
		if _, err := fmt.Scanln(&fileName); err != nil {
			if err == io.EOF {
				return nil, err
			}
			fileName = ""
		}
		if fileName == "" {
			fileName = defFile
		}
		if fileName != "" {
			fp, err := os.Create(fileName)
			if err == nil {
				return fp, nil
			}
			fmt.Println("创建文件失败：", err)
		}
	}
}

func inputSecond() (string, error) {
	var s string
	fmt.Print("请输入取样时间（秒）：")
	_, err := fmt.Scanln(&s)
	return s, err
}

func send(name string, param []byte, w io.Writer) error {
	b, err := cmdservice.Send(name, param)
	if err != nil {
		return err
	}
	n, err := w.Write(b)
	if err != nil {
		return err
	}
	if n != len(b) {
		return io.ErrShortWrite
	}
	return nil
}

func saveProfile(name string, params []byte, defaultFile string) {
	fp, err := inputFile(defaultFile)
	if err != nil {
		fmt.Println("无法创建输出文件：", err)
		return
	}
	closed := false
	defer func() {
		if !closed {
			fp.Close()
		}
	}()
	if err := send(name, params, fp); err != nil {
		fmt.Println("保存 profile 失败：", err)
		return
	}
	if err := fp.Close(); err != nil {
		fmt.Println("关闭文件失败：", err)
		return
	}
	closed = true
	saveOK()
}

func saveOK() {
	fmt.Println("文件保存成功。")
}
