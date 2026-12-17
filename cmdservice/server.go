package cmdservice

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"log"
	"net"
	"os"
	"strconv"
	"sync"
)

type cmdServer struct {
	mu      sync.Mutex
	net     string
	addr    string
	lis     net.Listener
	log     *log.Logger
	isClose bool
	isOpen  bool
	handler serverHandler
}

var server *cmdServer

// NewService 使用 lnet 指定的网络类型配置命令服务，并监听 addr。
func NewService(lnet, addr string) {
	server = &cmdServer{
		net:     lnet,
		addr:    addr,
		handler: defaultServerHandler(),
	}
}

// ServerHandler 为已配置的服务端注册命令 ID 对应的处理函数。
func ServerHandler(id uint8, name string, handler HandlerFun) error {
	if handler == nil {
		return errors.New("handler is nil")
	}
	if server == nil {
		return errors.New("init service first.")
	}
	server.handler.Add(id, name, handler)
	return nil
}

// Start 启动已配置的命令服务并开始处理请求。
func Start() error {
	if server != nil && !server.isClose {
		return server.start()
	}
	return nil
}

func (r *cmdServer) clean() {
	if r.net == "unix" {
		os.Remove(r.addr)
	}
}

func (r *cmdServer) close() (err error) {
	err = r.lis.Close()
	if err != nil {
		logError("Service stop error ", r.net, r.addr, err.Error())
		return
	}
	if r.net == "unix" {
		err = os.Remove(r.addr)
		if err != nil {
			logError("Remove sock file error:", err.Error())
			return
		}
	}
	info("Service stop at ", r.net, r.addr)
	return
}

func (r *cmdServer) start() (err error) {
	info("Service start at ", r.net, r.addr)
	r.clean()
	r.lis, err = net.Listen(r.net, r.addr)
	if err != nil {
		logError("Service start error:", err)
		return
	}
	go func() {
		server.isOpen = true
		defer func() {
			server.isOpen = false
			server.isClose = false
		}()
		defer r.close()
		for {
			conn, err := r.lis.Accept()
			if err != nil {
				logError("Service accept error:", err)
				return
			}
			go newAccpet(conn)
		}
	}()
	return
}

type accept struct {
	done  chan struct{}
	conn  net.Conn      //连接
	chcmd chan byte     //得到命令
	chr   chan []byte   //读数据缓存
	chw   chan []byte   //写数据缓存
	chend chan struct{} //结束标记
}

func newAccpet(conn net.Conn) {
	ac := &accept{
		done:  make(chan struct{}),
		conn:  conn,
		chcmd: make(chan byte),
		chr:   make(chan []byte),
		chw:   make(chan []byte),
		chend: make(chan struct{}),
	}
	ac.run()
}

func (c *accept) receive() {
	defer func() {
		info("close")
		c.chend <- struct{}{} //断开连接状态
	}()
	for {
		/*
			读消息头
		*/
		header := make([]byte, 3)
		_, err := io.ReadFull(c.conn, header)
		debug(header)
		if err != nil && err == io.EOF {
			debug("EOF")
			return
		}
		//如果有错误，把错误抛出来，并且断开连接
		if err != nil {
			logError(err)
			return
		}
		cmd := header[0]
		debug(cmd)
		c.chcmd <- cmd
		/*
			读消息长度
		*/
		var length uint16
		buf := bytes.NewBuffer(header[1:3])
		binary.Read(buf, binary.BigEndian, &length)
		debug(length)
		/*
			读消息实体
		*/
		info := make([]byte, int(length))
		/*
			读消息
		*/
		_, err = io.ReadFull(c.conn, info)
		//如果结束就返回
		if err != nil && err == io.EOF {
			debug("EOF")
			return
		}
		//如果有错误，把错误抛出来，并且断开连接
		if err != nil {
			logError(err)
			return
		}
		c.chr <- info
	}
	return
}

func (c *accept) send() {
	for {
		select {
		case <-c.done:
			return
		case response := <-c.chw:
			//info("response:", response)
			resLen := uint64(len(response))
			if resLen > uint64(^uint32(0)) {
				logError("Response payload exceeds uint32 maximum")
				response = []byte("response payload exceeds uint32 maximum")
				resLen = uint64(len(response))
			}
			var header [4]byte
			binary.BigEndian.PutUint32(header[:], uint32(resLen))
			if cerr := writeFull(c.conn, header[:]); cerr != nil {
				logError(cerr)
				c.conn.Close()
				return
			}
			if cerr := writeFull(c.conn, response); cerr != nil {
				logError(cerr)
				c.conn.Close()
				return
			}
		}
	}
}

func (c *accept) handler() {
	var response []byte
	for {
		select {
		case <-c.done:
			return
		case cmd := <-c.chcmd:
			debug(cmd)
			var info []byte
			select {
			case <-c.done:
				return
			case info = <-c.chr:
			}
			/*
				执行命令
			*/
			if handler, ok := server.handler[cmd]; ok {
				response = handler.handler(info)
			} else {
				response = []byte("cmd:" + strconv.Itoa(int(cmd)) + " not support.")
			}
			if response == nil {
				response = make([]byte, 0)
			}
			select {
			case <-c.done:
				return
			case c.chw <- response:
			}
		}
	}
}

func (c *accept) run() {
	defer close(c.chend)
	go c.receive()
	go c.send()
	go c.handler()
	<-c.chend
	close(c.done)
	c.conn.Close() //关闭连接以中断可能阻塞的网络读写
	info("close conn")
}
