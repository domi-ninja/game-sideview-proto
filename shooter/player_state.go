package shooter

import (
	"context"
	"fmt"
	"github.com/qmuntal/stateless"
)

const (
	psIdle = iota
	psMove
)

const (
	ptNoground = iota
	ptGround   = iota
)

type PlayerState struct {
	grounded bool
	moving   bool
	id       int
}

func (p *Player) DebugStateStr() string {
	state, _ := p.stateMachine.State(context.Background())
	fu, _ := state.(PlayerState)
	return fmt.Sprintf("%+v", &fu)
}

func (p *Player) NewPlayerStateMachine() *stateless.StateMachine {

	idle := PlayerState{
		id:       psIdle,
		grounded: true,
		moving:   false,
	}
	//
	//moving:=PlayerState{
	//	id:       psIdle,
	//	grounded: true,
	//	moving:   false,
	//}

	falling := PlayerState{
		id:       psIdle,
		grounded: false,
		moving:   false,
	}

	sm := stateless.NewStateMachine(idle)
	sm.Configure(idle).Permit(ptNoground, falling)
	sm.Configure(falling).Permit(ptGround, idle)

	//sm.Configure(stateRinging).
	//	OnEntryFrom(triggerCallDialed, func(_ context.Context, args ...any) error {
	//		onDialed(args[0].(string))
	//		return nil
	//	}).
	//	Permit(triggerCallConnected, stateConnected)
	//
	//sm.Configure(stateConnected).
	//	OnEntry(func(_ context.Context, _ ...any) error {
	//		startCallTimer()
	//		return nil
	//	}).
	//	OnExit(func(_ context.Context, _ ...any) error {
	//		stopCallTimer()
	//		return nil
	//	}).
	//	Permit(triggerLeftMessage, stateOffHook).
	//	Permit(triggerPlacedOnHold, stateOnHold)
	//
	//// ...

	//sm.Fire(triggerCallDialed, "qmuntal")
	return sm
}
