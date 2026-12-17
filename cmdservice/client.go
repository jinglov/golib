package cmdservice

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"sync"
)

type cmdClient struct {
	mu   sync.Mutex
	net  string
	addr string
	conn net.Conn
	//log     *log.Logger
	isOpen  bool
	handler clientHandler
}

var client *cmdClient

var clientMu sync.Mutex

const maxResponseSize = 256 << 20

// NewClient 使用 lnet 指定的网络类型连接 addr（例如 "tcp"）。
// 调用 Send 前，应先通过 ClientHandler 注册命令名称。
func NewClient(lnet, addr string) error {
	conn, err := net.Dial(lnet, addr)
	if err != nil {
		return err
	}

	clientMu.Lock()
	defer clientMu.Unlock()
	if client != nil {
		client.mu.Lock()
		client.close()
		client.mu.Unlock()
	}
	client = &cmdClient{
		net:  lnet,
		addr: addr,
		//log:     log.New(os.Stdout, "", log.Ldate|log.Ltime|log.Lshortfile),
		handler: defaultClientHandler(),
	}
	client.conn = conn
	client.isOpen = true
	return nil
}

// ClientHandler 在客户端注册命令名称 name 与命令 ID 的映射。
func ClientHandler(id uint8, name string) error {
	clientMu.Lock()
	defer clientMu.Unlock()
	if client == nil || !client.isOpen {
		return errors.New("init client first.")
	}
	client.mu.Lock()
	defer client.mu.Unlock()
	client.handler.Add(id, name)
	return nil
}

// Send 使用已注册的命令名称发送 param，并返回响应内容。
func Send(name string, param []byte) ([]byte, error) {
	clientMu.Lock()
	if client == nil || !client.isOpen {
		clientMu.Unlock()
		return nil, errors.New("init client first.")
	}
	c := client
	clientMu.Unlock()

	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.isOpen {
		return nil, errors.New("init client first.")
	}
	if cmd, ok := c.handler[name]; ok {
		return c.send(cmd, param)
	}
	return nil, errors.New("no register cmd: " + name)
}

// Close 关闭包级客户端连接。
func Close() {
	clientMu.Lock()
	defer clientMu.Unlock()
	if client != nil {
		client.mu.Lock()
		defer client.mu.Unlock()
		client.close()
	}
}

func (c *cmdClient) close() {
	if c.conn != nil {
		c.conn.Close()
	}
	c.isOpen = false
}

func writeFull(w io.Writer, data []byte) error {
	for len(data) > 0 {
		n, err := w.Write(data)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		data = data[n:]
	}
	return nil
}

func (c *cmdClient) send(cmd uint8, param []byte) ([]byte, error) {
	if len(param) > 65535 {
		return nil, errors.New("command payload exceeds 65535 bytes")
	}
	//defer c.conn.Close()
	buf := bytes.NewBuffer(make([]byte, 0, len(param)+3))
	buf.WriteByte(cmd)
	length := len(param)
	binary.Write(buf, binary.BigEndian, uint16(length))
	buf.Write(param)
	//c.log.Println(buf.Bytes())
	err := writeFull(c.conn, buf.Bytes())
	if err == nil {
		//c.log.Println("response")
		resHead := make([]byte, 4)
		_, err = io.ReadFull(c.conn, resHead)
		if err != nil {
			return nil, err
		}
		//c.log.Println(resHead)
		resLen := binary.BigEndian.Uint32(resHead)
		if resLen > maxResponseSize {
			c.close()
			return nil, errors.New("response exceeds maximum allowed size")
		}
		if resLen > 0 {
			info := make([]byte, int(resLen))
			if _, err = io.ReadFull(c.conn, info); err != nil {
				return nil, err
			}
			return info, nil
		}
	}
	return nil, err
}
