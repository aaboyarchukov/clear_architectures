package main

type Manager struct {
	mover Mover
}

func NewManager(m Mover) *Manager {
	return &Manager{
		mover: m,
	}
}

func (m *Manager) GetPosition() Point {
	return m.mover.GetPosition()
}

func (m *Manager) GetRotation() int64 {
	return m.mover.GetRotation()
}

func (m *Manager) GetCleanDeviceState() CleanDeviceState {
	return m.mover.GetCleanDeviceState()
}

func (m *Manager) GetCleanDevice() Cleaner {
	return m.mover.GetCleanDevice()
}
