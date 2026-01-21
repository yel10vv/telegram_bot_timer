package my_timer

import (
	"fmt"
	"time"
)

type My_timer struct {
	Timer               *time.Ticker
	Seconds             int
	End_chan_timer      chan bool
	reset_chan_timer    chan bool
	continue_chan_timer chan bool
	Stoped_chan_timer   chan bool
	Active              bool
}

func (mt *My_timer) Start(number int) {
	mt.Seconds = number
	mt.End_chan_timer = make(chan bool)
	mt.reset_chan_timer = make(chan bool)
	mt.continue_chan_timer = make(chan bool)
	mt.Stoped_chan_timer = make(chan bool)
	mt.Timer = time.NewTicker(time.Second)
	mt.Active = true
	go func() {
		for {
			select {
			case <-mt.End_chan_timer:
				mt.Drop()
				return
			case <-mt.reset_chan_timer:
				mt.Timer.Stop()
				mt.Active = false
			case <-mt.continue_chan_timer:
				mt.Timer.Reset(time.Second)
				mt.Active = true
			case <-mt.Timer.C:
				mt.Seconds--
				fmt.Println(mt.Seconds)
				if mt.Seconds == 0 {
					mt.Timer.Stop()
					mt.Stoped_chan_timer <- true
					return
				}
			}

		}
	}()
}

func (mt *My_timer) Contin() {
	mt.continue_chan_timer <- true
}

func (mt *My_timer) Pause() {
	mt.reset_chan_timer <- true
}

func (mt *My_timer) Stop() {
	mt.End_chan_timer <- true
	mt.End_chan_timer <- true
}

func (mt *My_timer) Drop() {
	mt.Timer.Stop()

}
