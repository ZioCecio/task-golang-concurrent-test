package main

import "sync"

type MeasuredWorker struct {
	Worker
	mutex sync.Mutex
	value int
}

func (m *MeasuredWorker) Work() {
	m.Worker.Work()

	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.value++
}

func (m *MeasuredWorker) Value() int {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	return m.value
}
