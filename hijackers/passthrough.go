package hijackers

import (
	"net"
	"net/url"
)

type passThroughHijacker struct {
	dialer Dialer
}

func NewPassThroughHijacker(dialer Dialer) Hijacker {
	return &passThroughHijacker{
		dialer: dialer,
	}
}

func (h *passThroughHijacker) GetConns(url *url.URL, clientRaw net.Conn, _ Logger) (net.Conn, net.Conn, error) {
	remoteConn, err := h.dialer.Dial("tcp", url.Host)
	if err != nil {
		_, _ = clientRaw.Write([]byte("HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\nConnection: close\r\n\r\n"))
		return nil, nil, err
	}
	_, err = clientRaw.Write([]byte("HTTP/1.0 200 OK\r\n\r\n"))
	if err != nil {
		_ = remoteConn.Close()
		return nil, nil, err
	}
	return clientRaw, remoteConn, nil
}
