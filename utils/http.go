package utils

import (
	"bytes"
	"errors"
	"github.com/jinglov/golib/logger"
	"io/ioutil"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

func DoRequestJson(method string, url string, data []byte, header http.Header, proxy *url.URL) ([]byte, error) {
	body := bytes.NewReader(data)
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		logger.Error(err)
		return nil, err
	}
	if header != nil {
		req.Header = make(http.Header, len(header))
		for key, values := range header {
			req.Header[key] = append([]string(nil), values...)
		}
	}
	req.Header.Set("Content-Type", "application/json")
	return doRequest(req, proxy)
}

func doRequest(req *http.Request, proxy *url.URL) (b []byte, err error) {
	req.Header.Set("Connection", "Keep-Alive")
	/*
		设置transport，先复制默认的Transpport过来，然后再根据当前情况做变化
	*/
	var ts *http.Transport = new(http.Transport)
	*ts = *http.DefaultTransport.(*http.Transport)
	/*
		设置代理服务器
	*/
	if proxy != nil {
		ts.Proxy = http.ProxyURL(proxy)
	}
	defer ts.CloseIdleConnections()
	client := &http.Client{
		Transport: ts,
		Timeout:   15 * time.Second,
	}
	var resp *http.Response
	resp, err = client.Do(req)
	if err != nil {
		logger.Error(err)
		return
	}
	defer resp.Body.Close()
	b, err = ioutil.ReadAll(resp.Body)
	if err != nil {
		logger.Error(err)
		return
	}
	if resp.StatusCode > 299 || resp.StatusCode < 200 {
		err = errors.New("return Status Code is " + strconv.Itoa(resp.StatusCode))
	}
	return
}
