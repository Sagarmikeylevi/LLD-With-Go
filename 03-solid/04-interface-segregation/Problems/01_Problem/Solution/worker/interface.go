package worker

type Worker interface {
	Work()
}

type TimeClock interface {
	ClockIn()
	ClockOut()
}

type HumanWorker interface {
	Worker
	TimeClock
	EatLunch()
	AttendMeeting()
}

type RobotWorker interface {
	Worker
	Maintenance()
}

type InternWorker interface {
	Worker
	EatLunch()
}
