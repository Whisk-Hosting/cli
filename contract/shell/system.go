package shell

import "time"

type Effects struct {
	Clock  Clock
	Files  Files
	Env    Env
	Random Random
	HTTP   Doer
}

func System(httpTimeout time.Duration) Effects {
	return Effects{
		Clock:  SystemClock(),
		Files:  SystemFiles(),
		Env:    SystemEnv(),
		Random: SystemRandom(),
		HTTP:   SystemDoer(httpTimeout),
	}
}
