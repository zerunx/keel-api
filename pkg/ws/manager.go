package ws

import "sync"

type WsManager struct {
	clients map[*Client]struct{}
	lock    sync.RWMutex
}

var Manager = &WsManager{
	clients: make(map[*Client]struct{}),
}

func (m *WsManager) Add(client *Client) {
	m.lock.Lock()
	defer m.lock.Unlock()
	m.clients[client] = struct{}{}
}

func (m *WsManager) Remove(client *Client) {
	m.lock.Lock()
	defer m.lock.Unlock()
	delete(m.clients, client)
}

func (m *WsManager) Clients() []*Client {
	m.lock.RLock()
	defer m.lock.RUnlock()
	list := make([]*Client, 0, len(m.clients))
	for client := range m.clients {
		list = append(list, client)
	}
	return list
}

func (m *WsManager) Count() int {
	m.lock.RLock()
	defer m.lock.RUnlock()
	return len(m.clients)
}
