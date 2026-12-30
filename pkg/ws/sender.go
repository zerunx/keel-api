package ws

import (
	"errors"

	"github.com/bytedance/sonic"
)

func (m *WsManager) Success(client *Client, data interface{}) error {
	return m.sendMsg(client, 0, "ok", data)
}

func (m *WsManager) Error(client *Client, msg string) error {
	return m.sendMsg(client, 500, msg, nil)
}

func (m *WsManager) BroadcastSuccess(data interface{}) error {
	return m.Broadcast(0, "ok", data)
}

func (m *WsManager) Broadcast(code int, msg string, data interface{}) error {
	clients := m.Clients()
	if len(clients) == 0 {
		return errors.New("no active connections")
	}

	resp := Response{
		Code:    code,
		Message: msg,
		Data:    data,
	}

	bytes, err := sonic.Marshal(resp)
	if err != nil {
		return err
	}

	var lastErr error
	for _, client := range clients {
		if err := m.send(client, bytes); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

func (m *WsManager) sendMsg(client *Client, code int, msg string, data interface{}) error {
	resp := Response{
		Code:    code,
		Message: msg,
		Data:    data,
	}

	bytes, err := sonic.Marshal(resp)
	if err != nil {
		return err
	}

	return m.send(client, bytes)
}

func (m *WsManager) send(client *Client, data []byte) error {
	if client == nil {
		return errors.New("connection not found")
	}

	err := client.Write(data)
	if err != nil {
		m.Remove(client)
		_ = client.Conn.Close()
		return err
	}

	return nil
}
