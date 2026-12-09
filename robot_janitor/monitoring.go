package main

type Manager struct {
	robot *Robot
}

func NewManager(r *Robot) *Manager {
	return &Manager{}
}

func (m *Manager) GetPosition()         {}
func (m *Manager) GetRotation()         {}
func (m *Manager) GetCleanDeviceState() {}
func (m *Manager) GetCleanDevice()      {}
