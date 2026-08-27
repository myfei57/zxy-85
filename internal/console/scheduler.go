package console

import "time"

type Scheduler struct {
	server *Server
	stop   chan struct{}
	done   chan struct{}
	tick   time.Duration
}

func newScheduler(server *Server) *Scheduler {
	return &Scheduler{
		server: server,
		stop:   make(chan struct{}),
		done:   make(chan struct{}),
		tick:   5 * time.Second,
	}
}

func (s *Scheduler) Start() {
	go s.loop()
}

func (s *Scheduler) Stop() {
	close(s.stop)
	<-s.done
}

func (s *Scheduler) loop() {
	defer close(s.done)
	ticker := time.NewTicker(s.tick)
	defer ticker.Stop()
	for {
		select {
		case <-s.stop:
			return
		case <-ticker.C:
			s.control()
		}
	}
}

func (s *Scheduler) control() {
	curve := s.server.tempCtl.DurableCurve()
	if curve.SoakTemp <= 0 {
		return
	}
	for _, zone := range s.server.kilnReg.SortedZones() {
		power := s.server.tempCtl.TargetPower(zone)
		if power > 0 {
			_ = s.server.burnerCtl.Adjust(zone, power)
		}
	}
}
